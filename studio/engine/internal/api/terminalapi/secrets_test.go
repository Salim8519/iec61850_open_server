package terminalapi

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"

	"studio-engine/internal/pyjson"
	"studio-engine/internal/terminal/session"
	"studio-engine/internal/terminal/ssh/sshtest"
	"studio-engine/internal/terminal/wire"
)

// answer sends the page's answer to the open question.
func (b *browserTab) answer(control wire.Control) {
	control.Op, control.ID = "answer", b.state.Ask.ID
	document, _ := json.Marshal(control)
	b.send(append([]byte{wire.TypeControl}, document...))
}

func (b *browserTab) untilAsked(kind string) *session.Question {
	b.t.Helper()
	b.until("question "+kind, func() bool { return b.state.Ask != nil && b.state.Ask.Kind == kind })
	return b.state.Ask
}

// TERM-13: a password typed with Remember reaches Credential Manager, never the project; it
// is used only for the saved session opened unchanged, and deleting the session deletes it.
func TestSecretsNeverReachTheProject(t *testing.T) {
	s := newStudio(t)
	device := sshtest.Start(t, nil)
	host, port, _ := net.SplitHostPort(device.Addr)
	fields := fmt.Sprintf(`"name": "Bay 1 switch", "protocol": "ssh", "host": %q, "port": %s, "user": "admin"`, host, port)
	var created savedAnswer
	s.call(http.MethodPost, Prefix+"/saved/sessions", "{"+fields+"}", &created)
	id := created.Session["id"].(string)

	tab, _ := s.open(`{"id": "` + id + `", ` + fields + `}`)
	conn, _ := s.dial(tab.Tab.ID, tab.Token, 0, nil)
	browser := newBrowserTab(t, conn)
	browser.untilAsked(session.AskHostKeyNew)
	browser.answer(wire.Control{Choice: "trust"})
	if asked := browser.untilAsked(session.AskSecret); !asked.CanRemember {
		t.Fatalf("remember not offered: %+v", asked)
	}
	browser.answer(wire.Control{Choice: "send", Answers: []string{"secret-pw"}, Remember: true})
	browser.until("connected", func() bool {
		return browser.state.State == session.Connected && strings.Contains(browser.out.String(), "ready")
	})
	if browser.state.State != session.Connected || !strings.HasPrefix(browser.state.Detail.Text, "Go · ") {
		t.Fatalf("%+v", browser.state)
	}
	document, _ := pyjson.Dumps(s.projects().Terminal())
	if project := string(document); strings.Contains(project, "secret-pw") || strings.Contains(project, "remember") {
		t.Fatalf("a secret reached the project: %s", document)
	}
	if names := s.secrets.Names(); len(names) != 1 || names[0] != "ScadaBench/terminal/p1/"+id {
		t.Fatalf("stored as %v", names)
	}

	// The same id with another user is not the saved session: nothing is filled in for it.
	other, _ := s.open(`{"id": "` + id + `", ` + strings.Replace(fields, `"admin"`, `"guest"`, 1) + `}`)
	conn, _ = s.dial(other.Tab.ID, other.Token, 0, nil)
	browser = newBrowserTab(t, conn)
	if asked := browser.untilAsked(session.AskSecret); asked.CanRemember {
		t.Fatalf("remember offered for a changed session: %+v", asked)
	}

	s.call(http.MethodDelete, Prefix+"/saved/sessions/"+id, "", nil)
	if names := s.secrets.Names(); len(names) != 0 {
		t.Fatalf("left after delete: %v", names)
	}
}
