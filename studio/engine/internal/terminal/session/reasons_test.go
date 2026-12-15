package session

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TERM-22: every end carries one reason and its words; output is kept.
func TestEveryEndHasAReason(t *testing.T) {
	l := newLab()
	s := newTestSession(t, l, Options{})
	p := attach(t, s, 0)
	_, _ = s.Connect()
	device := l.device(t)
	p.untilState(Connected)
	_, _ = device.Write([]byte("bye\r\n"))
	device.Close()
	info := p.untilState(Closed)
	if info.Reason != string(PeerClosed) || info.Words != "Closed by the device" {
		t.Fatalf("%+v", info)
	}
	p.until("output kept", func() bool { return string(p.out) == "bye\r\n" })
	_, _ = s.Connect()
	_ = l.device(t)
	p.untilState(Connected)
	s.Disconnect()
	if info = p.untilState(Closed); info.Reason != string(User) || info.Words != "Disconnected by you" {
		t.Fatalf("%+v", info)
	}
}

func TestDialFailuresAreFailedWithWords(t *testing.T) {
	cases := []struct {
		err   error
		want  Reason
		words string
	}{
		{&EndError{Reason: Refused}, Refused, "Connection refused by 10.0.0.9:23"},
		{&EndError{Reason: Unreachable, Detail: "no route"}, Unreachable, "No route to 10.0.0.9:23 (no route)"},
		{context.DeadlineExceeded, ConnectTimeout, "No answer from 10.0.0.9:23 in 50 ms"},
		{errors.New("dial tcp: lookup bay1: no such host"), ConnectFailed, "Could not connect to 10.0.0.9:23 (no such host)"},
	}
	for _, c := range cases {
		dial := func(ctx context.Context, _ Size, _ Asker) (Transport, error) {
			if errors.Is(c.err, context.DeadlineExceeded) {
				<-ctx.Done()
			}
			return nil, c.err
		}
		s := New("t3", Spec{Protocol: "tcp", Address: "10.0.0.9:23", Dial: dial}, Options{ConnectTimeout: 50 * time.Millisecond})
		p := attach(t, s, 0)
		_, _ = s.Connect()
		info := p.untilState(Failed)
		if info.Reason != string(c.want) || info.Words != c.words {
			t.Fatalf("%v: %+v", c.err, info)
		}
		s.Close(time.Second)
	}
}

func TestEveryReasonHasWords(t *testing.T) {
	for _, reason := range []Reason{PeerClosed, User, KeepaliveLost, NetLost, ResumeFromSleep, PortGone, AuthRefused,
		HostKeyChanged, ConnectTimeout, Refused, Unreachable, AddressGone, ConnectFailed, Internal} {
		words := Words(reason, "h:1", "")
		if words == "" || (reason != Internal && words == Words(Internal, "h:1", "")) {
			t.Fatalf("%s has no words of its own", reason)
		}
	}
}

// The device's last words reach the page before the state that says it closed, even while
// busy output is held back for the next flush.
func TestTheDevicesLastWordsComeBeforeItsEnd(t *testing.T) {
	l := newLab()
	s := newTestSession(t, l, Options{FlushEvery: time.Hour, FlushBytes: 1 << 20})
	p := attach(t, s, 0)
	_, _ = s.Connect()
	device := l.device(t)
	p.untilState(Connected)
	_, _ = device.Write([]byte("hello\r\n"))
	p.until("hello", func() bool { return string(p.out) == "hello\r\n" })
	_, _ = device.Write([]byte("bye\r\n"))
	device.Close()
	p.untilState(Closed)
	if string(p.out) != "hello\r\nbye\r\n" {
		t.Fatalf("the page had %q when the end arrived", p.out)
	}
}
