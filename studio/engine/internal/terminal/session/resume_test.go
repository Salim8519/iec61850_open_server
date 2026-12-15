package session

import (
	"bytes"
	"math/rand"
	"testing"
	"time"
)

// TERM-20: a reload in the middle of 5 MB of output continues at the page's last offset
// without a gap or a duplicate; a page behind the ring is told exactly how much is gone.
func TestReloadResumesFromTheLastOffset(t *testing.T) {
	l := newLab()
	s := newTestSession(t, l, Options{RingBytes: 1 << 20})
	p := attach(t, s, 0)
	_, _ = s.Connect()
	device := l.device(t)
	p.untilState(Connected)
	stream := make([]byte, 5<<20)
	rand.New(rand.NewSource(20)).Read(stream)
	go func() { _, _ = device.Write(stream) }()
	p.until("2 MB", func() bool { return p.next >= 2<<20 })
	at := p.next
	reloaded := attach(t, s, at)
	reloaded.until("the rest", func() bool { return reloaded.next == uint64(len(stream)) })
	if reloaded.skipped != 0 || !bytes.Equal(append(p.out[:at:at], reloaded.out...), stream) {
		t.Fatalf("resume at %d lost or doubled bytes (skipped %d)", at, reloaded.skipped)
	}
	if p.reason != "opened elsewhere" {
		t.Fatalf("first page closed with %q", p.reason)
	}
	fresh := attach(t, s, 0) // a new page has nothing: the ring's 1 MB and the count before it
	fresh.until("the ring", func() bool { return fresh.next == uint64(len(stream)) })
	if fresh.skipped != uint64(len(stream)-1<<20) || !bytes.Equal(fresh.out, stream[len(stream)-1<<20:]) {
		t.Fatalf("fresh page skipped %d and got %d bytes", fresh.skipped, len(fresh.out))
	}
}

// A tab with no page keeps its connection; the device waits once a window is undrawn.
func TestTheConnectionOutlivesThePage(t *testing.T) {
	l := newLab()
	s := newTestSession(t, l, Options{})
	p := attach(t, s, 0)
	_, _ = s.Connect()
	device := l.device(t)
	p.untilState(Connected)
	s.Detach(p.a, "page closed")
	written := make(chan int, 1)
	go func() {
		n, _ := device.Write(bytes.Repeat([]byte("x"), 300<<10))
		written <- n
	}()
	select {
	case <-written:
		t.Fatal("300 KB were taken with no page drawing")
	case <-time.After(100 * time.Millisecond):
	}
	back := attach(t, s, 0)
	back.until("all output", func() bool { return back.next == 300<<10 })
	if <-written != 300<<10 || back.state().State != Connected {
		t.Fatalf("state %s", back.state().State)
	}
}

// A reloaded page starts with no numbers of its own: STATE carries the last seq taken in this
// connection, so its first key continues after it instead of being taken for a resend.
func TestANewPageContinuesAfterTheLastSeq(t *testing.T) {
	l := newLab()
	s := newTestSession(t, l, Options{})
	p := attach(t, s, 0)
	epoch, _ := s.Connect()
	device := collect(l.device(t))
	p.untilState(Connected)
	for seq, key := range []string{"a", "b", "c"} {
		_ = p.send(epoch, uint32(seq+1), key)
	}
	p.until("three acks", func() bool { return p.acks[epoch] == 3 })
	reloaded := attach(t, s, p.next)
	info := reloaded.untilState(Connected)
	if info.Seq != 3 || info.Epoch != epoch {
		t.Fatalf("state after reload: %+v", info)
	}
	_ = reloaded.send(epoch, info.Seq+1, "d")
	reloaded.until("ack 4", func() bool { return reloaded.acks[epoch] == 4 })
	eventually(t, "the device to read d", func() bool { return device.text() == "abcd" })
}
