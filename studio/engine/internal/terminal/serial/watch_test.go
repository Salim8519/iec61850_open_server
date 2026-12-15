package serial

import (
	"context"
	"testing"
	"time"

	"go.bug.st/serial/enumerator"

	"studio-engine/internal/terminal/saved"
	"studio-engine/internal/terminal/session"
)

func serialSession(t *testing.T, b *bench, line saved.SerialLine) *session.Session {
	t.Helper()
	s := checked(t, line)
	tab := session.New("t1", session.Spec{Name: s.Name, Protocol: "serial", Address: s.Address(), Keys: s.Keys(),
		Dial: Dialer(s, b.options()), Waiter: Waiter(s, b.options())}, session.Options{})
	t.Cleanup(func() { tab.Close(5 * time.Second) })
	return tab
}

func untilState(t *testing.T, tab *session.Session, state string) session.Info {
	t.Helper()
	until(t, "state "+state, func() bool { return tab.Info().State == state })
	return tab.Info()
}

// TERM-25: an unplugged adapter shows "Waiting for COM3"; the same adapter (by USB serial
// number) is reopened when it is back, even under another COM name, and nothing is sent.
func TestSameAdapterReopensWithoutSending(t *testing.T) {
	b := newBench(ftdi)
	tab := serialSession(t, b, saved.SerialLine{SerialPort: "COM3", USBSerial: "FT1234"})
	first, _ := tab.Connect()
	port := b.nextOpened(t)
	untilState(t, tab, session.Connected)

	b.plug() // unplugged: the port's reads fail and the list no longer has it
	port.Close()
	info := untilState(t, tab, session.Waiting)
	if info.Words != "Waiting for COM3 (cable unplugged)" {
		t.Fatalf("%+v", info)
	}

	other := &enumerator.PortDetails{Name: "COM4", IsUSB: true, SerialNumber: "OTHER"}
	b.plug(other) // another adapter is not taken for it
	time.Sleep(30 * time.Millisecond)
	if tab.Info().State != session.Waiting {
		t.Fatalf("another adapter was opened: %+v", tab.Info())
	}

	back := *ftdi
	back.Name = "COM5"
	b.plug(other, &back) // the same adapter, given another COM name by Windows
	reopened := b.nextOpened(t)
	info = untilState(t, tab, session.Connected)
	if reopened.name != "COM5" || info.Epoch != first+1 || info.Detail.Text != "FT232R USB UART" {
		t.Fatalf("reopened %s: %+v", reopened.name, info)
	}
	time.Sleep(20 * time.Millisecond)
	if reopened.written() != "" || port.written() != "" {
		t.Fatalf("sent on reopen: %q %q", reopened.written(), port.written())
	}
}

// An adapter without a serial number is waited for by its port name; Disconnect stops it.
func TestAnAdapterWithoutSerialNumberIsFoundByName(t *testing.T) {
	plain := &enumerator.PortDetails{Name: "COM7", IsUSB: true, Product: "USB-SERIAL CH340"}
	b := newBench(plain)
	tab := serialSession(t, b, saved.SerialLine{SerialPort: "COM7"})
	_, _ = tab.Connect()
	port := b.nextOpened(t)
	untilState(t, tab, session.Connected)
	b.plug()
	port.Close()
	untilState(t, tab, session.Waiting)
	b.plug(plain)
	if reopened := b.nextOpened(t); reopened.name != "COM7" {
		t.Fatalf("reopened %s", reopened.name)
	}
	untilState(t, tab, session.Connected)
	tab.Disconnect()
	untilState(t, tab, session.Closed)

	w := Waiter(checked(t, saved.SerialLine{SerialPort: "COM9"}), b.options())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := w.Wait(ctx); err == nil || w.Name() != "COM9" {
		t.Fatalf("a cancelled wait returned %v", err)
	}
}
