package session

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// TERM-21: a panic in one session's reader ends that session as Failed with a reason; the
// process and another session keep running.
func TestOneFailingSessionLeavesTheOthers(t *testing.T) {
	broken := newLab()
	broken.panicOnRead = true
	healthy := newLab()
	bad := newTestSession(t, broken, Options{})
	good := newTestSession(t, healthy, Options{})
	badPage, goodPage := attach(t, bad, 0), attach(t, good, 0)
	_, _ = bad.Connect()
	_ = broken.device(t)
	epoch, _ := good.Connect()
	device := collect(healthy.device(t))
	info := badPage.untilState(Failed)
	if info.Reason != string(Internal) || !strings.Contains(info.Words, "ScadaBench keeps running") {
		t.Fatalf("failed with %+v", info)
	}
	goodPage.untilState(Connected)
	_ = goodPage.send(epoch, 1, "still here")
	eventually(t, "the healthy device", func() bool { return device.text() == "still here" })
	if !bad.Close(time.Second) {
		t.Fatal("the failed session's goroutines did not end")
	}
}

// A dialer that panics is caught the same way.
func TestAPanickingDialerFailsOnlyItsTab(t *testing.T) {
	s := New("t9", Spec{Protocol: "tcp", Address: "x:1", Dial: func(context.Context, Size, Asker) (Transport, error) {
		panic("bad dialer")
	}}, Options{})
	p := attach(t, s, 0)
	_, _ = s.Connect()
	if info := p.untilState(Failed); info.Reason != string(Internal) {
		t.Fatal(info)
	}
	if !s.Close(time.Second) {
		t.Fatal("goroutines left")
	}
}

// Closing a tab while it connects ends the dial at once.
func TestClosingWhileConnectingReturnsQuickly(t *testing.T) {
	l := newLab()
	l.err = errors.New("unreachable")
	s := New("t2", Spec{Protocol: "tcp", Address: "x:1", Dial: l.dial}, Options{ConnectTimeout: time.Hour})
	_, _ = s.Connect()
	started := time.Now()
	if !s.Close(2*time.Second) || time.Since(started) > time.Second {
		t.Fatal("close waited for the connect timeout")
	}
	if _, err := s.Connect(); !errors.Is(err, ErrClosed) {
		t.Fatal("a closed tab connected again")
	}
}
