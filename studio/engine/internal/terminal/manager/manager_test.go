package manager

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"studio-engine/internal/terminal/saved"
	"studio-engine/internal/terminal/session"
)

type idle struct{ net.Conn }

func (idle) Resize(int, int) error { return nil }

func pipeDialers() Dialers {
	return Dialers{"tcp": func(saved.Session) session.DialFunc {
		return func(context.Context, session.Size, session.Asker) (session.Transport, error) {
			engine, device := net.Pipe()
			go func() { _, _ = device.Read(make([]byte, 1)) }()
			return idle{engine}, nil
		}
	}}
}

func TestTokensAreSingleUseAndExpire(t *testing.T) {
	m := New(pipeDialers(), session.Options{})
	defer m.Shutdown(time.Second)
	opened, err := m.Open(saved.Session{Protocol: "tcp", Host: "10.0.0.5", Port: 4001})
	if err != nil {
		t.Fatal(err)
	}
	if opened.Tab.Address != "10.0.0.5:4001" || opened.Tab.Epoch != 1 || opened.Tab.Name != "10.0.0.5:4001" {
		t.Fatalf("%+v", opened.Tab)
	}
	if _, err := m.Claim("t-other", opened.Token); !errors.Is(err, ErrToken) {
		t.Fatal("a token opened another tab")
	}
	if tab, err := m.Claim(opened.Tab.ID, opened.Token); err != nil || tab.ID() != opened.Tab.ID {
		t.Fatal(err)
	}
	if _, err := m.Claim(opened.Tab.ID, opened.Token); !errors.Is(err, ErrToken) {
		t.Fatal("a token was used twice")
	}
	late, _ := m.Grant(opened.Tab.ID)
	m.now = func() time.Time { return time.Now().Add(TokenLife + time.Second) }
	if _, err := m.Claim(opened.Tab.ID, late); !errors.Is(err, ErrToken) {
		t.Fatal("an expired token was accepted")
	}
}

func TestProtocolsNotBuiltYetAreRefusedInWords(t *testing.T) {
	m := New(pipeDialers(), session.Options{})
	_, err := m.Open(saved.Session{Protocol: "ssh", Host: "10.0.0.1"})
	var input InputError
	if !errors.As(err, &input) || !strings.Contains(err.Error(), "SSH sessions are not available") {
		t.Fatal(err)
	}
	if _, err = m.Open(saved.Session{Protocol: "tcp", Host: "bad host"}); !errors.As(err, &input) {
		t.Fatal(err)
	}
}

func TestTheTabLimitAndClosing(t *testing.T) {
	m := New(pipeDialers(), session.Options{})
	var first string
	for index := 0; index < MaxTabs; index++ {
		opened, err := m.Open(saved.Session{Protocol: "tcp", Host: "10.0.0.5", Port: 4001 + index})
		if err != nil {
			t.Fatal(err)
		}
		if index == 0 {
			first = opened.Tab.ID
		}
	}
	if _, err := m.Open(saved.Session{Protocol: "tcp", Host: "10.0.0.5", Port: 9}); !errors.Is(err, ErrTooManyTab) {
		t.Fatal(err)
	}
	if tabs := m.Tabs(); len(tabs) != MaxTabs || tabs[0].ID != first {
		t.Fatalf("%d tabs, first %s", len(tabs), tabs[0].ID)
	}
	if m.Close(first) != nil || m.Close(first) != ErrNoTab || m.Tab(first) != nil {
		t.Fatal("close")
	}
	if late := m.Shutdown(2 * time.Second); len(late) != 0 {
		t.Fatalf("still closing: %v", late)
	}
	if _, err := m.Open(saved.Session{Protocol: "tcp", Host: "10.0.0.5", Port: 9}); !errors.Is(err, ErrStopping) {
		t.Fatal("opened while stopping")
	}
}

// gone is a serial port whose adapter is already unplugged.
type gone struct{ idle }

func (gone) Read([]byte) (int, error) {
	return 0, &session.EndError{Reason: session.PortGone, Detail: "cable unplugged"}
}

type never struct{}

func (never) Name() string { return "COM3" }

func (never) Wait(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }

// A protocol's waiter reaches its tabs: an unplugged serial adapter leaves the tab waiting.
func TestSerialTabsGetTheirWaiter(t *testing.T) {
	dialers := Dialers{"serial": func(saved.Session) session.DialFunc {
		return func(context.Context, session.Size, session.Asker) (session.Transport, error) {
			engine, _ := net.Pipe()
			return gone{idle{engine}}, nil
		}
	}}
	m := New(dialers, session.Options{}).WithWaiters(Waiters{"serial": func(saved.Session) session.Waiter { return never{} }})
	defer m.Shutdown(time.Second)
	opened, err := m.Open(saved.Session{Protocol: "serial", SerialLine: saved.SerialLine{SerialPort: "COM3"}})
	if err != nil || opened.Tab.Address != "COM3 · 9600 8N1" {
		t.Fatalf("%+v %v", opened.Tab, err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		tabs := m.Tabs()
		if len(tabs) == 1 && tabs[0].State == session.Waiting && tabs[0].Words == "Waiting for COM3 (cable unplugged)" {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%+v", tabs)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
