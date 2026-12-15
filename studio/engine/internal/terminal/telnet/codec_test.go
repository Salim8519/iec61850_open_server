package telnet

import (
	"bytes"
	"testing"
)

const (
	iac = cmdIAC
	se  = cmdSE
)

func cmd(command, option byte) []byte { return []byte{iac, command, option} }

func join(parts ...[]byte) []byte { return bytes.Join(parts, nil) }

// opening is Active mode's first write: WILL NAWS, WILL TTYPE, DO ECHO, WILL SGA, DO SGA.
var opening = join(cmd(cmdWILL, optNAWS), cmd(cmdWILL, optTType), cmd(cmdDO, optEcho),
	cmd(cmdWILL, optSGA), cmd(cmdDO, optSGA))

// feed decodes device bytes and returns the data and the replies.
func feed(c *Codec, device []byte) (string, []byte) {
	out := make([]byte, len(device))
	n := c.Decode(device, out)
	return string(out[:n]), c.Pending()
}

func expect(t *testing.T, what string, got, want []byte) {
	t.Helper()
	if !bytes.Equal(got, want) {
		t.Fatalf("%s:\n got % x\nwant % x", what, got, want)
	}
}

// TERM-43: ECHO, SGA, TTYPE, NAWS and BINARY are negotiated, byte 255 is doubled both ways and
// the Enter setting is followed (CR NUL, CR LF).
func TestByte255AndNegotiation(t *testing.T) {
	c := NewCodec("xterm-256color", 255, 40, false)
	expect(t, "opening requests", c.Pending(), opening)

	data, reply := feed(c, join(cmd(cmdDO, optNAWS), cmd(cmdDO, optTType), cmd(cmdWILL, optEcho),
		cmd(cmdDO, optSGA), cmd(cmdWILL, optSGA), []byte("ok")))
	if data != "ok" {
		t.Fatalf("data %q", data)
	}
	// Our own requests answered: nothing is repeated; NAWS sends the size, 255 doubled.
	expect(t, "size after DO NAWS", reply, []byte{iac, cmdSB, optNAWS, 0, 255, 255, 0, 40, iac, se})
	if !c.DeviceEchoes() {
		t.Fatal("WILL ECHO was not taken")
	}

	_, reply = feed(c, []byte{iac, cmdSB, optTType, ttypeSend, iac, se})
	expect(t, "TTYPE IS", reply, join([]byte{iac, cmdSB, optTType, ttypeIs}, []byte("xterm-256color"), []byte{iac, se}))

	data, _ = feed(c, []byte{'a', iac, iac, 'b'})
	if data != "a\xffb" {
		t.Fatalf("IAC IAC read as % x", data)
	}
	expect(t, "255 sent", c.Encode([]byte{'x', 0xff, 'y'}), []byte{'x', iac, iac, 'y'})

	// Enter: CR alone is CR NUL, CR LF stays, LF stays.
	expect(t, "enter cr", c.Encode([]byte("ls\r")), []byte("ls\r\x00"))
	expect(t, "enter crlf", c.Encode([]byte("ls\r\n")), []byte("ls\r\n"))
	expect(t, "enter lf", c.Encode([]byte("ls\n")), []byte("ls\n"))
	expect(t, "cr inside", c.Encode([]byte("a\rb")), []byte("a\r\x00b"))
	data, _ = feed(c, []byte("one\r\x00two\r\nthree"))
	if data != "one\rtwo\r\nthree" {
		t.Fatalf("CR NUL read as %q", data)
	}

	// BINARY both ways: CR goes alone and a NUL after CR is data.
	_, reply = feed(c, join(cmd(cmdDO, optBinary), cmd(cmdWILL, optBinary)))
	expect(t, "binary agreed", reply, join(cmd(cmdWILL, optBinary), cmd(cmdDO, optBinary)))
	expect(t, "binary enter", c.Encode([]byte("ls\r")), []byte("ls\r"))
	data, _ = feed(c, []byte("a\r\x00b"))
	if data != "a\r\x00b" {
		t.Fatalf("binary data %q", data)
	}

	c.Resize(80, 24)
	expect(t, "resize", c.Pending(), []byte{iac, cmdSB, optNAWS, 0, 80, 0, 24, iac, se})
}

