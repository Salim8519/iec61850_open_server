package ssh

import (
	"context"
	"errors"
	"net"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"studio-engine/internal/terminal/creds"
	"studio-engine/internal/terminal/saved"
	"studio-engine/internal/terminal/session"
	"studio-engine/internal/terminal/ssh/sshtest"
	"studio-engine/internal/testutil"
)

// script answers questions as a user would and records them.
type script struct {
	mu     sync.Mutex
	asked  []session.Question
	answer func(q session.Question) session.Answer
}

func answering(answer func(q session.Question) session.Answer) *script {
	return &script{answer: answer}
}

func (s *script) Ask(_ context.Context, q session.Question) (session.Answer, error) {
	s.mu.Lock()
	s.asked = append(s.asked, q)
	s.mu.Unlock()
	return s.answer(q), nil
}

func (s *script) questions() []session.Question {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]session.Question(nil), s.asked...)
}

// trustAndType trusts a new key and types password for any secret, with Remember.
func trustAndType(password string) *script {
	return answering(func(q session.Question) session.Answer {
		if q.Kind == session.AskSecret {
			return session.Answer{Choice: "send", Answers: []string{password}, Remember: true}
		}
		return session.Answer{Choice: "trust"}
	})
}

// device is a test server with the session that reaches it.
type device struct {
	server  *sshtest.Server
	session saved.Session
	options Options
}

func newDevice(t *testing.T, setup func(*sshtest.Server)) *device {
	t.Helper()
	server := sshtest.Start(t, setup)
	host, port, _ := net.SplitHostPort(server.Addr)
	number, _ := strconv.Atoi(port)
	checked, err := saved.Check(saved.Session{Protocol: "ssh", Host: host, Port: number, User: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	checked.SecretName = creds.Name("p1", "s1")
	keys := NewHostKeys(filepath.Join(testutil.TempDir(t), "terminal", "known_hosts"))
	return &device{server: server, session: checked, options: Options{HostKeys: keys, Secrets: creds.NewMemory()}}
}

func (d *device) open(t *testing.T, ask session.Asker) (*Conn, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	transport, err := Dialer(d.session, d.options)(ctx, session.Size{Cols: 100, Rows: 30}, ask)
	if err != nil {
		return nil, err
	}
	conn := transport.(*Conn)
	t.Cleanup(func() { _ = conn.Close() })
	return conn, nil
}

func (d *device) mustOpen(t *testing.T, ask session.Asker) *Conn {
	t.Helper()
	conn, err := d.open(t, ask)
	if err != nil {
		t.Fatal(err)
	}
	return conn
}

// reader collects a connection's output.
type reader struct {
	mu   sync.Mutex
	text strings.Builder
	end  error
	done chan struct{}
}

func read(conn *Conn) *reader {
	r := &reader{done: make(chan struct{})}
	go func() {
		defer close(r.done)
		buffer := make([]byte, 4096)
		for {
			n, err := conn.Read(buffer)
			r.mu.Lock()
			r.text.Write(buffer[:n])
			if err != nil {
				r.end = err
			}
			r.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	return r
}

func (r *reader) until(t *testing.T, text string) {
	t.Helper()
	eventually(t, "output "+text, func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		return strings.Contains(r.text.String(), text)
	})
}

// ended waits for the end and returns its reason.
func (r *reader) ended(t *testing.T) error {
	t.Helper()
	select {
	case <-r.done:
	case <-time.After(10 * time.Second):
		t.Fatal("the connection did not end")
	}
	return r.end
}

func reasonOf(t *testing.T, err error) session.Reason {
	t.Helper()
	var end *session.EndError
	if !errors.As(err, &end) {
		t.Fatalf("not an end reason: %v", err)
	}
	return end.Reason
}

func eventually(t *testing.T, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !done(); time.Sleep(2 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("waited for %s", what)
		}
	}
}
