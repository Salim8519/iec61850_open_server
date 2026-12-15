package serial

import (
	"io"
	"sync"
	"time"

	"studio-engine/internal/terminal/saved"
	"studio-engine/internal/terminal/session"
)

// XON and XOFF are the device's resume and pause characters (software flow control).
const (
	xon  byte = 0x11
	xoff byte = 0x13
	// flowChunk is the most written between two looks at XOFF.
	flowChunk = 64
)

// Conn is one open serial port. A port cannot make the device wait, so the session keeps
// reading it (TERM-51); any read or write error is the adapter going away (TERM-25).
type Conn struct {
	port     Port
	product  string
	breakFor time.Duration
	flow     *xonFlow // nil without XON/XOFF
	closed   chan struct{}
	once     sync.Once
}

func newConn(port Port, l saved.SerialLine, product string, breakFor time.Duration) *Conn {
	c := &Conn{port: port, product: product, breakFor: breakFor, closed: make(chan struct{})}
	if l.Flow == "xonxoff" {
		c.flow = &xonFlow{}
	}
	return c
}

// Unpausable marks the port as one the session cannot pause.
func (*Conn) Unpausable() {}

// Read returns the device's bytes; with XON/XOFF those two characters pause and resume
// sending and are not shown.
func (c *Conn) Read(p []byte) (int, error) {
	for {
		n, err := c.port.Read(p)
		if c.flow != nil {
			n = c.flow.take(p[:n])
		}
		if err != nil {
			return n, c.lost()
		}
		if n > 0 {
			return n, nil
		}
	}
}

// Write sends all of p; with XON/XOFF it waits while the device said XOFF, looking again
// every 64 bytes.
func (c *Conn) Write(p []byte) (int, error) {
	written := 0
	for written < len(p) {
		chunk := p[written:]
		if c.flow != nil {
			if !c.flow.wait(c.closed) {
				return written, io.ErrClosedPipe
			}
			chunk = chunk[:min(len(chunk), flowChunk)]
		}
		n, err := c.port.Write(chunk)
		written += n
		if err != nil || n == 0 {
			return written, c.lost()
		}
	}
	return written, nil
}

// lost is the end of a port that failed: closed by ScadaBench, or the adapter went away.
func (c *Conn) lost() error {
	select {
	case <-c.closed:
		return io.ErrClosedPipe
	default:
		return &session.EndError{Reason: session.PortGone, Detail: "cable unplugged"}
	}
}

// Resize does nothing: a serial line has no window size.
func (*Conn) Resize(int, int) error { return nil }

// Break holds the line in break for 400 ms, as PuTTY does.
func (c *Conn) Break() error { return c.port.Break(c.breakFor) }

// Describe names the adapter when the port list knows it, such as "FT232R USB UART".
func (c *Conn) Describe() session.Detail { return session.Detail{Text: c.product} }

// Close closes the port; a waiting Write returns at once.
func (c *Conn) Close() error {
	c.once.Do(func() { close(c.closed) })
	return c.port.Close()
}

// xonFlow is software flow control: the device's XOFF holds writes until its XON.
type xonFlow struct {
	mu   sync.Mutex
	held chan struct{} // open while held; closed by XON
}

// take applies and removes XON/XOFF from data in place and returns the bytes left.
func (f *xonFlow) take(data []byte) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, b := range data {
		switch b {
		case xoff:
			if f.held == nil {
				f.held = make(chan struct{})
			}
		case xon:
			if f.held != nil {
				close(f.held)
				f.held = nil
			}
		default:
			data[n] = b
			n++
		}
	}
	return n
}

// wait returns true once sending may go on, false if the port closed first.
func (f *xonFlow) wait(closed <-chan struct{}) bool {
	f.mu.Lock()
	held := f.held
	f.mu.Unlock()
	if held == nil {
		return true
	}
	select {
	case <-held:
		return true
	case <-closed:
		return false
	}
}
