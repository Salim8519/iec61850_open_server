package session

import (
	"bytes"
	"context"
	"math/rand"
	"testing"
	"time"
)

// TERM-51: a page that stops drawing never grows the engine's memory: the session stops
// reading, the device waits, and nothing is lost once the page draws again.
func TestSlowPageNeverGrowsMemory(t *testing.T) {
	l := newLab()
	const window = 64 << 10
	s := newTestSession(t, l, Options{Window: window})
	p := attach(t, s, 0)
	p.autoFlow = false
	_, _ = s.Connect()
	device := l.device(t)
	p.untilState(Connected)
	stream := make([]byte, 4<<20)
	rand.New(rand.NewSource(51)).Read(stream)
	finished := make(chan struct{})
	go func() {
		_, _ = device.Write(stream)
		close(finished)
	}()
	p.until("a full window", func() bool { return p.next >= window })
	time.Sleep(50 * time.Millisecond)
	s.mu.Lock()
	held, undrawn := len(s.ring.buf), s.ring.end-s.drawn
	s.mu.Unlock()
	if undrawn > window+readBuffer || held > 2*(window+readBuffer) {
		t.Fatalf("with no FLOW the engine holds %d bytes (%d undrawn)", held, undrawn)
	}
	select {
	case <-finished:
		t.Fatal("the device was not made to wait")
	default:
	}
	p.autoFlow = true
	_ = s.Flow(p.a, p.next)
	p.until("everything", func() bool { return p.next == uint64(len(stream)) })
	<-finished
	if !bytes.Equal(p.out, stream) || p.skipped != 0 {
		t.Fatal("bytes were lost or changed")
	}
}

// An unpausable transport (serial) keeps being read; the page is told what it missed.
type serialLike struct{ *pipeTransport }

func (serialLike) Unpausable() {}

func TestUnpausableOutputIsCountedWhenSkipped(t *testing.T) {
	l := newLab()
	s := newTestSession(t, l, Options{Window: 16 << 10, RingBytes: 64 << 10})
	s.spec.Dial = func(ctx context.Context, size Size, _ Asker) (Transport, error) {
		transport, err := l.dial(ctx, size, nil)
		return serialLike{transport.(*pipeTransport)}, err
	}
	p := attach(t, s, 0)
	p.autoFlow = false
	_, _ = s.Connect()
	device := l.device(t)
	p.untilState(Connected)
	stream := bytes.Repeat([]byte("0123456789abcdef"), 32<<10) // 512 KB
	if _, err := device.Write(stream); err != nil {
		t.Fatal("serial output was held back")
	}
	p.autoFlow = true
	_ = s.Flow(p.a, p.next)
	p.until("the end", func() bool { return p.next == uint64(len(stream)) })
	if p.skipped == 0 || uint64(len(p.out))+p.skipped != uint64(len(stream)) ||
		!bytes.Equal(p.out[len(p.out)-1024:], stream[len(stream)-1024:]) {
		t.Fatalf("skipped %d, drew %d", p.skipped, len(p.out))
	}
}

// Keystrokes leave even while output waits for the page (no deadlock on a full window).
func TestInputIsWrittenWhileOutputWaits(t *testing.T) {
	l := newLab()
	s := newTestSession(t, l, Options{Window: 16 << 10})
	p := attach(t, s, 0)
	p.autoFlow = false
	epoch, _ := s.Connect()
	device := l.device(t)
	p.untilState(Connected)
	go func() { _, _ = device.Write(make([]byte, 1<<20)) }()
	p.until("a full window", func() bool { return p.next >= 16<<10 })
	got := make(chan string, 1)
	go func() {
		buffer := make([]byte, 16)
		n, _ := device.Read(buffer)
		got <- string(buffer[:n])
	}()
	_ = p.send(epoch, 1, "\x03")
	select {
	case text := <-got:
		if text != "\x03" {
			t.Fatalf("device read %q", text)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Ctrl+C was held behind undrawn output")
	}
}
