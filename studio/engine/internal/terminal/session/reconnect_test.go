package session

import (
	"context"
	"io"
	"sync"
	"testing"
	"time"
)

// lossy is a connection the test cuts with a chosen end.
type lossy struct {
	end    chan error
	closed chan struct{}
	once   sync.Once
}

func (l *lossy) Read([]byte) (int, error) {
	select {
	case err := <-l.end:
		return 0, err
	case <-l.closed:
		return 0, io.EOF
	}
}
func (l *lossy) Write(p []byte) (int, error) { return len(p), nil }
func (l *lossy) Resize(int, int) error       { return nil }
func (l *lossy) Close() error                { l.once.Do(func() { close(l.closed) }); return nil }

type cuttable struct {
	opened chan *lossy
	fail   chan error // the next dials fail with these, one each
}

func (c *cuttable) dial(context.Context, Size, Asker) (Transport, error) {
	select {
	case err := <-c.fail:
		return nil, err
	default:
	}
	link := &lossy{end: make(chan error, 1), closed: make(chan struct{})}
	c.opened <- link
	return link, nil
}

func (c *cuttable) next(t *testing.T, within time.Duration) *lossy {
	t.Helper()
	select {
	case link := <-c.opened:
		return link
	case <-time.After(within):
		return nil
	}
}

func cutSession(t *testing.T, auto bool) (*Session, *page, *cuttable) {
	t.Helper()
	c := &cuttable{opened: make(chan *lossy, 8), fail: make(chan error, 8)}
	s := New("t5", Spec{Protocol: "ssh", Address: "10.0.0.2:22", Dial: c.dial, AutoReconnect: auto},
		Options{RetryDelays: []time.Duration{40 * time.Millisecond}})
	t.Cleanup(func() { s.Close(time.Second) })
	p := attach(t, s, 0)
	_, _ = s.Connect()
	return s, p, c
}

// TERM-24: without auto-reconnect nothing connects again until the user asks; a lost link of a
// session that has it counts down (retry_at) and connects again by itself.
func TestNoReconnectWithoutTheUser(t *testing.T) {
	_, p, c := cutSession(t, false)
	c.next(t, 5*time.Second).end <- &EndError{Reason: NetLost}
	if info := p.untilState(Failed); info.RetryAt != 0 {
		t.Fatalf("%+v", info)
	}
	if c.next(t, 300*time.Millisecond) != nil {
		t.Fatal("reconnected without the user")
	}

	s, p, c := cutSession(t, true)
	c.next(t, 5*time.Second).end <- &EndError{Reason: KeepaliveLost}
	p.until("a countdown", func() bool { return p.state().State == Failed && p.state().RetryAt > 0 })
	c.fail <- &EndError{Reason: Refused} // the device is still rebooting: the countdown starts again
	p.until("a second countdown", func() bool { return p.state().Reason == string(Refused) && p.state().RetryAt > 0 })
	if c.next(t, 5*time.Second) == nil {
		t.Fatal("did not reconnect by itself")
	}
	if info := p.untilState(Connected); info.RetryAt != 0 {
		t.Fatalf("%+v", info)
	}
	s.Disconnect()
	if c.next(t, 300*time.Millisecond) != nil {
		t.Fatal("reconnected after the user's Disconnect")
	}
}

// Disconnect during the countdown stops it; the device closing the session or a refused
// sign-in never starts one.
func TestTheCountdownStopsAndSomeEndsNeverRetry(t *testing.T) {
	s, p, c := cutSession(t, true)
	c.next(t, 5*time.Second).end <- &EndError{Reason: NetLost}
	p.until("a countdown", func() bool { return p.state().RetryAt > 0 })
	s.Disconnect()
	p.until("the countdown gone", func() bool { return p.state().RetryAt == 0 })
	if c.next(t, 300*time.Millisecond) != nil {
		t.Fatal("reconnected after Disconnect")
	}
	for _, reason := range []Reason{PeerClosed, AuthRefused, HostKeyChanged} {
		_, _ = s.Connect()
		c.next(t, 5*time.Second).end <- &EndError{Reason: reason}
		p.until("the end", func() bool { return p.state().Reason == string(reason) })
		if p.state().RetryAt != 0 || c.next(t, 200*time.Millisecond) != nil {
			t.Fatalf("%s retried", reason)
		}
	}
}
