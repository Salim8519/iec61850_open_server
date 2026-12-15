package saved

import (
	"fmt"
	"strings"
)

// SerialLine is a serial session's port and line settings (TERM-44). The JSON keys sit beside
// the other session keys. A COM name is its own key: "port" is a network port number.
type SerialLine struct {
	SerialPort string `json:"serial_port,omitempty"` // COM3 (Windows) or /dev/ttyUSB0
	USBSerial  string `json:"usb_serial,omitempty"`  // the adapter's USB serial number, to find it again (TERM-25)
	Baud       int    `json:"baud,omitempty"`
	DataBits   int    `json:"data_bits,omitempty"`
	Parity     string `json:"parity,omitempty"`    // none, odd, even, mark, space
	StopBits   string `json:"stop_bits,omitempty"` // 1, 1.5, 2
	Flow       string `json:"flow,omitempty"`      // none, xonxoff
	DTR        string `json:"dtr,omitempty"`       // on, off: the line's level while open
	RTS        string `json:"rts,omitempty"`
}

// Serial choices, the default first.
var (
	Parities  = []string{"none", "odd", "even", "mark", "space"}
	StopBits  = []string{"1", "1.5", "2"}
	Flows     = []string{"none", "xonxoff"}
	LineLevel = []string{"on", "off"}
)

// Baud limits; 9600 is the default.
const (
	MinBaud     = 50
	MaxBaud     = 4000000
	DefaultBaud = 9600
)

// checkSerial fills the line's defaults and checks it.
func checkSerial(l *SerialLine) error {
	l.SerialPort = strings.TrimSpace(l.SerialPort)
	if l.SerialPort == "" {
		return fmt.Errorf("Choose the serial port, such as COM3")
	}
	if len(l.SerialPort) > 64 || strings.IndexFunc(l.SerialPort, notPortRune) >= 0 {
		return fmt.Errorf("%q is not a serial port name, such as COM3", l.SerialPort)
	}
	if err := checkText("USB serial number", l.USBSerial, 128); err != nil {
		return err
	}
	if l.Baud == 0 {
		l.Baud = DefaultBaud
	}
	if l.Baud < MinBaud || l.Baud > MaxBaud {
		return fmt.Errorf("Speed must be from %d to %d baud", MinBaud, MaxBaud)
	}
	if l.DataBits == 0 {
		l.DataBits = 8
	}
	if l.DataBits < 5 || l.DataBits > 8 {
		return fmt.Errorf("Data bits must be 5, 6, 7 or 8")
	}
	for _, field := range []struct {
		value   *string
		choices []string
		words   string
	}{
		{&l.Parity, Parities, "Parity must be none, odd, even, mark or space"},
		{&l.StopBits, StopBits, "Stop bits must be 1, 1.5 or 2"},
		{&l.Flow, Flows, "Flow control must be none or XON/XOFF"},
		{&l.DTR, LineLevel, "DTR must be on or off"},
		{&l.RTS, LineLevel, "RTS must be on or off"},
	} {
		if *field.value == "" {
			*field.value = field.choices[0]
		}
		if !oneOf(*field.value, field.choices) {
			return fmt.Errorf("%s", field.words)
		}
	}
	return nil
}

// notPortRune refuses anything a port name never has (spaces, quotes, control characters).
func notPortRune(r rune) bool {
	return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune(`._-/\:`, r))
}

// Label is the line as shown: "COM3 · 9600 8N1".
func (l SerialLine) Label() string {
	parity := "N"
	if l.Parity != "" {
		parity = strings.ToUpper(l.Parity[:1])
	}
	stop := l.StopBits
	if stop == "" {
		stop = "1"
	}
	return fmt.Sprintf("%s · %d %d%s%s", l.SerialPort, l.Baud, l.DataBits, parity, stop)
}
