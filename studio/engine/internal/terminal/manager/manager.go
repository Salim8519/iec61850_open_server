// Package manager holds the engine's open terminal tabs (ADR-0154): it opens a tab for a
// checked session, hands out the one-time tokens that let a page's socket attach to a tab,
// closes tabs, and closes every tab when the engine stops. Tabs do not belong to a project:
// opening another project leaves them connected (TERM-14).
package manager

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"studio-engine/internal/terminal/saved"
	"studio-engine/internal/terminal/session"
)

// Limits of the tab table.
const (
	MaxTabs   = 32
	TokenLife = 30 * time.Second
)

// Errors the routes answer with.
var (
	ErrNoTab      = errors.New("This terminal tab is closed")
	ErrToken      = errors.New("This terminal link has expired or was used; reopen the tab")
	ErrStopping   = errors.New("ScadaBench is closing")
	ErrTooManyTab = fmt.Errorf("At most %d terminal tabs can be open. Close one first.", MaxTabs)
)

// Dialers make the connection function of a checked session, by protocol; a protocol with
// no entry is not available in this build.
type Dialers map[string]func(saved.Session) session.DialFunc

// Waiters make the waiter for an unplugged device of a checked session, by protocol (serial,
// TERM-25); a protocol with none ends when its device goes.
type Waiters map[string]func(saved.Session) session.Waiter

// Manager is the tab table.
type Manager struct {
	dialers Dialers
	waiters Waiters
	options session.Options
	now     func() time.Time

	mu     sync.Mutex
	tabs   map[string]*session.Session
	order  []string
	tokens map[string]grant
	closed bool
}

type grant struct {
	tab     string
	expires time.Time
}

// New makes an empty table; options apply to every tab.
func New(dialers Dialers, options session.Options) *Manager {
	if options.Logf == nil {
		options.Logf = func(string, ...any) {}
	}
	return &Manager{dialers: dialers, options: options, now: time.Now, tabs: map[string]*session.Session{},
		tokens: map[string]grant{}}
}

// WithWaiters sets the waiters; call it before the first Open.
func (m *Manager) WithWaiters(waiters Waiters) *Manager {
	m.waiters = waiters
	return m
}

// Opened is a new tab: its id, the token for its socket and its first connection's epoch.
type Opened struct {
	Tab   session.Info
	Token string
}

// InputError is a session the user must correct; its text is shown as it is.
type InputError struct{ error }

// Open checks the session, adds a tab and starts connecting (TERM-11: no saved session is
// needed).
func (m *Manager) Open(spec saved.Session) (Opened, error) {
	checked, err := saved.Check(spec)
	if err != nil {
		return Opened{}, InputError{err}
	}
	dialer := m.dialers[checked.Protocol]
	if dialer == nil {
		return Opened{}, InputError{fmt.Errorf("%s sessions are not available in this build yet", protocolName(checked.Protocol))}
	}
	m.mu.Lock()
	switch {
	case m.closed:
		m.mu.Unlock()
		return Opened{}, ErrStopping
	case len(m.tabs) >= MaxTabs:
		m.mu.Unlock()
		return Opened{}, ErrTooManyTab
	}
	id := "t" + random(6)
	var waiter session.Waiter
	if makeWaiter := m.waiters[checked.Protocol]; makeWaiter != nil {
		waiter = makeWaiter(checked)
	}
	tab := session.New(id, session.Spec{Waiter: waiter, Name: checked.Name, Protocol: checked.Protocol, Address: checked.Address(),
		Keys: checked.Keys(), EchoFollowsDevice: checked.EchoFollowsDevice(), Dial: dialer(checked),
		AutoReconnect: checked.AutoReconnect}, m.options)
	m.tabs[id] = tab
	m.order = append(m.order, id)
	token := m.grantLocked(id)
	m.mu.Unlock()
	m.options.Logf("terminal %s: opened %s %s", id, checked.Protocol, checked.Target()) // no user name in logs
	if _, err := tab.Connect(); err != nil {
		return Opened{}, err
	}
	return Opened{Tab: tab.Info(), Token: token}, nil
}

