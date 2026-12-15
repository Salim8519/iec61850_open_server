// Package creds keeps the Terminal's remembered passwords and key passphrases outside the
// project (TERM-13, ADR-0154): in Windows Credential Manager, one generic entry per saved
// session, named ScadaBench/terminal/<project-id>/<session-id>. Other systems have no store
// and answer "not available". Secrets never reach a log, the project or the page's list.
package creds

import (
	"errors"
	"strings"
	"sync"
)

// MaxSecret is the longest secret kept (Credential Manager's blob limit is 2560 bytes).
const MaxSecret = 2048

// Errors of a store.
var (
	ErrUnavailable = errors.New("Remembering passwords is not available on this system")
	ErrTooLong     = errors.New("This password is too long to remember")
)

// Store holds secrets by name.
type Store interface {
	// Available reports whether Put can work on this system.
	Available() bool
	// Get returns the secret of name; found is false when there is none.
	Get(name string) (secret string, found bool, err error)
	// Put writes the secret of name, replacing any; user is shown next to it in Windows.
	Put(name, user, secret string) error
	// Delete removes name; a missing name is not an error.
	Delete(name string) error
}

// Prefix starts every entry name, so the app's entries can be told from others in Windows.
const Prefix = "ScadaBench/terminal/"

// Name is the entry of session in project; "" when either id is missing or not plain (the
// session cannot be remembered).
func Name(project, session string) string {
	if !plain(project) || !plain(session) {
		return ""
	}
	return Prefix + project + "/" + session
}

func plain(id string) bool {
	if id == "" || len(id) > 80 {
		return false
	}
	return !strings.ContainsFunc(id, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_')
	})
}

// Memory is a store in memory for tests and for systems without Credential Manager when a
// caller wants one; it is never written to disk.
type Memory struct {
	mu      sync.Mutex
	secrets map[string]string
}

// NewMemory is an empty memory store.
func NewMemory() *Memory { return &Memory{secrets: map[string]string{}} }

// Available is always true.
func (m *Memory) Available() bool { return true }

// Get returns the secret of name.
func (m *Memory) Get(name string) (string, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	secret, found := m.secrets[name]
	return secret, found, nil
}

// Put writes the secret of name.
func (m *Memory) Put(name, _ string, secret string) error {
	if len(secret) > MaxSecret {
		return ErrTooLong
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.secrets[name] = secret
	return nil
}

// Delete removes name.
func (m *Memory) Delete(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.secrets, name)
	return nil
}

// Names lists the stored names (tests).
func (m *Memory) Names() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	names := make([]string, 0, len(m.secrets))
	for name := range m.secrets {
		names = append(names, name)
	}
	return names
}

// none is the store of a system without Credential Manager.
type none struct{}

func (none) Available() bool                  { return false }
func (none) Get(string) (string, bool, error) { return "", false, nil }
func (none) Put(string, string, string) error { return ErrUnavailable }
func (none) Delete(string) error              { return nil }
