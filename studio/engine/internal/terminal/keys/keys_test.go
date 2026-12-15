package keys

import (
	"bytes"
	"testing"
)

func must(t *testing.T, enter, backspace, encoding string) Settings {
	t.Helper()
	settings, err := Parse(enter, backspace, encoding, false)
	if err != nil {
		t.Fatal(err)
	}
	return settings
}

// TERM-35: every Enter/Backspace/encoding choice produces exactly the configured bytes.
func TestConfiguredKeysProduceExactBytes(t *testing.T) {
	cases := []struct {
		enter, backspace, encoding string
		typed, want                string
	}{
		{"", "", "", "ls\r", "ls\r"},
		{"lf", "", "", "ls\r", "ls\n"},
		{"crlf", "", "", "a\rb\r", "a\r\nb\r\n"},
		{"cr", "del", "", "x\x7f", "x\x7f"},
		{"cr", "bs", "", "x\x7f", "x\x08"},
		{"cr", "bs", "", "x\x08", "x\x08"}, // Ctrl+H stays Ctrl+H
		{"", "", "utf-8", "é€", "é€"},
		{"", "", "latin-1", "é€", "\xe9?"},
		{"", "", "cp437", "é░", "\x82\xb0"},
		{"", "", "cp437", "\x03\x1b[A", "\x03\x1b[A"}, // Ctrl+C and arrows unchanged
		{"", "", "latin-1", "\xff", "?"},              // invalid UTF-8 from the page
	}
	for _, c := range cases {
		got := must(t, c.enter, c.backspace, c.encoding).Input([]byte(c.typed))
		if !bytes.Equal(got, []byte(c.want)) {
			t.Fatalf("%+v: got %q", c, got)
		}
	}
}

func TestDeviceBytesBecomeUTF8(t *testing.T) {
	if got := must(t, "", "", "cp437").Output([]byte{0xc9, 0xcd, 'A', '\r', '\n'}); string(got) != "╔═A\r\n" {
		t.Fatalf("cp437 %q", got)
	}
	if got := must(t, "", "", "latin-1").Output([]byte{0xe9}); string(got) != "é" {
		t.Fatalf("latin-1 %q", got)
	}
	split := []byte("é")[:1]
	if got := must(t, "", "", "").Output(split); !bytes.Equal(got, split) {
		t.Fatalf("utf-8 must pass split characters unchanged: %q", got)
	}
}

func TestUnknownChoicesAreRefusedByName(t *testing.T) {
	for _, args := range [][3]string{{"crcr", "", ""}, {"", "delete", ""}, {"", "", "ebcdic"}} {
		if _, err := Parse(args[0], args[1], args[2], false); err == nil {
			t.Fatalf("%v accepted", args)
		}
	}
}

func TestEchoShowsWhatWasTyped(t *testing.T) {
	if got := string(EchoOf([]byte("ab\x7f\r\x03"))); got != "ab\b \b\r\n^C" {
		t.Fatalf("echo %q", got)
	}
}
