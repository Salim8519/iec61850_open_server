package telnet

import (
	"bytes"
	"testing"
)

// FuzzDecode feeds any device bytes, whole and split at any point: no panic, no more data
// than input, the same result either way, the subnegotiation kept within its bound and the
// answers bounded by the input (phase-3 proof; corpus in testdata/fuzz/FuzzDecode).
func FuzzDecode(f *testing.F) {
	f.Add([]byte("login: \r\x00\r\n"), uint16(3), false)
	f.Add(join(cmd(cmdDO, optNAWS), cmd(cmdWILL, optEcho), []byte{iac, cmdSB, optTType, ttypeSend, iac, se}), uint16(5), true)
	f.Add([]byte{iac, cmdSB, optTType, iac, iac, iac, cmdWILL, optBinary, iac}, uint16(4), false)
	f.Add(bytes.Repeat([]byte{iac, cmdDO, 39, iac, cmdWILL, 1}, 20), uint16(17), true)
	f.Fuzz(func(t *testing.T, device []byte, cut uint16, passive bool) {
		whole := NewCodec("xterm-256color", 300, 255, passive)
		out := make([]byte, len(device))
		n := whole.Decode(device, out)
		reply := whole.Pending()
		if n > len(device) || len(whole.sub) > maxSub {
			t.Fatalf("data %d of %d, sub %d", n, len(device), len(whole.sub))
		}
		// Each 3-byte command answers with at most 3 bytes plus one NAWS (at most 13) or
		// TTYPE (6 plus the type); the opening requests are 15 bytes.
		if limit := 15 + 13*len(device) + len(device)/4*20; len(reply) > limit {
			t.Fatalf("%d bytes of answers for %d bytes in", len(reply), len(device))
		}
		at := int(cut) % (len(device) + 1)
		split := NewCodec("xterm-256color", 300, 255, passive)
		first := make([]byte, at)
		second := make([]byte, len(device)-at)
		a := split.Decode(device[:at], first)
		answers := split.Pending()
		b := split.Decode(device[at:], second)
		answers = append(answers, split.Pending()...)
		if !bytes.Equal(append(first[:a], second[:b]...), out[:n]) || !bytes.Equal(answers, reply) {
			t.Fatalf("split at %d differs", at)
		}
	})
}
