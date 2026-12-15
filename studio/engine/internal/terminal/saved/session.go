// Package saved is the terminal's session schema (ADR-0154): what a saved or unsaved session
// holds and the checks it must pass, with words the page shows. It holds no secret field and
// knows nothing about storage.
package saved

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"unicode"

	"studio-engine/internal/terminal/keys"
)

// Protocols a session can name.
var Protocols = []string{"ssh", "telnet", "serial", "tcp"}

// defaultPorts are used when a network session gives none (raw TCP has no usual port).
var defaultPorts = map[string]int{"ssh": 22, "telnet": 23}

// Session is one terminal session. Field names are the project's JSON keys.
type Session struct {
	ID            string `json:"id,omitempty"`
	Folder        string `json:"folder,omitempty"`
	Name          string `json:"name"`
	Protocol      string `json:"protocol"`
	Host          string `json:"host,omitempty"`
	Port          int    `json:"port,omitempty"`
	User          string `json:"user,omitempty"`
	IED           string `json:"ied,omitempty"`
	Card          string `json:"card,omitempty"` // this PC's address to leave from; "" lets Windows choose
	Term          string `json:"term,omitempty"`
	Enter         string `json:"enter,omitempty"`
	Backspace     string `json:"backspace,omitempty"`
	Echo          string `json:"echo,omitempty"` // auto, on, off
	Encoding      string `json:"encoding,omitempty"`
	AutoReconnect bool   `json:"auto_reconnect,omitempty"`
	Auth          string `json:"auth,omitempty"`              // SSH: password (also keyboard-interactive) or key
	KeyFile       string `json:"key_file,omitempty"`          // SSH: private key file on this PC (the file, never its text)
	Legacy        bool   `json:"legacy_algorithms,omitempty"` // SSH: allow old algorithms (TERM-42)
	TelnetMode    string `json:"telnet_mode,omitempty"`       // Telnet: active (default) or passive
	KeepAlive     int    `json:"keepalive_s,omitempty"`       // Telnet: seconds between NOPs, 0 for none
	SerialLine           // Serial: port and line settings (serial.go)

	// SecretName is the Credential Manager entry for this session's remembered password or
	// passphrase; set by the engine for a session saved in the open project, never stored.
	SecretName string `json:"-"`
}

// AuthChoices are the SSH sign-in choices, the default first.
var AuthChoices = []string{"password", "key"}

// TelnetModes are the Telnet start choices, the default first.
var TelnetModes = []string{"active", "passive"}

// MaxKeepAlive is the longest keep-alive interval, in seconds.
const MaxKeepAlive = 3600

// Check fills defaults and returns the session ready to use, or an error in words.
func Check(s Session) (Session, error) {
	s.Protocol = strings.ToLower(strings.TrimSpace(s.Protocol))
	if !oneOf(s.Protocol, Protocols) {
		return s, fmt.Errorf("Choose a protocol: SSH, Telnet, serial or raw TCP")
	}
	if s.Protocol == "serial" {
		if err := checkSerial(&s.SerialLine); err != nil {
			return s, err
		}
	} else if err := checkNetwork(&s); err != nil {
		return s, err
	}
	if err := checkText("User name", s.User, 100); err != nil {
		return s, err
	}
	if err := checkAuth(&s); err != nil {
		return s, err
	}
	if err := checkTelnet(&s); err != nil {
		return s, err
	}
	if s.Term == "" {
		s.Term = "xterm-256color"
	}
	if err := checkText("Terminal type", s.Term, 40); err != nil || strings.ContainsAny(s.Term, " \t") {
		return s, fmt.Errorf("Terminal type must be one word, like xterm-256color or vt100")
	}
	if s.Echo == "" {
		s.Echo = "auto"
	}
	if !oneOf(s.Echo, []string{"auto", "on", "off"}) {
		return s, fmt.Errorf("Local echo must be auto, on or off")
	}
	if _, err := keys.Parse(s.Enter, s.Backspace, s.Encoding, false); err != nil {
		return s, err
	}
	s.Name = strings.TrimSpace(s.Name)
	if s.Name == "" {
		s.Name = s.Address()
	}
	return s, checkText("Name", s.Name, 100)
}

