package ssh

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"os"
	"path/filepath"
	"slices"
	"testing"

	xssh "golang.org/x/crypto/ssh"

	"studio-engine/internal/terminal/session"
	"studio-engine/internal/terminal/ssh/sshtest"
	"studio-engine/internal/testutil"
)

// TERM-40: password sign-in opens a PTY with the terminal type and size, sends size changes,
// and a password typed with Remember is kept outside the project and used next time.
func TestSignInMethodsAndWindowSize(t *testing.T) {
	d := newDevice(t, nil)
	user := trustAndType("secret-pw")
	conn := d.mustOpen(t, user)
	out := read(conn)
	out.until(t, "ready")
	if !d.server.Saw("pty xterm-256color 100x30") {
		t.Fatalf("pty: %v", d.server.Events())
	}
	if err := conn.Resize(120, 40); err != nil {
		t.Fatal(err)
	}
	eventually(t, "window-change", func() bool { return d.server.Saw("window 120x40") })
	if _, err := conn.Write([]byte("show ver\r")); err != nil {
		t.Fatal(err)
	}
	out.until(t, "show ver\r")
	kinds := []string{}
	for _, q := range user.questions() {
		kinds = append(kinds, q.Kind)
	}
	if !slices.Equal(kinds, []string{session.AskHostKeyNew, session.AskSecret}) || !user.questions()[1].CanRemember {
		t.Fatalf("questions %+v", user.questions())
	}
	if secret, found, _ := d.options.Secrets.Get(d.session.SecretName); !found || secret != "secret-pw" {
		t.Fatal("the password was not remembered")
	}
	_, _ = conn.Write([]byte("exit\r"))
	out.until(t, "bye")
	if err := out.ended(t); err.Error() != "EOF" {
		t.Fatalf("a shell that exits is closed by the device, not %v", err)
	}

	again := answering(func(q session.Question) session.Answer { t.Fatalf("asked again: %+v", q); return session.Answer{} })
	read(d.mustOpen(t, again)).until(t, "ready")
}

// A remembered password the device refuses is asked for again, with a note; signing in
// without Remember then forgets the refused one.
func TestARefusedRememberedPasswordIsAskedAgain(t *testing.T) {
	d := newDevice(t, nil)
	_ = d.options.Secrets.Put(d.session.SecretName, "admin", "old-pw")
	user := answering(func(q session.Question) session.Answer {
		if q.Kind == session.AskSecret {
			return session.Answer{Choice: "send", Answers: []string{"secret-pw"}}
		}
		return session.Answer{Choice: "trust"}
	})
	read(d.mustOpen(t, user)).until(t, "ready")
	asked := user.questions()
	if len(asked) != 2 || asked[1].Text != "The remembered password was refused." {
		t.Fatalf("%+v", asked)
	}
	if _, found, _ := d.options.Secrets.Get(d.session.SecretName); found {
		t.Fatal("a refused password stayed remembered")
	}
}

// Keyboard-interactive shows the device's own questions, hidden or shown as it asks.
func TestKeyboardInteractiveQuestions(t *testing.T) {
	d := newDevice(t, func(s *sshtest.Server) { s.Questions = true })
	user := answering(func(q session.Question) session.Answer {
		if q.Kind == session.AskSecret {
			return session.Answer{Choice: "send", Answers: []string{"secret-pw", "S1"}}
		}
		return session.Answer{Choice: "trust"}
	})
	read(d.mustOpen(t, user)).until(t, "ready")
	q := user.questions()[1]
	if q.Title != "Bay switch" || q.Text != "Two questions" || len(q.Prompts) != 2 || q.Prompts[0].Echo || !q.Prompts[1].Echo || q.CanRemember {
		t.Fatalf("%+v", q)
	}
	if !d.server.Saw("auth questions ok") {
		t.Fatal(d.server.Events())
	}
}

// A key file with a passphrase: a wrong passphrase is asked again; the right one signs in.
func TestKeyFileWithPassphrase(t *testing.T) {
	public, private, _ := ed25519.GenerateKey(rand.Reader)
	userKey, _ := xssh.NewPublicKey(public)
	block, err := xssh.MarshalPrivateKeyWithPassphrase(private, "test", []byte("open sesame"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(testutil.TempDir(t), "id_ed25519")
	if err := os.WriteFile(path, pem.EncodeToMemory(block), 0o600); err != nil {
		t.Fatal(err)
	}
	d := newDevice(t, func(s *sshtest.Server) { s.Password, s.UserKey = "", userKey })
	d.session.Auth, d.session.KeyFile = "key", path
	tries := []string{"wrong", "open sesame"}
	user := answering(func(q session.Question) session.Answer {
		if q.Kind != session.AskSecret {
			return session.Answer{Choice: "trust"}
		}
		next := tries[0]
		tries = tries[1:]
		return session.Answer{Choice: "send", Answers: []string{next}}
	})
	read(d.mustOpen(t, user)).until(t, "ready")
	asked := user.questions()
	if len(asked) != 3 || asked[1].Title != "Passphrase for id_ed25519" || asked[2].Text != "Wrong passphrase." {
		t.Fatalf("%+v", asked)
	}
	if !d.server.Saw("auth key ok") {
		t.Fatal(d.server.Events())
	}

	d.session.KeyFile = filepath.Join(filepath.Dir(path), "missing")
	if _, err := d.open(t, user); reasonOf(t, err) != session.AuthRefused {
		t.Fatal(err)
	}
}

// Cancel on the password question ends the attempt as the user's choice, and a session with
// no user name asks for one first.
func TestCancelAndAskedUserName(t *testing.T) {
	d := newDevice(t, nil)
	d.session.User = ""
	user := answering(func(q session.Question) session.Answer {
		switch {
		case q.Kind != session.AskSecret:
			return session.Answer{Choice: "trust"}
		case q.Prompts[0].Text == "User name":
			return session.Answer{Choice: "send", Answers: []string{"admin"}}
		}
		return session.Answer{Choice: "cancel"}
	})
	if _, err := d.open(t, user); reasonOf(t, err) != session.User {
		t.Fatal(err)
	}
	if asked := user.questions(); len(asked) != 3 || !asked[0].Prompts[0].Echo {
		t.Fatalf("%+v", asked)
	}
	if d.server.Saw("input") {
		t.Fatal("something was sent")
	}
}

// A typed password the device refuses is asked for again, saying so.
func TestARefusedTypedPasswordIsAskedAgain(t *testing.T) {
	d := newDevice(t, nil)
	tries := []string{"wrong", "secret-pw"}
	user := answering(func(q session.Question) session.Answer {
		if q.Kind != session.AskSecret {
			return session.Answer{Choice: "trust"}
		}
		next := tries[0]
		tries = tries[1:]
		return session.Answer{Choice: "send", Answers: []string{next}}
	})
	read(d.mustOpen(t, user)).until(t, "ready")
	if asked := user.questions(); len(asked) != 3 || asked[1].Text != "" || asked[2].Text != "The device refused that password." {
		t.Fatalf("%+v", asked)
	}
}
