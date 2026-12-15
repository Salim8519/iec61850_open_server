package app

import (
	"path/filepath"
	"time"

	"studio-engine/internal/api"
	"studio-engine/internal/api/terminalapi"
	"studio-engine/internal/terminal/creds"
	"studio-engine/internal/terminal/manager"
	"studio-engine/internal/terminal/rawtcp"
	"studio-engine/internal/terminal/saved"
	"studio-engine/internal/terminal/serial"
	"studio-engine/internal/terminal/session"
	"studio-engine/internal/terminal/ssh"
	"studio-engine/internal/terminal/telnet"
)

// wireTerminal builds the Go-only Terminal tool (ADR-0154). Its tabs live in the engine, not in
// the project, and hold no goroutine or memory while none is open. SSH host keys are app data
// (<data>/terminal/known_hosts); remembered passwords are in Windows Credential Manager; an
// unplugged serial adapter is waited for. A protocol without a dialer here is refused in words.
func (e *Engine) wireTerminal() []api.Route {
	secrets := creds.System()
	sshOptions := ssh.Options{HostKeys: ssh.NewHostKeys(filepath.Join(e.options.DataDir, "terminal", "known_hosts")),
		Secrets: secrets, Logf: e.options.Logf}
	serialOptions := serial.Options{} // this PC's ports
	dialers := manager.Dialers{
		"serial": func(s saved.Session) session.DialFunc { return serial.Dialer(s, serialOptions) },
		"tcp":    func(s saved.Session) session.DialFunc { return rawtcp.Dialer(s.Target(), s.Card) },
		"ssh":    func(s saved.Session) session.DialFunc { return ssh.Dialer(s, sshOptions) },
		"telnet": func(s saved.Session) session.DialFunc {
			return telnet.Dialer(s.Target(), s.Card, telnet.Options{Term: s.Term, Passive: s.TelnetMode == "passive",
				KeepAlive: time.Duration(s.KeepAlive) * time.Second})
		},
	}
	waiters := manager.Waiters{"serial": func(s saved.Session) session.Waiter { return serial.Waiter(s, serialOptions) }}
	e.Terminal = manager.New(dialers, session.Options{Logf: e.options.Logf}).WithWaiters(waiters)
	ports := func() ([]serial.PortInfo, error) { return serial.Ports(serialOptions) }
	return terminalapi.New(e.Terminal, e.Projects, secrets, e.options.AdminOrigin).WithPorts(ports).Routes()
}