// Every request the device can make gets the answer RFC 855 and RFC 1143 ask for, and an
// option already in a state is never answered again (no loops).
func TestEveryRequestAndRefusal(t *testing.T) {
	cases := []struct {
		name   string
		device []byte
		want   []byte
	}{
		{"device offers echo", cmd(cmdWILL, optEcho), cmd(cmdDO, optEcho)},
		{"device offers sga", cmd(cmdWILL, optSGA), cmd(cmdDO, optSGA)},
		{"device offers binary", cmd(cmdWILL, optBinary), cmd(cmdDO, optBinary)},
		{"device offers ttype", cmd(cmdWILL, optTType), cmd(cmdDONT, optTType)},
		{"device offers linemode", cmd(cmdWILL, 34), cmd(cmdDONT, 34)},
		{"device asks us to echo", cmd(cmdDO, optEcho), cmd(cmdWONT, optEcho)},
		{"device asks naws", cmd(cmdDO, optNAWS), join(cmd(cmdWILL, optNAWS), []byte{iac, cmdSB, optNAWS, 0, 80, 0, 24, iac, se})},
		{"device asks ttype", cmd(cmdDO, optTType), cmd(cmdWILL, optTType)},
		{"device asks new-environ", cmd(cmdDO, 39), cmd(cmdWONT, 39)},
		{"device asks tspeed", cmd(cmdDO, 32), cmd(cmdWONT, 32)},
		{"repeated offer", join(cmd(cmdWILL, optEcho), cmd(cmdWILL, optEcho)), cmd(cmdDO, optEcho)},
		{"refusal of nothing", join(cmd(cmdWONT, optEcho), cmd(cmdDONT, optNAWS)), nil},
		{"offer then withdrawal", join(cmd(cmdWILL, optEcho), cmd(cmdWONT, optEcho)), join(cmd(cmdDO, optEcho), cmd(cmdDONT, optEcho))},
		{"ask then stop", join(cmd(cmdDO, optSGA), cmd(cmdDONT, optSGA)), join(cmd(cmdWILL, optSGA), cmd(cmdWONT, optSGA))},
		{"commands without options", []byte{iac, cmdNOP, iac, 242, iac, 249, iac, 246}, nil},
		{"ttype send before agreement", []byte{iac, cmdSB, optTType, ttypeSend, iac, se}, nil},
	}
	for _, tc := range cases {
		c := NewCodec("vt100", 80, 24, true) // passive: only answers before our own requests
		c.started = true
		data, reply := feed(c, tc.device)
		if data != "" {
			t.Errorf("%s: data %q", tc.name, data)
		}
		if !bytes.Equal(reply, tc.want) {
			t.Errorf("%s:\n got % x\nwant % x", tc.name, reply, tc.want)
		}
	}
}

// Our requests answered by the device: agreement sends nothing more, refusal ends the request.
func TestAnswersToOurRequests(t *testing.T) {
	c := NewCodec("vt100", 80, 24, false)
	c.Pending()
	_, reply := feed(c, join(cmd(cmdWONT, optEcho), cmd(cmdDONT, optNAWS), cmd(cmdDONT, optTType)))
	expect(t, "refusals", reply, nil)
	if c.DeviceEchoes() {
		t.Fatal("refused echo counted as on")
	}
	c.Resize(100, 30)
	expect(t, "no NAWS after refusal", c.Pending(), nil)
	_, reply = feed(c, cmd(cmdWILL, optEcho)) // a later offer is still welcome
	expect(t, "later offer", reply, cmd(cmdDO, optEcho))
}

// Passive mode sends nothing until the device negotiates, then its own requests.
func TestPassiveWaitsForTheDevice(t *testing.T) {
	c := NewCodec("vt100", 80, 24, true)
	expect(t, "passive start", c.Pending(), nil)
	_, reply := feed(c, []byte("login: "))
	expect(t, "after data", reply, nil)
	_, reply = feed(c, cmd(cmdDO, optTType))
	want := join(cmd(cmdWILL, optTType), cmd(cmdWILL, optNAWS), cmd(cmdDO, optEcho), cmd(cmdWILL, optSGA), cmd(cmdDO, optSGA))
	expect(t, "after first negotiation", reply, want)
}

// A subnegotiation split across reads, at every point, gives the same answer and data.
func TestSplitAcrossReads(t *testing.T) {
	device := join([]byte("a"), []byte{iac, cmdSB, optTType, ttypeSend, iac, se}, []byte("b"), cmd(cmdDO, optNAWS), []byte{iac, iac})
	whole := NewCodec("vt100", 80, 24, false)
	whole.Do(cmd(cmdDO, optTType))
	wantData, wantReply := feed(whole, device)
	for cut := 0; cut <= len(device); cut++ {
		c := NewCodec("vt100", 80, 24, false)
		c.Do(cmd(cmdDO, optTType))
		first, r1 := feed(c, device[:cut])
		second, r2 := feed(c, device[cut:])
		if first+second != wantData || !bytes.Equal(append(r1, r2...), wantReply) {
			t.Fatalf("cut at %d: %q % x", cut, first+second, append(r1, r2...))
		}
	}
}

// A subnegotiation longer than kept is read to its end and ignored; IAC with a command
// inside one ends it.
func TestLongAndBrokenSubnegotiation(t *testing.T) {
	c := NewCodec("vt100", 80, 24, false)
	c.Do(cmd(cmdDO, optTType))
	long := join([]byte{iac, cmdSB, optTType, ttypeSend}, bytes.Repeat([]byte{'x'}, 5000), []byte{iac, se, 'z'})
	data, reply := feed(c, long)
	if data != "z" || len(reply) != 0 || len(c.sub) > maxSub {
		t.Fatalf("long SB: %q % x kept %d", data, reply, len(c.sub))
	}
	data, reply = feed(c, join([]byte{iac, cmdSB, optTType, 'q'}, cmd(cmdWILL, optEcho), []byte("ok")))
	if data != "ok" || !bytes.Equal(reply, nil) || !c.DeviceEchoes() {
		t.Fatalf("broken SB: %q % x echo %v", data, reply, c.DeviceEchoes())
	}
}

// Do feeds negotiation and drops the replies (test setup).
func (c *Codec) Do(device []byte) {
	feed(c, device)
}
