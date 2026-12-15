// Package serial is the terminal's serial transport (TERM-44, TERM-25) on go.bug.st/serial
// (ADR-0154): line settings and the DTR/RTS levels on open, Break, software XON/XOFF, the port
// list with USB names, words for a busy or missing port, and waiting for an unplugged adapter
// to come back (found again by its USB serial number).
package serial

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"time"

	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"

	"studio-engine/internal/terminal/saved"
	"studio-engine/internal/terminal/session"
)

// Port is what the transport uses of an open port; go.bug.st/serial's Port has it all.
type Port interface {
	Read(p []byte) (int, error)
	Write(p []byte) (int, error)
	Break(time.Duration) error
	Close() error
}

// Options let tests stand in for the system's ports; zero fields take the system and defaults.
type Options struct {
	Open  func(name string, mode *serial.Mode) (Port, error)
	List  func() ([]*enumerator.PortDetails, error)
	Poll  time.Duration // how often a waiting tab looks for its adapter (1 s)
	Break time.Duration // break length (400 ms, as PuTTY)
}

func (o Options) withDefaults() Options {
	if o.Open == nil {
		o.Open = func(name string, mode *serial.Mode) (Port, error) {
			port, err := serial.Open(name, mode)
			if err != nil {
				return nil, err
			}
			return port, nil
		}
	}
	if o.List == nil {
		o.List = enumerator.GetDetailedPortsList
	}
	if o.Poll <= 0 {
		o.Poll = time.Second
	}
	if o.Break <= 0 {
		o.Break = 400 * time.Millisecond
	}
	return o
}

var parities = map[string]serial.Parity{"none": serial.NoParity, "odd": serial.OddParity, "even": serial.EvenParity,
	"mark": serial.MarkParity, "space": serial.SpaceParity}
var stopBits = map[string]serial.StopBits{"1": serial.OneStopBit, "1.5": serial.OnePointFiveStopBits, "2": serial.TwoStopBits}

// modeOf is the checked line as the library's mode; DTR and RTS are set as the port opens, so
// a device that resets on DTR sees one level only.
func modeOf(l saved.SerialLine) *serial.Mode {
	return &serial.Mode{BaudRate: l.Baud, DataBits: l.DataBits, Parity: parities[l.Parity], StopBits: stopBits[l.StopBits],
		InitialStatusBits: &serial.ModemOutputBits{DTR: l.DTR == "on", RTS: l.RTS == "on"}}
}

// Dialer opens the session's port. Nothing is written on open (TERM-25).
func Dialer(s saved.Session, o Options) session.DialFunc {
	o = o.withDefaults()
	return func(ctx context.Context, _ session.Size, _ session.Asker) (session.Transport, error) {
		name, product, err := o.find(s.SerialLine)
		if err != nil {
			return nil, err
		}
		port, err := o.Open(name, modeOf(s.SerialLine))
		if err != nil {
			return nil, openError(name, err)
		}
		if ctx.Err() != nil {
			_ = port.Close()
			return nil, ctx.Err()
		}
		return newConn(port, s.SerialLine, product, o.Break), nil
	}
}

// find is the port to open: the adapter with the session's USB serial number wherever it is
// now, else the saved name; product is the adapter's name when the list has it.
func (o Options) find(l saved.SerialLine) (name, product string, err error) {
	ports, listErr := o.List()
	if listErr != nil {
		return l.SerialPort, "", nil // open by name; the open names any problem
	}
	for _, port := range ports {
		if l.USBSerial != "" && port.IsUSB && port.SerialNumber == l.USBSerial {
			return port.Name, port.Product, nil
		}
	}
	if l.USBSerial != "" {
		return "", "", &session.EndError{Reason: session.PortGone, Detail: "adapter not plugged in"}
	}
	for _, port := range ports {
		if strings.EqualFold(port.Name, l.SerialPort) {
			return port.Name, port.Product, nil
		}
	}
	return l.SerialPort, "", nil
}

// openError words a failed open (TERM-44: a busy port is named plainly).
func openError(name string, err error) error {
	var portErr *serial.PortError
	if errors.As(err, &portErr) {
		switch portErr.Code() {
		case serial.PortBusy:
			return &session.EndError{Reason: session.ConnectFailed, Detail: name + " is in use by another program"}
		case serial.PortNotFound:
			return &session.EndError{Reason: session.PortGone, Detail: "not on this PC"}
		case serial.PermissionDenied:
			return &session.EndError{Reason: session.ConnectFailed, Detail: "access to " + name + " was refused"}
		case serial.InvalidSpeed, serial.InvalidDataBits, serial.InvalidParity, serial.InvalidStopBits:
			return &session.EndError{Reason: session.ConnectFailed, Detail: name + " does not take these line settings: " +
				strings.ToLower(portErr.EncodedErrorString())}
		case serial.InvalidSerialPort:
			return &session.EndError{Reason: session.ConnectFailed, Detail: name + " is not a serial port or refused the settings"}
		}
	}
	if errors.Is(err, fs.ErrNotExist) {
		return &session.EndError{Reason: session.PortGone, Detail: "not on this PC"}
	}
	return err
}
