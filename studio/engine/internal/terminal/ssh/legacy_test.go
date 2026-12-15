package ssh

import (
	"math/rand/v2"
	"strings"
	"testing"

	xssh "golang.org/x/crypto/ssh"

	"studio-engine/internal/terminal/session"
	"studio-engine/internal/terminal/ssh/sshtest"
)

// TERM-42: a device that offers only old algorithms is refused with a reason that says what to
// do; allowing old algorithms in that session connects and marks the link weak. A modern link
// is never marked.
func TestOldAlgorithmsOnlyPerSession(t *testing.T) {
	d := newDevice(t, func(s *sshtest.Server) {
		s.Configure = func(config *xssh.ServerConfig) {
			config.Ciphers, config.MACs = []string{"aes128-cbc"}, []string{"hmac-sha1"}
		}
	})
	_, err := d.open(t, trustAndType("secret-pw"))
	if reasonOf(t, err) != session.ConnectFailed || !strings.Contains(err.Error(), "allow old algorithms") {
		t.Fatal(err)
	}
	if d.server.Saw("auth") {
		t.Fatal("signed in over an old cipher")
	}
	d.session.Legacy = true
	conn := d.mustOpen(t, trustAndType("secret-pw"))
	read(conn).until(t, "ready")
	if detail := conn.Describe(); !detail.Weak || !strings.Contains(detail.Text, "aes128-cbc") {
		t.Fatalf("%+v", detail)
	}

	modern := newDevice(t, nil)
	modern.session.Legacy = true // allowed but not needed
	conn = modern.mustOpen(t, trustAndType("secret-pw"))
	if detail := conn.Describe(); detail.Weak || !strings.HasPrefix(detail.Text, "Go · ") {
		t.Fatalf("%+v", detail)
	}
}

func TestOfferIsModernByDefault(t *testing.T) {
	plain := offerFor(false, nil)
	for _, old := range concat(oldKex, oldCiphers, oldMACs, oldHostKeys) {
		for _, list := range [][]string{plain.kex, plain.ciphers, plain.macs, plain.hostKeys} {
			for _, name := range list {
				if name == old {
					t.Fatalf("%s offered by default", old)
				}
			}
		}
	}
	if known := offerFor(false, []string{xssh.KeyAlgoRSA}); strings.Join(known.hostKeys, ",") != "rsa-sha2-512,rsa-sha2-256" {
		t.Fatalf("%v", known.hostKeys)
	}
}

// The KEXINIT reader takes any bytes without panicking.
func TestKexInitParserTakesAnyBytes(t *testing.T) {
	valid := append([]byte("SSH-2.0-Device\r\n"), 0, 0, 0, 12, 4, 20)
	valid = append(valid, make([]byte, 16)...)
	for range 2000 {
		size := rand.IntN(len(valid) + 40)
		junk := make([]byte, size)
		for index := range junk {
			if index < len(valid) && rand.IntN(4) > 0 {
				junk[index] = valid[index]
			} else {
				junk[index] = byte(rand.IntN(256))
			}
		}
		_ = parseKexInit(junk)
	}
	if lists := parseKexInit([]byte("hello\r\n")); lists.found {
		t.Fatal("found lists in nothing")
	}
}
