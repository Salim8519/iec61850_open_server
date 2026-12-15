package session

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"studio-engine/internal/terminal/keys"
)

// TERM-30: 10,000 frames with duplicates and a page reload that resends everything not yet
// acknowledged reach the device exactly once, in order.
func TestEachKeystrokeIsWrittenExactlyOnce(t *testing.T) {
	l := newLab()
	s := newTestSession(t, l, Options{})
	p := attach(t, s, 0)
	epoch, _ := s.Connect()
	device := collect(l.device(t))
	p.untilState(Connected)
	random := rand.New(rand.NewSource(30))
	var want strings.Builder
	const frames = 10000
	for seq := uint32(1); seq <= frames; seq++ {
		text := fmt.Sprintf("<%d>", seq)
		want.WriteString(text)
		if err := p.send(epoch, seq, text); err != nil {
			t.Fatal(err)
		}
		if random.Intn(10) == 0 { // a resend of something already sent
			again := uint32(1 + random.Intn(int(seq)))
			if err := p.send(epoch, again, fmt.Sprintf("<%d>", again)); err != nil {
				t.Fatal(err)
			}
		}
		if seq == frames/2 { // reload: the new page resends what the old one had not seen acknowledged
			p.until("some acks", func() bool { return p.acks[epoch] > 0 })
			acked := p.acks[epoch]
			p = attach(t, s, p.next)
			for again := acked + 1; again <= seq; again++ {
				if err := p.send(epoch, again, fmt.Sprintf("<%d>", again)); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	p.until("every ack", func() bool { return p.acks[epoch] == frames })
	eventually(t, "the device to read everything", func() bool { return len(device.text()) >= want.Len() })
	time.Sleep(20 * time.Millisecond)
	if device.text() != want.String() {
		t.Fatalf("device received %d bytes, want %d; first difference near %q", len(device.text()), want.Len(),
			firstDifference(device.text(), want.String()))
	}
	if len(p.refused) != 0 {
		t.Fatalf("refused %v", p.refused)
	}
}

func firstDifference(got, want string) string {
	for i := range min(len(got), len(want)) {
		if got[i] != want[i] {
			return got[max(0, i-10):min(len(got), i+10)]
		}
	}
	return "length"
}

// TERM-31: input for an earlier connection, or typed while connecting or closed, is refused
// and never sent later; a resend of input the old connection wrote is acknowledged.
func TestInputForAnOldConnectionIsNeverSent(t *testing.T) {
	l := newLab()
	s := newTestSession(t, l, Options{})
	p := attach(t, s, 0)
	first, _ := s.Connect()
	oldDevice := collect(l.device(t))
	p.untilState(Connected)
	_ = p.send(first, 1, "show version\r")
	p.until("ack 1", func() bool { return p.acks[first] == 1 })
	eventually(t, "the device to read the command", func() bool { return oldDevice.text() == "show version\r" })
	s.Disconnect()
	p.untilState(Closed)
	_ = p.send(first, 2, "reload\r") // typed after the connection closed
	p.until("refusal", func() bool { return len(p.refused) == 1 })
	second, _ := s.Connect()
	newDevice := collect(l.device(t))
	p.untilState(Connected)
	_ = p.send(first, 2, "reload\r") // the old page resends for the old connection
	_ = p.send(first, 1, "show version\r")
	p.until("old refusal", func() bool { return len(p.refused) == 2 })
	_ = p.send(second, 1, "x")
	p.until("ack on the new connection", func() bool { return p.acks[second] == 1 })
	if p.refused[0] != refusedNotConnect || p.refused[1] != refusedOld || p.acks[first] != 1 {
		t.Fatalf("refused %v acks %v", p.refused, p.acks)
	}
	// The pipe's write returns before the collector stores the bytes: wait for it.
	eventually(t, "the device to read x", func() bool { return newDevice.text() == "x" })
	if oldDevice.text() != "show version\r" {
		t.Fatalf("old device %q, new device %q", oldDevice.text(), newDevice.text())
	}
	if second != first+1 {
		t.Fatalf("epochs %d then %d", first, second)
	}
}

func TestTypingWhileConnectingIsRefused(t *testing.T) {
	l := newLab()
	l.err = errors.New("never answers")
	s := newTestSession(t, l, Options{ConnectTimeout: time.Hour})
	p := attach(t, s, 0)
	epoch, _ := s.Connect()
	p.untilState(Connecting)
	_ = p.send(epoch, 1, "a")
	p.until("refusal", func() bool { return len(p.refused) == 1 })
	if p.refused[0] != refusedNotConnect {
		t.Fatal(p.refused)
	}
}

// TERM-36: view only sends nothing.
func TestViewOnlySendsNothing(t *testing.T) {
	l := newLab()
	s := newTestSession(t, l, Options{})
	p := attach(t, s, 0)
	epoch, _ := s.Connect()
	device := collect(l.device(t))
	p.untilState(Connected)
	s.SetViewOnly(true)
	_ = p.send(epoch, 1, "conf t\r")
	p.until("refusal", func() bool { return len(p.refused) == 1 })
	_ = p.send(epoch, 1, "conf t\r") // a resend of the refused frame is refused again
	p.until("second refusal", func() bool { return len(p.refused) == 2 })
	s.SetViewOnly(false)
	_ = p.send(epoch, 2, "y")
	p.until("ack", func() bool { return p.acks[epoch] == 2 })
	eventually(t, "the device to read y", func() bool { return device.text() != "" })
	if device.text() != "y" || p.refused[0] != refusedViewOnly || p.refused[1] != refusedViewOnly {
		t.Fatalf("device %q refused %v", device.text(), p.refused)
	}
}

func TestOutOfOrderInputClosesThePageNotTheSession(t *testing.T) {
	l := newLab()
	s := newTestSession(t, l, Options{})
	p := attach(t, s, 0)
	epoch, _ := s.Connect()
	device := collect(l.device(t))
	p.untilState(Connected)
	if err := p.send(epoch, 2, "skipped one"); !errors.Is(err, ErrOutOfOrder) {
		t.Fatalf("gap accepted: %v", err)
	}
	time.Sleep(20 * time.Millisecond)
	if device.text() != "" || s.Info().State != Connected {
		t.Fatalf("device %q state %s", device.text(), s.Info().State)
	}
}

func TestLocalEchoShowsWrittenInput(t *testing.T) {
	l := newLab()
	s := newTestSession(t, l, Options{})
	s.spec.Keys, _ = keys.Parse("crlf", "", "", true)
	p := attach(t, s, 0)
	epoch, _ := s.Connect()
	device := collect(l.device(t))
	p.untilState(Connected)
	_ = p.send(epoch, 1, "AT\r")
	p.until("echo", func() bool { return string(p.out) == "AT\r\n" })
	eventually(t, "device", func() bool { return device.text() == "AT\r\n" })
}

// echoingTransport says whether the device echoes, as Telnet's ECHO option does.
type echoingTransport struct {
	Transport
	echoes *atomic.Bool
}

func (e *echoingTransport) DeviceEchoes() bool { return e.echoes.Load() }

// Local echo "auto" on Telnet shows typed text only while the device does not echo it.
func TestLocalEchoFollowsTheDevice(t *testing.T) {
	l := newLab()
	s := newTestSession(t, l, Options{})
	echoes := &atomic.Bool{}
	s.spec.EchoFollowsDevice = true
	s.spec.Dial = func(ctx context.Context, size Size, ask Asker) (Transport, error) {
		transport, err := l.dial(ctx, size, ask)
		if err != nil {
			return nil, err
		}
		return &echoingTransport{Transport: transport, echoes: echoes}, nil
	}
	p := attach(t, s, 0)
	epoch, _ := s.Connect()
	device := collect(l.device(t))
	p.untilState(Connected)
	_ = p.send(epoch, 1, "a")
	p.until("local echo", func() bool { return string(p.out) == "a" })
	echoes.Store(true)
	_ = p.send(epoch, 2, "b")
	eventually(t, "device", func() bool { return device.text() == "ab" })
	p.until("ack", func() bool { return p.acks[epoch] == 2 })
	time.Sleep(20 * time.Millisecond)
	p.until("queued frames", func() bool { return len(p.frames) == 0 })
	if string(p.out) != "a" {
		t.Fatalf("echoed while the device echoes: %q", p.out)
	}
}
