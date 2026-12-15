package terminalapi

import (
	"net/http"
	"testing"

	"go.bug.st/serial/enumerator"

	"studio-engine/internal/terminal/serial"
)

// testPorts is this PC's ports for the test studio.
func testPorts() ([]serial.PortInfo, error) {
	return serial.Ports(serial.Options{List: func() ([]*enumerator.PortDetails, error) {
		return []*enumerator.PortDetails{{Name: "COM10"}, {Name: "COM3", IsUSB: true, VID: "0403", PID: "6001",
			SerialNumber: "FT1234", Product: "FT232R USB UART"}}, nil
	}})
}

// TERM-44 (route part): the port list names USB adapters, in number order, and leaves out
// what the system did not say.
func TestPortsAreListedWithTheirUSBNames(t *testing.T) {
	s := newStudio(t)
	var answer struct {
		Ports   []map[string]any
		Problem string
	}
	if response := s.call(http.MethodGet, Prefix+"/ports", "", &answer); response.StatusCode != http.StatusOK {
		t.Fatalf("answered %d", response.StatusCode)
	}
	if len(answer.Ports) != 2 || answer.Problem != "" {
		t.Fatalf("%+v", answer)
	}
	usb, plain := answer.Ports[0], answer.Ports[1]
	if usb["name"] != "COM3" || usb["usb"] != true || usb["product"] != "FT232R USB UART" || usb["serial_number"] != "FT1234" ||
		usb["vid"] != "0403" || plain["name"] != "COM10" || plain["usb"] != false || len(plain) != 2 {
		t.Fatalf("%+v", answer.Ports)
	}
}
