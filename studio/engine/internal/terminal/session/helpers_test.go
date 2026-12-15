package session

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net"
	"sync"
	"testing"
	"time"

	"studio-engine/internal/terminal/keys"
	"studio-engine/internal/terminal/wire"
)

// pipeTransport is one end of an in-memory connection; the test holds the device end.
// net.Pipe is unbuffered, so a device that stops reading really blocks writes.
type pipeTransport struct {
	net.Conn
	panicOnRead bool
}

func (p *pipeTransport) Resize(int, int) error { return nil }

func (p *pipeTransport) Read(b []byte) (int, error) {
	if p.panicOnRead {
		panic("decoder bug")
	}
	return p.Conn.Read(b)
}

// lab dials in-memory devices and hands their ends to the test.
type lab struct {
	devices     chan net.Conn
	panicOnRead bool
	err         error
}

func newLab() *lab { return &lab{devices: make(chan net.Conn, 16)} }

func (l *lab) dial(ctx context.Context, _ Size, _ Asker) (Transport, error) {
	if l.err != nil {
		<-ctx.Done()
		return nil, l.err
	}
	engineEnd, deviceEnd := net.Pipe()
	l.devices <- deviceEnd
	return &pipeTransport{Conn: engineEnd, panicOnRead: l.panicOnRead}, nil
}

func (l *lab) device(t *testing.T) net.Conn {
	t.Helper()
	select {
	case device := <-l.devices:
		t.Cleanup(func() { device.Close() })
		return device
	case <-time.After(5 * time.Second):
		t.Fatal("no connection reached the device")
	}
	return nil
}

func newTestSession(t *testing.T, l *lab, options Options) *Session {
	t.Helper()
	settings, _ := keys.Parse("", "", "", false)
	options.FlushEvery = max(options.FlushEvery, time.Millisecond)
	s := New("t1", Spec{Name: "Bay 1", Protocol: "tcp", Address: "10.0.0.9:23", Keys: settings, Dial: l.dial}, options)
	t.Cleanup(func() { s.Close(5 * time.Second) })
	return s
}

// collector reads everything a device receives.
type collector struct {
	mu   sync.Mutex
	data []byte
}

func collect(device net.Conn) *collector {
	c := &collector{}
	go func() {
		buffer := make([]byte, 4096)
		for {
			n, err := device.Read(buffer)
			c.mu.Lock()
			c.data = append(c.data, buffer[:n]...)
			c.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	return c
}

func (c *collector) text() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return string(c.data)
}

// page is a fake browser tab attached to a session.
type page struct {
	t        *testing.T
	s        *Session
	a        *Attachment
	frames   chan []byte
	closed   chan struct{}
	once     sync.Once
	reason   string
	out      []byte
	next     uint64
	acks     map[uint32]uint32
	refused  []string
	states   []Info
	skipped  uint64
	autoFlow bool
}

func (p *page) Send(frame []byte) error {
	select {
	case p.frames <- frame:
		return nil
	case <-p.closed:
		return errors.New("socket closed")
	}
}

func (p *page) Close(reason string) { p.once.Do(func() { p.reason = reason; close(p.closed) }) }

func attach(t *testing.T, s *Session, after uint64) *page {
	t.Helper()
	p := &page{t: t, s: s, frames: make(chan []byte, 1024), closed: make(chan struct{}), next: after,
		acks: map[uint32]uint32{}, autoFlow: true}
	a, err := s.Attach(p, after)
	if err != nil {
		t.Fatal(err)
	}
	p.a = a
	return p
}

func (p *page) take(frame []byte) {
	body := frame[1:]
	switch frame[0] {
	case wire.TypeOutput:
		if offset := binary.BigEndian.Uint64(body); offset != p.next {
			p.t.Fatalf("output at %d, expected %d", offset, p.next)
		}
		p.out = append(p.out, body[8:]...)
		p.next += uint64(len(body) - 8)
		if p.autoFlow {
			_ = p.s.Flow(p.a, p.next)
		}
	case wire.TypeState:
		var info Info
		if err := json.Unmarshal(body, &info); err != nil {
			p.t.Fatal(err)
		}
		p.states = append(p.states, info)
	case wire.TypeAck:
		epoch, seq := binary.BigEndian.Uint32(body), binary.BigEndian.Uint32(body[4:])
		p.acks[epoch] = max(p.acks[epoch], seq)
	case wire.TypeSkipped:
		count := binary.BigEndian.Uint64(body)
		p.skipped += count
		p.next += count
	case wire.TypeRefused:
		p.refused = append(p.refused, string(body[8:]))
	}
}

func (p *page) until(what string, done func() bool) {
	p.t.Helper()
	deadline := time.After(10 * time.Second)
	for !done() {
		select {
		case frame := <-p.frames:
			p.take(frame)
		case <-deadline:
			p.t.Fatalf("page waited for %s", what)
		}
	}
}

func (p *page) state() Info {
	if len(p.states) == 0 {
		return Info{}
	}
	return p.states[len(p.states)-1]
}

func (p *page) untilState(state string) Info {
	p.t.Helper()
	p.until("state "+state, func() bool { return p.state().State == state })
	return p.state()
}

func (p *page) send(epoch, seq uint32, text string) error {
	return p.s.Input(p.a, epoch, seq, []byte(text))
}

func eventually(t *testing.T, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !done(); time.Sleep(2 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("waited for %s", what)
		}
	}
}