func protocolName(protocol string) string {
	return map[string]string{"ssh": "SSH", "telnet": "Telnet", "serial": "Serial", "tcp": "Raw TCP"}[protocol]
}

// Protocols lists the protocols this build can connect, in the saved schema's order.
func (m *Manager) Protocols() []string {
	out := []string{}
	for _, protocol := range saved.Protocols {
		if m.dialers[protocol] != nil {
			out = append(out, protocol)
		}
	}
	return out
}

// Grant is a new one-time token for tab's socket (a page reload asks for one).
func (m *Manager) Grant(tab string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.tabs[tab] == nil {
		return "", ErrNoTab
	}
	return m.grantLocked(tab), nil
}

func (m *Manager) grantLocked(tab string) string {
	now := m.now()
	for token, entry := range m.tokens {
		if now.After(entry.expires) {
			delete(m.tokens, token)
		}
	}
	token := random(16)
	m.tokens[token] = grant{tab: tab, expires: now.Add(TokenLife)}
	return token
}

// Claim uses token for tab once and returns the tab.
func (m *Manager) Claim(tab, token string) (*session.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, known := m.tokens[token]
	if !known || entry.tab != tab || m.now().After(entry.expires) {
		return nil, ErrToken
	}
	delete(m.tokens, token)
	if found := m.tabs[tab]; found != nil {
		return found, nil
	}
	return nil, ErrNoTab
}

// Tab is one open tab, or nil.
func (m *Manager) Tab(tab string) *session.Session {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.tabs[tab]
}

// Tabs lists the open tabs in the order they were opened.
func (m *Manager) Tabs() []session.Info {
	m.mu.Lock()
	tabs := make([]*session.Session, 0, len(m.order))
	for _, id := range m.order {
		tabs = append(tabs, m.tabs[id])
	}
	m.mu.Unlock()
	infos := make([]session.Info, len(tabs))
	for index, tab := range tabs {
		infos[index] = tab.Info()
	}
	return infos
}

// Close disconnects and removes a tab.
func (m *Manager) Close(tab string) error {
	m.mu.Lock()
	found := m.removeLocked(tab)
	m.mu.Unlock()
	if found == nil {
		return ErrNoTab
	}
	found.Close(2 * time.Second)
	m.options.Logf("terminal %s: tab closed", tab)
	return nil
}

func (m *Manager) removeLocked(tab string) *session.Session {
	found := m.tabs[tab]
	delete(m.tabs, tab)
	for index, id := range m.order {
		if id == tab {
			m.order = append(m.order[:index], m.order[index+1:]...)
			break
		}
	}
	for token, entry := range m.tokens {
		if entry.tab == tab {
			delete(m.tokens, token)
		}
	}
	return found
}

// Shutdown closes every tab, together, within budget, and refuses new ones. It names the
// tabs whose goroutines did not end in time.
func (m *Manager) Shutdown(budget time.Duration) []string {
	m.mu.Lock()
	m.closed = true
	tabs := m.tabs
	m.tabs, m.order, m.tokens = map[string]*session.Session{}, nil, map[string]grant{}
	m.mu.Unlock()
	var mu sync.Mutex
	var late []string
	var all sync.WaitGroup
	for id, tab := range tabs {
		all.Add(1)
		go func() {
			defer all.Done()
			if !tab.Close(budget) {
				mu.Lock()
				late = append(late, id)
				mu.Unlock()
			}
		}()
	}
	all.Wait()
	if len(late) > 0 {
		m.options.Logf("terminal: %d tab(s) still closing at exit: %s", len(late), strings.Join(late, ", "))
	}
	return late
}

func random(size int) string {
	buffer := make([]byte, size)
	_, _ = rand.Read(buffer)
	return hex.EncodeToString(buffer)
}
