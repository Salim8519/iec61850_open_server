package ssh

import (
	"bufio"
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"

	xssh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// HostKeys is the Terminal's known_hosts file in app data (TERM-41), in OpenSSH's format so
// it can be read and edited with any tool. Keys are added only after the user trusts them.
type HostKeys struct {
	path string
	mu   sync.Mutex
}

// NewHostKeys uses the file at path; it is created at the first trusted key.
func NewHostKeys(path string) *HostKeys { return &HostKeys{path: path} }

// Verdict is a host key check.
type Verdict int

// Verdicts.
const (
	Trusted Verdict = iota
	Unknown
	Changed
	Revoked
)

// Check looks key up for address (as dialled, "host:port") reached at remote; known are the
// fingerprints trusted before when the key changed.
func (h *HostKeys) Check(address string, remote net.Addr, key xssh.PublicKey) (Verdict, []string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	callback, err := h.callbackLocked()
	if err != nil {
		return Unknown, nil, err
	}
	err = callback(address, remote, key)
	var keyErr *knownhosts.KeyError
	var revoked *knownhosts.RevokedError
	switch {
	case err == nil:
		return Trusted, nil, nil
	case errors.As(err, &revoked):
		return Revoked, nil, nil
	case errors.As(err, &keyErr) && len(keyErr.Want) == 0:
		return Unknown, nil, nil
	case errors.As(err, &keyErr):
		known := make([]string, len(keyErr.Want))
		for index, want := range keyErr.Want {
			known[index] = want.Key.Type() + " " + xssh.FingerprintSHA256(want.Key)
		}
		return Changed, known, nil
	}
	return Unknown, nil, err
}

// KeyTypes are the types of the keys trusted for address, so the handshake can ask for them.
func (h *HostKeys) KeyTypes(address string) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	callback, err := h.callbackLocked()
	if err != nil {
		return nil
	}
	var keyErr *knownhosts.KeyError
	anywhere := &net.TCPAddr{IP: net.IPv4zero} // no line names it: only address is matched
	if err := callback(address, anywhere, probeKey()); !errors.As(err, &keyErr) {
		return nil
	}
	var types []string
	for _, want := range keyErr.Want {
		types = append(types, want.Key.Type())
	}
	return types
}

// Trust adds key for address. With replace, lines naming exactly this address are removed
// first (a changed key the user accepted); other lines are kept as written.
func (h *HostKeys) Trust(address string, key xssh.PublicKey, replace bool) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	host := knownhosts.Normalize(address)
	old, err := os.ReadFile(h.path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	var out bytes.Buffer
	scanner := bufio.NewScanner(bytes.NewReader(old))
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	for scanner.Scan() {
		line := scanner.Text()
		if replace && namesHost(line, host) {
			continue
		}
		out.WriteString(line + "\n")
	}
	out.WriteString(knownhosts.Line([]string{host}, key) + "\n")
	if err := os.MkdirAll(filepath.Dir(h.path), 0o700); err != nil {
		return err
	}
	temporary := h.path + ".new"
	if err := os.WriteFile(temporary, out.Bytes(), 0o600); err != nil {
		return err
	}
	return os.Rename(temporary, h.path)
}

// namesHost reports whether a plain known_hosts line lists host among its names.
func namesHost(line, host string) bool {
	fields := strings.Fields(line)
	if len(fields) < 3 || strings.HasPrefix(fields[0], "#") || strings.HasPrefix(fields[0], "@") {
		return false
	}
	for _, name := range strings.Split(fields[0], ",") {
		if name == host {
			return true
		}
	}
	return false
}

func (h *HostKeys) callbackLocked() (xssh.HostKeyCallback, error) {
	if _, err := os.Stat(h.path); errors.Is(err, os.ErrNotExist) {
		return func(string, net.Addr, xssh.PublicKey) error { return &knownhosts.KeyError{} }, nil // no key yet
	}
	callback, err := knownhosts.New(h.path)
	if err != nil {
		return nil, fmt.Errorf("the known hosts file cannot be read: %w", err)
	}
	return callback, nil
}

var probe struct {
	once sync.Once
	key  xssh.PublicKey
}

// probeKey is a key no host has; checking it lists the keys a host does have.
func probeKey() xssh.PublicKey {
	probe.once.Do(func() {
		public, _, _ := ed25519.GenerateKey(rand.Reader)
		probe.key, _ = xssh.NewPublicKey(public)
	})
	return probe.key
}
