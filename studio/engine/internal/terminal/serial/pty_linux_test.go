//go:build linux

package serial

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
	"time"

	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"
	"golang.org/x/sys/unix"

	"studio-engine/internal/terminal/saved"
	"studio-engine/internal/terminal/session"
)

// openPTY makes a pseudo-terminal pair: the test holds the device end, the port is the other.
func openPTY(t *testing.T) (*os.File, string) {
	t.Helper()
	device, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("no pseudo-terminals here: %v", err)
	}
	t.Cleanup(func() { device.Close() })
	if err := unix.IoctlSetPointerInt(int(device.Fd()), unix.TIOCSPTLCK, 0); err != nil {
		t.Fatal(err)
	}
	number, err := unix.IoctlGetInt(int(device.Fd()), unix.TIOCGPTN)
	if err != nil {
		t.Fatal(err)
	}
	return device, fmt.Sprintf("/dev/pts/%d", number)
}

// The real library on a Linux pseudo-terminal pair (the plan's virtual pair): the line
// settings reach the port's termios, and all 256 byte values pass unchanged both ways.
// Break and the DTR/RTS lines have no meaning on a pseudo-terminal; the fake port covers them.
func TestRealPortOnAPseudoTerminal(t *testing.T) {
	device, name := openPTY(t)
	options := Options{
		Open: func(name string, mode *serial.Mode) (Port, error) {
			mode.InitialStatusBits = nil // a pseudo-terminal has no DTR or RTS line
			port, err := serial.Open(name, mode)
			if err != nil {
				return nil, err
			}
			return port, nil
		},
		List: func() ([]*enumerator.PortDetails, error) { return nil, nil },
	}
	s, err := saved.Check(saved.Session{Protocol: "serial",
		SerialLine: saved.SerialLine{SerialPort: name, Baud: 19200, DataBits: 7, Parity: "odd", StopBits: "2"}})
	if err != nil {
		t.Fatal(err)
	}
	transport, err := Dialer(s, options)(context.Background(), session.Size{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { transport.Close() })

	if fd, err := unix.Open(name, unix.O_RDWR|unix.O_NOCTTY|unix.O_NONBLOCK, 0); err == nil {
		termios, err := unix.IoctlGetTermios(fd, unix.TCGETS)
		unix.Close(fd)
		if err != nil {
			t.Fatal(err)
		}
		// Linux forces CS8 and clears PARENB on every pseudo-terminal, so the data bits and the
		// parity switch cannot be read back here (TestLineSettingsBreakAndBusyPort checks the
		// mode given to the port); speed, stop bits and the odd-parity flag can.
		if termios.Cflag&unix.CBAUD != unix.B19200 || termios.Cflag&(unix.PARODD|unix.CSTOPB) != unix.PARODD|unix.CSTOPB {
			t.Fatalf("termios cflag %#o", termios.Cflag)
		}
	} else {
		t.Logf("termios not read back (the port is held exclusively): %v", err)
	}

	all := make([]byte, 256)
	for i := range all {
		all[i] = byte(i)
	}
	if _, err := device.Write(all); err != nil {
		t.Fatal(err)
	}
	got := make([]byte, 0, 256)
	buffer := make([]byte, 256)
	for len(got) < 256 {
		n, err := transport.Read(buffer)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, buffer[:n]...)
	}
	if !bytes.Equal(got, all) {
		t.Fatalf("device to port changed bytes: % x", got)
	}

	if _, err := transport.Write(all); err != nil {
		t.Fatal(err)
	}
	_ = device.SetReadDeadline(time.Now().Add(5 * time.Second))
	back := make([]byte, 256)
	if _, err := io.ReadFull(device, back); err != nil || !bytes.Equal(back, all) {
		t.Fatalf("port to device changed bytes: % x %v", back, err)
	}

	device.Close() // the far end goes away, as an unplugged adapter does
	var end *session.EndError
	if _, err := transport.Read(buffer); !errors.As(err, &end) || end.Reason != session.PortGone {
		t.Fatalf("after the far end closed: %v", err)
	}
}
