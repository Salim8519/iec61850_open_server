// Package keys turns what the page typed into the exact bytes a session's settings ask for,
// and device bytes into UTF-8 for the page (TERM-35). It knows no protocol: Telnet's own
// CR NUL rule belongs to the Telnet codec.
package keys

import (
	"fmt"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

// Settings of one session. The zero value is not valid; use Parse.
type Settings struct {
	enter     []byte
	backspace byte
	charset   *charmap.Charmap // nil: UTF-8
	// Echo shows typed input locally (the device does not echo it).
	Echo bool
}

// Choices are the accepted values, first one the default.
var Choices = map[string][]string{
	"enter":     {"cr", "lf", "crlf"},
	"backspace": {"del", "bs"},
	"encoding":  {"utf-8", "latin-1", "cp437"},
}

var enters = map[string][]byte{"cr": {'\r'}, "lf": {'\n'}, "crlf": {'\r', '\n'}}
var backspaces = map[string]byte{"del": 0x7f, "bs": 0x08}
var charsets = map[string]*charmap.Charmap{"utf-8": nil, "latin-1": charmap.ISO8859_1, "cp437": charmap.CodePage437}

// Parse checks the three names ("" takes the default) and returns the settings.
func Parse(enter, backspace, encoding string, echo bool) (Settings, error) {
	pick := func(kind, value string) (string, error) {
		if value == "" {
			return Choices[kind][0], nil
		}
		for _, choice := range Choices[kind] {
			if choice == value {
				return value, nil
			}
		}
		return "", fmt.Errorf("%s must be one of %v, not %q", kind, Choices[kind], value)
	}
	var err error
	if enter, err = pick("enter", enter); err != nil {
		return Settings{}, err
	}
	if backspace, err = pick("backspace", backspace); err != nil {
		return Settings{}, err
	}
	if encoding, err = pick("encoding", encoding); err != nil {
		return Settings{}, err
	}
	return Settings{enter: enters[enter], backspace: backspaces[backspace], charset: charsets[encoding], Echo: echo}, nil
}

// Input is what goes to the device for text the page sent (UTF-8 from xterm.js, where Enter
// is CR and Backspace is DEL). Characters the encoding cannot carry become '?'.
func (s Settings) Input(typed []byte) []byte {
	out := make([]byte, 0, len(typed)+8)
	for len(typed) > 0 {
		r, size := utf8.DecodeRune(typed)
		raw := typed[:size]
		typed = typed[size:]
		switch {
		case r == '\r':
			out = append(out, s.enter...)
		case r == 0x7f:
			out = append(out, s.backspace)
		case s.charset == nil:
			out = append(out, raw...)
		case r == utf8.RuneError && size == 1:
			out = append(out, '?')
		default:
			encoded, ok := s.charset.EncodeRune(r)
			if !ok {
				encoded = '?'
			}
			out = append(out, encoded)
		}
	}
	return out
}

// Output is device bytes as UTF-8 for the page. UTF-8 passes unchanged, even when a
// character is split across reads: xterm.js joins it.
func (s Settings) Output(device []byte) []byte {
	if s.charset == nil {
		return device
	}
	out := make([]byte, 0, len(device)+len(device)/2)
	for _, b := range device {
		out = utf8.AppendRune(out, s.charset.DecodeByte(b))
	}
	return out
}

// EchoOf is how typed text is shown locally: Enter as a new line, Backspace erases one
// cell, other control characters as ^X.
func EchoOf(typed []byte) []byte {
	out := make([]byte, 0, len(typed)+4)
	for _, b := range typed {
		switch {
		case b == '\r':
			out = append(out, '\r', '\n')
		case b == 0x7f || b == 0x08:
			out = append(out, '\b', ' ', '\b')
		case b == '\t' || b == '\n' || b == 0x1b:
			out = append(out, b)
		case b < 0x20:
			out = append(out, '^', b+0x40)
		default:
			out = append(out, b)
		}
	}
	return out
}
