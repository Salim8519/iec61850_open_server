package saved

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDefaultsAndAddress(t *testing.T) {
	s, err := Check(Session{Protocol: "SSH", Host: " 10.10.1.22 ", User: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	if s.Port != 22 || s.Term != "xterm-256color" || s.Echo != "auto" || s.Name != "admin@10.10.1.22:22" {
		t.Fatalf("%+v", s)
	}
	telnet, _ := Check(Session{Protocol: "telnet", Host: "relay-7"})
	if telnet.Port != 23 || telnet.Address() != "relay-7:23" {
		t.Fatalf("%+v", telnet)
	}
	v6, _ := Check(Session{Protocol: "tcp", Host: "[fe80::1]", Port: 2404})
	if v6.Target() != "[fe80::1]:2404" {
		t.Fatal(v6.Target())
	}
}

func TestRawTCPEchoesLocallyOnAuto(t *testing.T) {
	raw, _ := Check(Session{Protocol: "tcp", Host: "10.0.0.1", Port: 4001})
	ssh, _ := Check(Session{Protocol: "ssh", Host: "10.0.0.1"})
	off, _ := Check(Session{Protocol: "tcp", Host: "10.0.0.1", Port: 4001, Echo: "off"})
	if !raw.Keys().Echo || ssh.Keys().Echo || off.Keys().Echo {
		t.Fatal("echo auto must be on for raw TCP only")
	}
}

func TestBadSessionsAreRefusedInWords(t *testing.T) {
	cases := map[string]Session{
		"Choose a protocol":       {Protocol: "rlogin", Host: "a"},
		"Type the device":         {Protocol: "ssh"},
		"not an address":          {Protocol: "ssh", Host: "10.0.0.1; rm"},
		"Port must be":            {Protocol: "tcp", Host: "a"},
		"Connect from":            {Protocol: "ssh", Host: "a", Card: "eth0"},
		"Terminal type":           {Protocol: "ssh", Host: "a", Term: "xterm 256"},
		"Local echo":              {Protocol: "tcp", Host: "a", Port: 1, Echo: "yes"},
		"enter must be":           {Protocol: "tcp", Host: "a", Port: 1, Enter: "\\n"},
		"control character":       {Protocol: "ssh", Host: "a", User: "ad\x1bmin"},
		"Choose the serial port":  {Protocol: "serial"},
		"longer than 100":         {Protocol: "ssh", Host: "a", Name: strings.Repeat("n", 101)},
		"device name is too long": {Protocol: "ssh", Host: strings.Repeat("a", 254)},
	}
	for want, s := range cases {
		if _, err := Check(s); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%+v: %v", s, err)
		}
	}
}

// TERM-13 (schema part): a session has no field that could hold a password or key.
func TestTheSchemaHasNoSecretField(t *testing.T) {
	document, _ := json.Marshal(Session{Name: "n", Protocol: "ssh", Host: "h", Port: 22, User: "u"})
	for _, word := range []string{"pass", "secret", "key", "token", "credential"} {
		if strings.Contains(strings.ToLower(string(document)), word) {
			t.Fatalf("schema mentions %q: %s", word, document)
		}
	}
}

// Telnet starts Active unless the session asks for Passive; the NOP keep-alive is off unless
// set, up to an hour; local echo "auto" follows the device.
func TestTelnetStartAndKeepAlive(t *testing.T) {
	telnet, err := Check(Session{Protocol: "telnet", Host: "relay-7"})
	if err != nil || telnet.TelnetMode != "active" || telnet.KeepAlive != 0 || !telnet.EchoFollowsDevice() || telnet.Keys().Echo {
		t.Fatalf("%+v %v", telnet, err)
	}
	passive, err := Check(Session{Protocol: "telnet", Host: "relay-7", TelnetMode: "passive", KeepAlive: 60, Echo: "on"})
	if err != nil || passive.TelnetMode != "passive" || passive.EchoFollowsDevice() || !passive.Keys().Echo {
		t.Fatalf("%+v %v", passive, err)
	}
	ssh, _ := Check(Session{Protocol: "ssh", Host: "a"})
	if ssh.TelnetMode != "" || ssh.EchoFollowsDevice() {
		t.Fatalf("telnet fields on ssh: %+v", ssh)
	}
	for want, s := range map[string]Session{
		"Telnet start must": {Protocol: "telnet", Host: "a", TelnetMode: "lazy"},
		"Keep-alive must":   {Protocol: "telnet", Host: "a", KeepAlive: 3601},
		"from 0 (off)":      {Protocol: "telnet", Host: "a", KeepAlive: -1},
	} {
		if _, err := Check(s); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%+v: %v", s, err)
		}
	}
}

// TERM-44 (schema part): a serial session needs only its port; the line defaults to 9600 8N1,
// no flow control, DTR and RTS on, and shows as "COM3 · 9600 8N1".
func TestSerialLineDefaultsAndLabel(t *testing.T) {
	s, err := Check(Session{Protocol: "serial", SerialLine: SerialLine{SerialPort: " COM3 "}})
	if err != nil {
		t.Fatal(err)
	}
	want := SerialLine{SerialPort: "COM3", Baud: 9600, DataBits: 8, Parity: "none", StopBits: "1", Flow: "none", DTR: "on", RTS: "on"}
	if s.SerialLine != want || s.Address() != "COM3 · 9600 8N1" || s.Name != s.Address() || s.Target() != "COM3" || s.Keys().Echo {
		t.Fatalf("%+v %q", s.SerialLine, s.Address())
	}
	odd, _ := Check(Session{Protocol: "serial", SerialLine: SerialLine{SerialPort: "/dev/ttyUSB0", Baud: 115200, DataBits: 7,
		Parity: "even", StopBits: "2"}})
	if odd.Address() != "/dev/ttyUSB0 · 115200 7E2" {
		t.Fatal(odd.Address())
	}
	document, _ := json.Marshal(s)
	if !strings.Contains(string(document), `"serial_port":"COM3","baud":9600`) || strings.Contains(string(document), `"host"`) {
		t.Fatalf("stored as %s", document)
	}
	for want, line := range map[string]SerialLine{
		"not a serial port name": {SerialPort: "COM3; del"},
		"Speed must be":          {SerialPort: "COM3", Baud: 10},
		"Data bits must be":      {SerialPort: "COM3", DataBits: 9},
		"Parity must be":         {SerialPort: "COM3", Parity: "high"},
		"Stop bits must be":      {SerialPort: "COM3", StopBits: "3"},
		"Flow control must be":   {SerialPort: "COM3", Flow: "rtscts"},
		"DTR must be":            {SerialPort: "COM3", DTR: "toggle"},
	} {
		if _, err := Check(Session{Protocol: "serial", SerialLine: line}); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%+v: %v", line, err)
		}
	}
}
