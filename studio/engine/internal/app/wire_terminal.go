package app

import (
	"studio-engine/internal/api"
	"studio-engine/internal/api/terminalapi"
	"studio-engine/internal/terminal/manager"
	"studio-engine/internal/terminal/rawtcp"
	"studio-engine/internal/terminal/saved"
	"studio-engine/internal/terminal/session"
)

// wireTerminal builds the Go-only Terminal tool (ADR-0154). Its tabs live in the engine, not in
// the project, and hold no goroutine or memory while none is open. Raw TCP is built; SSH,
// Telnet and serial follow in later phases and are refused in words until then.
func (e *Engine) wireTerminal() []api.Route {
	dialers := manager.Dialers{"tcp": func(s saved.Session) session.DialFunc { return rawtcp.Dialer(s.Target(), s.Card) }}
	e.Terminal = manager.New(dialers, session.Options{Logf: e.options.Logf})
	return terminalapi.New(e.Terminal, e.Projects, e.options.AdminOrigin).Routes()
}
