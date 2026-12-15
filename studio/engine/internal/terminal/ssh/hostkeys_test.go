package ssh

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"os"
	"strings"
	"testing"

	xssh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"studio-engine/internal/terminal/session"
	"studio-engine/internal/terminal/ssh/sshtest"
)

func newKey(t *testing.T) xssh.Signer {
	t.Helper()
	_, private, _ := ed25519.GenerateKey(rand.Reader)
	signer, err := xssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	return signer
}

func choosing(choice string) *script {
	return answering(func(q session.Question) session.Answer {
		if q.Kind == session.AskSecret {
			return session.Answer{Choice: "send", Answers: []string{"secret-pw"}}
		}
		return session.Answer{Choice: choice}
	})
}

// TERM-41: a changed host key is asked about with the old fingerprint; Don't connect ends the
// attempt before any sign-in, so no password or keystroke reaches the device. Replacing the
// key is an explicit choice and the file then holds only the new key.
func TestChangedHostKeyBlocksBeforeAnyInput(t *testing.T) {
	d := newDevice(t, nil)
	old := newKey(t)
	if err := d.options.HostKeys.Trust(d.session.Target(), old.PublicKey(), false); err != nil {
		t.Fatal(err)
	}
	user := choosing("cancel")
	if _, err := d.open(t, user); reasonOf(t, err) != session.HostKeyChanged {
		t.Fatal(err)
	}
	asked := user.questions()
	if len(asked) != 1 || asked[0].Kind != session.AskHostKeyChanged || asked[0].Fingerprint != xssh.FingerprintSHA256(d.server.HostKey.PublicKey()) ||
		len(asked[0].Known) != 1 || !strings.Contains(asked[0].Known[0], xssh.FingerprintSHA256(old.PublicKey())) {
		t.Fatalf("%+v", asked)
	}
	for _, event := range d.server.Events() {
		if strings.HasPrefix(event, "auth") || strings.HasPrefix(event, "input") {
			t.Fatalf("sent before the key was accepted: %v", d.server.Events())
		}
	}

	read(d.mustOpen(t, choosing("replace"))).until(t, "ready")
	file, _ := os.ReadFile(d.options.HostKeys.path)
	if strings.Count(string(file), "\n") != 1 || !strings.Contains(string(file), knownhosts.Line([]string{d.session.Target()}, d.server.HostKey.PublicKey())) {
		t.Fatalf("known_hosts:\n%s", file)
	}
	read(d.mustOpen(t, choosing("fail if asked"))).until(t, "ready")
}

// Connect once does not save the key; the next connection asks again. Not trusting a new key
// ends the attempt as the user's choice.
func TestConnectOnceAndDontTrust(t *testing.T) {
	d := newDevice(t, nil)
	read(d.mustOpen(t, choosing("once"))).until(t, "ready")
	if _, err := os.Stat(d.options.HostKeys.path); !os.IsNotExist(err) {
		t.Fatal("connect once saved the key")
	}
	user := choosing("cancel")
	if _, err := d.open(t, user); reasonOf(t, err) != session.User {
		t.Fatal(err)
	}
	if len(user.questions()) != 1 || user.questions()[0].Kind != session.AskHostKeyNew {
		t.Fatalf("%+v", user.questions())
	}
}

// A device with two host keys shows the type already trusted, so its other key is never taken
// for a change.
func TestTheTrustedKeyTypeIsAskedFor(t *testing.T) {
	private, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	ecdsaKey, _ := xssh.NewSignerFromKey(private)
	d := newDevice(t, func(s *sshtest.Server) {
		s.Configure = func(config *xssh.ServerConfig) { config.AddHostKey(ecdsaKey) }
	})
	if err := d.options.HostKeys.Trust(d.session.Target(), ecdsaKey.PublicKey(), false); err != nil {
		t.Fatal(err)
	}
	if types := d.options.HostKeys.KeyTypes(d.session.Target()); len(types) != 1 || types[0] != xssh.KeyAlgoECDSA256 {
		t.Fatalf("%v", types)
	}
	read(d.mustOpen(t, choosing("fail if asked"))).until(t, "ready")
}

// Lines the app did not write are kept when a key is replaced.
func TestReplacingKeepsOtherLines(t *testing.T) {
	keys := NewHostKeys(t.TempDir() + "/known_hosts")
	other, mine := newKey(t), newKey(t)
	_ = keys.Trust("10.0.0.9:22", other.PublicKey(), false)
	_ = keys.Trust("10.0.0.1:2222", other.PublicKey(), false)
	if err := keys.Trust("10.0.0.1:2222", mine.PublicKey(), true); err != nil {
		t.Fatal(err)
	}
	file, _ := os.ReadFile(keys.path)
	text := string(file)
	if !strings.HasPrefix(text, "10.0.0.9 ") || strings.Count(text, "[10.0.0.1]:2222 ") != 1 ||
		!strings.Contains(text, string(xssh.MarshalAuthorizedKey(mine.PublicKey()))[:40]) {
		t.Fatalf("%s", text)
	}
}