// checkNetwork fills and checks the address of a network session.
func checkNetwork(s *Session) error {
	s.Host = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(s.Host), "["), "]") // IPv6 kept bare
	if err := checkHost(s.Host); err != nil {
		return err
	}
	if s.Port == 0 {
		s.Port = defaultPorts[s.Protocol]
	}
	if s.Port < 1 || s.Port > 65535 {
		return fmt.Errorf("Port must be a number from 1 to 65535")
	}
	if s.Card = strings.TrimSpace(s.Card); s.Card != "" && net.ParseIP(s.Card) == nil {
		return fmt.Errorf("Connect from must be an address of this PC, not %q", s.Card)
	}
	return nil
}

// Address is the session as shown: "admin@10.0.0.2:22", "10.0.0.1:23", "[fe80::1]:22",
// "COM3 · 9600 8N1".
func (s Session) Address() string {
	if s.Protocol == "serial" {
		return s.SerialLine.Label()
	}
	address := net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
	if s.User != "" && s.Protocol == "ssh" {
		return s.User + "@" + address
	}
	return address
}

// Target is the host and port to connect to, or the serial port.
func (s Session) Target() string {
	if s.Protocol == "serial" {
		return s.SerialPort
	}
	return net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
}

// Keys are the session's key settings; local echo "auto" is on for raw TCP (as PuTTY's raw
// mode) and off for SSH, where the device echoes. Telnet's "auto" follows the device's ECHO
// option instead (EchoFollowsDevice).
func (s Session) Keys() keys.Settings {
	echo := s.Echo == "on" || (s.Echo == "auto" && s.Protocol == "tcp")
	settings, _ := keys.Parse(s.Enter, s.Backspace, s.Encoding, echo)
	return settings
}

// EchoFollowsDevice says whether local echo is on exactly while the device does not echo.
func (s Session) EchoFollowsDevice() bool { return s.Echo == "auto" && s.Protocol == "telnet" }

// checkTelnet fills and checks the Telnet fields; other protocols keep them as written.
func checkTelnet(s *Session) error {
	if s.Protocol != "telnet" {
		return nil
	}
	if s.TelnetMode == "" {
		s.TelnetMode = TelnetModes[0]
	}
	if !oneOf(s.TelnetMode, TelnetModes) {
		return fmt.Errorf("Telnet start must be active or passive")
	}
	if s.KeepAlive < 0 || s.KeepAlive > MaxKeepAlive {
		return fmt.Errorf("Keep-alive must be from 0 (off) to %d seconds", MaxKeepAlive)
	}
	return nil
}

// checkAuth fills and checks the SSH sign-in fields; other protocols keep them as written.
func checkAuth(s *Session) error {
	s.KeyFile = strings.TrimSpace(s.KeyFile)
	if s.Protocol != "ssh" {
		return nil
	}
	if s.Auth == "" {
		s.Auth = AuthChoices[0]
	}
	if !oneOf(s.Auth, AuthChoices) {
		return fmt.Errorf("Sign in with must be a password or a key file")
	}
	if s.Auth == "key" && s.KeyFile == "" {
		return fmt.Errorf("Choose the private key file to sign in with")
	}
	return checkText("Key file", s.KeyFile, 1024)
}

func checkHost(host string) error {
	if host == "" {
		return fmt.Errorf("Type the device's address or name")
	}
	if net.ParseIP(host) != nil {
		return nil
	}
	if len(host) > 253 {
		return fmt.Errorf("The device name is too long")
	}
	for _, r := range host {
		if !(r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '.' || r == '_')) {
			return fmt.Errorf("%q is not an address or a device name", host)
		}
	}
	return nil
}

func checkText(field, value string, limit int) error {
	if len(value) > limit {
		return fmt.Errorf("%s is longer than %d characters", field, limit)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return fmt.Errorf("%s contains a control character", field)
		}
	}
	return nil
}

func oneOf(value string, choices []string) bool {
	for _, choice := range choices {
		if value == choice {
			return true
		}
	}
	return false
}
