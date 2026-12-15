package session

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// TERM-61: the log names tabs, protocols, addresses and reasons, never typed or received bytes.
func TestLogsHoldNoKeystrokesOrSecrets(t *testing.T) {
	var mu sync.Mutex
	var lines []string
	l := newLab()
	s := newTestSession(t, l, Options{Logf: func(format string, args ...any) {
		mu.Lock()
		defer mu.Unlock()
		lines = append(lines, strings.TrimSpace(fmt.Sprintf(format, args...)))
	}})
	s.spec.Address = "admin@10.0.0.9:23"
	p := attach(t, s, 0)
	epoch, _ := s.Connect()
	device := l.device(t)
	p.untilState(Connected)
	go func() {
		buffer := make([]byte, 64)
		_, _ = device.Read(buffer)
		_, _ = device.Write([]byte("DEVICE-OUTPUT-7781"))
		device.Close()
	}()
	_ = p.send(epoch, 1, "password-typed-4410\r")
	p.untilState(Closed)
	s.Close(time.Second)
	mu.Lock()
	joined := strings.Join(lines, "\n")
	mu.Unlock()
	for _, secret := range []string{"password-typed-4410", "DEVICE-OUTPUT-7781"} {
		if strings.Contains(joined, secret) {
			t.Fatalf("log holds %q:\n%s", secret, joined)
		}
	}
	if strings.Contains(joined, "admin@") {
		t.Fatalf("log holds the user name:\n%s", joined)
	}
	for _, fact := range []string{"terminal t1", "tcp", "10.0.0.9:23", "peer_closed"} {
		if !strings.Contains(joined, fact) {
			t.Fatalf("log misses %q:\n%s", fact, joined)
		}
	}
}
