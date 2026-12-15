package telnet

import (
	"context"
	"errors"
	"net"
	"sync"
	"time"

	"studio-engine/internal/terminal/dial"
	"studio-engine/internal/terminal/session"
)

// Options of one Telnet session.
type Options struct {
	Term      string        // TTYPE answer, such as xterm-256color
	Passive   bool          // wait for the device to negotiate first
	KeepAlive time.Duration // IAC NOP this often; 0 sends none (TERM-23)
}

// Conn is one Telnet connection. Reading never waits for a write: answers to the device's
// requests and keep-alives are written by their own goroutine, so a device that stops
// reading cannot stop its output from being read.
type Conn struct {
	tcp *net.TCPConn
	raw []byte

	mu    sync.Mutex // the codec
	codec *Codec

	writing sync.Mutex // one write on the socket at a time, in the order built
	kick    chan struct{}
	stop    chan struct{}
	once    sync.Once
	lostMu  sync.Mutex
	lost    error // the background write that failed
}

// Dialer connects to address ("host:port") from the card address local ("" for any).
func Dialer(address, local string, options Options) session.DialFunc {
	return func(ctx context.Context, size session.Size, _ session.Asker) (session.Transport, error) {
		tcp, err := dial.TCP(ctx, address, local)
		if err != nil {
			return nil, err
		}
		c := &Conn{tcp: tcp, codec: NewCodec(options.Term, size.Cols, size.Rows, options.Passive),
			kick: make(chan struct{}, 1), stop: make(chan struct{})}
		if err := c.send(nil); err != nil { // the opening requests (Active mode)
			_ = tcp.Close()
			return nil, err
		}
		go c.background(options.KeepAlive)
		return c, nil
	}
}

// Read returns the device's data with Telnet commands taken out and answered.
func (c *Conn) Read(p []byte) (int, error) {
	if cap(c.raw) < len(p) {
		c.raw = make([]byte, len(p))
	}
	for {
		got, err := c.tcp.Read(c.raw[:len(p)])
		c.mu.Lock()
		n := c.codec.Decode(c.raw[:got], p)
		answers := c.codec.HasPending()
		c.mu.Unlock()
		if answers {
			select {
			case c.kick <- struct{}{}:
			default:
			}
		}
		if n > 0 || err != nil {
			return n, c.why(err)
		}
	}
}

// Write sends typed bytes, escaped; it returns len(p) once all of them left.
func (c *Conn) Write(p []byte) (int, error) {
	if err := c.send(func(codec *Codec) []byte { return codec.Encode(p) }); err != nil {
		return 0, err
	}
	return len(p), nil
}

// Resize sends the new size when the device agreed to NAWS.
func (c *Conn) Resize(cols, rows int) error {
	return c.send(func(codec *Codec) []byte { codec.Resize(cols, rows); return nil })
}

// Break sends IAC BRK.
func (c *Conn) Break() error { return c.send(func(*Codec) []byte { return Break() }) }

// DeviceEchoes says whether the device echoes typed text (local echo "auto" follows it).
func (c *Conn) DeviceEchoes() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.codec.DeviceEchoes()
}

// Close closes the socket and stops the background writer.
func (c *Conn) Close() error {
	c.once.Do(func() { close(c.stop) })
	return c.tcp.Close()
}

// send writes pending answers, then what build makes, as one write.
func (c *Conn) send(build func(*Codec) []byte) error {
	c.writing.Lock()
	defer c.writing.Unlock()
	c.mu.Lock()
	out := c.codec.Pending()
	if build != nil {
		out = append(out, build(c.codec)...)
		out = append(out, c.codec.Pending()...) // NAWS from a resize
	}
	c.mu.Unlock()
	if len(out) == 0 {
		return nil
	}
	_, err := c.tcp.Write(out)
	return dial.ReadError(err)
}

// background writes answers when Read has some and a NOP every keepAlive. A failed write
// ends the connection: the socket is closed and Read reports the write's error.
func (c *Conn) background(keepAlive time.Duration) {
	var tick <-chan time.Time
	if keepAlive > 0 {
		ticker := time.NewTicker(keepAlive)
		defer ticker.Stop()
		tick = ticker.C
	}
	for {
		var err error
		select {
		case <-c.stop:
			return
		case <-c.kick:
			err = c.send(nil)
		case <-tick:
			err = c.send(func(*Codec) []byte { return NOP() })
		}
		if err != nil {
			c.lostMu.Lock()
			c.lost = err
			c.lostMu.Unlock()
			_ = c.tcp.Close()
			return
		}
	}
}

// why prefers the background write's error to the closed socket it caused.
func (c *Conn) why(err error) error {
	if err == nil {
		return nil
	}
	c.lostMu.Lock()
	lost := c.lost
	c.lostMu.Unlock()
	if lost != nil && errors.Is(err, net.ErrClosed) {
		return lost
	}
	return dial.ReadError(err)
}
