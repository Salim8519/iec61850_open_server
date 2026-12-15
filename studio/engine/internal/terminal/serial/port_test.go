package serial

import (
	"context"
	"errors"
	"io/fs"
	"reflect"
	"testing"
	"time"

	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"

	"studio-engine/internal/terminal/saved"
	"studio-engine/internal/terminal/session"
)

func checked(t *testing.T, line saved.SerialLine) saved.Session {
	t.Helper()
	s, err := saved.Check(saved.Session{Protocol: "serial", SerialLine: line})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func dialed(t *testing.T, b *bench, s saved.Session) (*Conn, *fakePort) {
	t.Helper()
	transport, err := Dialer(s, b.options())(context.Background(), session.Size{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	c := transport.(*Conn)
	t.Cleanup(func() { c.Close() })
	return c, b.nextOpened(t)
}

// TERM-44: the line settings and DTR/RTS levels are set as the port opens, Break holds the line
// 400 ms, the list names USB adapters in number order, and a busy or missing port is named.
func TestLineSettingsBreakAndBusyPort(t *testing.T) {
	b := newBench(ftdi)
	c, port := dialed(t, b, checked(t, saved.SerialLine{SerialPort: "com3", Baud: 19200, DataBits: 7, Parity: "even",
		StopBits: "2", DTR: "off"}))
	want := &serial.Mode{BaudRate: 19200, DataBits: 7, Parity: serial.EvenParity, StopBits: serial.TwoStopBits,
		InitialStatusBits: &serial.ModemOutputBits{DTR: false, RTS: true}}
	if port.name != "COM3" || !reflect.DeepEqual(port.mode, want) {
		t.Fatalf("opened %s with %+v %+v", port.name, port.mode, port.mode.InitialStatusBits)
	}
	if c.Describe().Text != "FT232R USB UART" || port.written() != "" {
		t.Fatalf("detail %q, wrote %q on open", c.Describe().Text, port.written())
	}
	if err := c.Break(); err != nil || len(port.breaks) != 1 || port.breaks[0] != 400*time.Millisecond {
		t.Fatalf("break %v %v", port.breaks, err)
	}
	if _, err := c.Write([]byte{0x00, 0x11, 0x13, 0xff}); err != nil || port.written() != "\x00\x11\x13\xff" {
		t.Fatalf("without flow control every byte goes: %q %v", port.written(), err)
	}

	b.plug(&enumerator.PortDetails{Name: "COM10"}, ftdi, &enumerator.PortDetails{Name: "COM1"})
	list, err := Ports(b.options())
	if err != nil || len(list) != 3 || list[0].Name != "COM1" || list[1].Name != "COM3" || list[2].Name != "COM10" ||
		list[1].Product != "FT232R USB UART" || list[1].SerialNumber != "FT1234" || !list[1].USB {
		t.Fatalf("%+v %v", list, err)
	}

	s := checked(t, saved.SerialLine{SerialPort: "COM3"})
	open := func(err error) error {
		b.openErr = err
		_, dialErr := Dialer(s, b.options())(context.Background(), session.Size{}, nil)
		return dialErr
	}
	var end *session.EndError
	if err := open(&serial.PortError{}); !errors.As(err, &end) || end.Reason != session.ConnectFailed ||
		session.Words(end.Reason, s.Address(), end.Detail) != "Could not connect to COM3 · 9600 8N1 (COM3 is in use by another program)" {
		t.Fatalf("busy: %v", err) // the library's zero PortError is PortBusy
	}
	if err := open(fs.ErrNotExist); !errors.As(err, &end) || end.Reason != session.PortGone || end.Detail != "not on this PC" {
		t.Fatalf("missing: %v", err)
	}
	if err := open(errors.New("odd driver")); err == nil || err.Error() != "odd driver" {
		t.Fatalf("other: %v", err) // the session words it as "Could not connect" with the text
	}
	b.openErr = nil
	b.plug()
	usb := checked(t, saved.SerialLine{SerialPort: "COM3", USBSerial: "FT1234"})
	if _, err := Dialer(usb, b.options())(context.Background(), session.Size{}, nil); !errors.As(err, &end) ||
		end.Reason != session.PortGone {
		t.Fatalf("adapter not plugged in: %v", err)
	}
}

// XON/XOFF: the device's XOFF holds writing until its XON; both characters are not shown;
// closing the port frees a held write.
func TestXonXoffHoldsWriting(t *testing.T) {
	b := newBench(ftdi)
	c, port := dialed(t, b, checked(t, saved.SerialLine{SerialPort: "COM3", Flow: "xonxoff"}))
	port.reads <- []byte("a\x13b")
	buffer := make([]byte, 16)
	if n, err := c.Read(buffer); err != nil || string(buffer[:n]) != "ab" {
		t.Fatalf("read %q %v", buffer[:n], err)
	}
	done := make(chan error, 1)
	go func() { _, err := c.Write([]byte("held")); done <- err }()
	time.Sleep(20 * time.Millisecond)
	if port.written() != "" {
		t.Fatalf("written during XOFF: %q", port.written())
	}
	port.reads <- []byte{xon}
	go func() { _, _ = c.Read(buffer) }()
	if err := <-done; err != nil || port.written() != "held" {
		t.Fatalf("after XON: %q %v", port.written(), err)
	}

	c2, port2 := dialed(t, b, checked(t, saved.SerialLine{SerialPort: "COM3", Flow: "xonxoff"}))
	port2.reads <- []byte{xoff, 'z'}
	if n, _ := c2.Read(buffer); string(buffer[:n]) != "z" {
		t.Fatalf("read %q", buffer[:n])
	}
	go func() { _, err := c2.Write([]byte("never")); done <- err }()
	time.Sleep(10 * time.Millisecond)
	c2.Close()
	if err := <-done; err == nil || port2.written() != "" {
		t.Fatalf("held write after close: %v %q", err, port2.written())
	}
}
