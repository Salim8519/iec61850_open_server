package session

import (
	"testing"
	"time"
)

// TERM-50: a keystroke is written at once, and output after a quiet spell reaches the page at
// once; only a busy stream is gathered into frames at most FlushEvery apart.
func TestKeystrokesLeaveAtOnce(t *testing.T) {
	l := newLab()
	const every = 300 * time.Millisecond
	s := newTestSession(t, l, Options{FlushEvery: every})
	p := attach(t, s, 0)
	epoch, _ := s.Connect()
	device := l.device(t)
	p.untilState(Connected)
	got := make(chan time.Time, 1)
	go func() {
		buffer := make([]byte, 8)
		_, _ = device.Read(buffer)
		got <- time.Now()
	}()
	sent := time.Now()
	_ = p.send(epoch, 1, "a")
	if delay := (<-got).Sub(sent); delay > every/3 {
		t.Fatalf("the keystroke took %s to leave", delay)
	}
	time.Sleep(every) // quiet
	start := time.Now()
	_, _ = device.Write([]byte("echo"))
	p.until("the first output", func() bool { return string(p.out) == "echo" })
	if delay := time.Since(start); delay > every/3 {
		t.Fatalf("output after a quiet spell waited %s", delay)
	}
	_, _ = device.Write([]byte("more"))
	p.until("the next output", func() bool { return string(p.out) == "echomore" })
	if delay := time.Since(start); delay < every*2/3 {
		t.Fatalf("busy output was not gathered: second frame after %s", delay)
	}
}
