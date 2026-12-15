package session

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

// unplugging names its link's end "cable unplugged", as the serial transport does.
type unplugging struct{ Transport }

func (u unplugging) Read(p []byte) (int, error) {
	n, err := u.Transport.Read(p)
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrClosedPipe) {
		err = &EndError{Reason: PortGone, Detail: "cable unplugged"}
	}
	return n, err
}

// gate is a waiter the test opens.
type gate struct {
	back    chan struct{}
	stopped chan struct{}
}

func (g *gate) Name() string { return "COM3" }

func (g *gate) Wait(ctx context.Context) error {
	select {
	case <-g.back:
		return nil
	case <-ctx.Done():
		close(g.stopped)
		return ctx.Err()
	}
}

func waitingSession(t *testing.T) (*Session, *lab, *gate, *page) {
	l := newLab()
	s := newTestSession(t, l, Options{})
	g := &gate{back: make(chan struct{}), stopped: make(chan struct{})}
	s.spec.Waiter = g
	s.spec.Dial = func(ctx context.Context, size Size, ask Asker) (Transport, error) {
		transport, err := l.dial(ctx, size, ask)
		if err != nil {
			return nil, err
		}
		return unplugging{transport}, nil
	}
	return s, l, g, attach(t, s, 0)
}

// TERM-25 (session part): an unplugged device leaves the tab waiting, typing is not sent, and
// the same device coming back reconnects with a new epoch and sends nothing.
func TestAnUnpluggedDeviceIsWaitedFor(t *testing.T) {
	s, l, g, p := waitingSession(t)
	first, _ := s.Connect()
	l.device(t).Close() // unplugged
	info := p.untilState(Waiting)
	if info.Words != "Waiting for COM3 (cable unplugged)" || info.Reason != string(PortGone) {
		t.Fatalf("%+v", info)
	}
	_ = p.send(first, 1, "typed while unplugged")
	p.until("refusal", func() bool { return len(p.refused) == 1 })

	close(g.back) // plugged in again
	device := collect(l.device(t))
	info = p.untilState(Connected)
	if info.Epoch != first+1 {
		t.Fatalf("epoch %d after %d", info.Epoch, first)
	}
	time.Sleep(30 * time.Millisecond)
	if device.text() != "" {
		t.Fatalf("sent on reopen: %q", device.text())
	}
	_ = p.send(info.Epoch, 1, "x")
	eventually(t, "typing after reopen", func() bool { return device.text() == "x" })
}

// Disconnect while waiting stops the wait and closes the tab as the user's choice; Connect
// while waiting tries at once.
func TestDisconnectOrConnectWhileWaiting(t *testing.T) {
	s, l, g, p := waitingSession(t)
	_, _ = s.Connect()
	l.device(t).Close()
	p.untilState(Waiting)
	s.Disconnect()
	info := p.untilState(Closed)
	if info.Words != "Disconnected by you" {
		t.Fatalf("%+v", info)
	}
	select {
	case <-g.stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("the wait went on after Disconnect")
	}

	s2, l2, _, p2 := waitingSession(t)
	_, _ = s2.Connect()
	l2.device(t).Close()
	p2.untilState(Waiting)
	_, _ = s2.Connect()
	l2.device(t)
	p2.untilState(Connected)
}
