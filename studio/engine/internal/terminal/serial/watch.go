package serial

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"studio-engine/internal/terminal/saved"
	"studio-engine/internal/terminal/session"
)

// Waiter waits for the session's adapter after it was unplugged (TERM-25): the same USB serial
// number, on whatever COM name it comes back as, or the same port name for an adapter
// without a serial number. It looks once a second and never opens or writes anything.
func Waiter(s saved.Session, o Options) session.Waiter {
	return watch{line: s.SerialLine, o: o.withDefaults()}
}

type watch struct {
	line saved.SerialLine
	o    Options
}

// Name is the port the page names: "Waiting for COM3".
func (w watch) Name() string { return w.line.SerialPort }

// Wait returns nil once the adapter is listed again, or ctx's error.
func (w watch) Wait(ctx context.Context) error {
	ticker := time.NewTicker(w.o.Poll)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
		if w.present() {
			return nil
		}
	}
}

func (w watch) present() bool {
	ports, err := w.o.List()
	if err != nil {
		return false
	}
	for _, port := range ports {
		if w.line.USBSerial != "" {
			if port.IsUSB && port.SerialNumber == w.line.USBSerial {
				return true
			}
		} else if strings.EqualFold(port.Name, w.line.SerialPort) {
			return true
		}
	}
	return false
}

// PortInfo is one port as the page lists it (TERM-44).
type PortInfo struct {
	Name         string `json:"name"`
	USB          bool   `json:"usb"`
	VID          string `json:"vid,omitempty"`
	PID          string `json:"pid,omitempty"`
	SerialNumber string `json:"serial_number,omitempty"`
	Product      string `json:"product,omitempty"`
}

// Ports lists this PC's serial ports in number order (COM2 before COM10).
func Ports(o Options) ([]PortInfo, error) {
	o = o.withDefaults()
	details, err := o.List()
	if err != nil {
		return nil, err
	}
	out := make([]PortInfo, 0, len(details))
	for _, port := range details {
		out = append(out, PortInfo{Name: port.Name, USB: port.IsUSB, VID: port.VID, PID: port.PID,
			SerialNumber: port.SerialNumber, Product: port.Product})
	}
	sort.SliceStable(out, func(i, j int) bool { return portLess(out[i].Name, out[j].Name) })
	return out, nil
}

// portLess orders names by their text, then by the number at their end.
func portLess(a, b string) bool {
	stemA, numberA := splitNumber(a)
	stemB, numberB := splitNumber(b)
	if !strings.EqualFold(stemA, stemB) {
		return strings.ToLower(stemA) < strings.ToLower(stemB)
	}
	return numberA < numberB
}

func splitNumber(name string) (string, int) {
	end := len(name)
	for end > 0 && name[end-1] >= '0' && name[end-1] <= '9' {
		end--
	}
	number, _ := strconv.Atoi(name[end:])
	return name[:end], number
}
