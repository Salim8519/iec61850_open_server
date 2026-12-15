package terminalapi

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"
)

// TERM-11: Connect works with a typed session and no saved one; keys go out, the device's
// answer comes back, a reload resumes the same stream and a closed tab is gone.
func TestConnectWithoutASavedSession(t *testing.T) {
	s := newStudio(t)
	host, port := echoDevice(t)
	tab, status := s.open(fmt.Sprintf(`{"protocol": "tcp", "host": %q, "port": %d, "echo": "off", "name": "Relay 7"}`,
		host, port))
	if status != http.StatusCreated || tab.Tab.Name != "Relay 7" || tab.Tab.Protocol != "tcp" {
		t.Fatalf("%d %+v", status, tab)
	}
	conn, _ := s.dial(tab.Tab.ID, tab.Token, 0, nil)
	page := newBrowserTab(t, conn)
	page.until("connected", func() bool { return page.state.State == "connected" })
	epoch := page.state.Epoch
	page.input(epoch, 1, "show status\r")
	page.until("the echo and its ack", func() bool { return page.out.String() == "show status\r" && page.acked[epoch] == 1 })

	var token struct{ Token string }
	s.call(http.MethodPost, Prefix+"/tabs/"+tab.Tab.ID+"/attach", "", &token)
	again, _ := s.dial(tab.Tab.ID, token.Token, page.next, nil)
	if reason := closeReason(t, conn); reason != "opened elsewhere" {
		t.Fatalf("the first page closed with %q", reason)
	}
	reloaded := newBrowserTab(t, again)
	reloaded.until("state", func() bool { return reloaded.state.State == "connected" })
	reloaded.input(epoch, 1, "show status\r") // the reload resends what it had not seen acked
	reloaded.input(epoch, 2, "q\r")
	reloaded.until("q echoed", func() bool { return reloaded.out.String() == "q\r" && reloaded.acked[epoch] == 2 })

	if response := s.call(http.MethodDelete, Prefix+"/tabs/"+tab.Tab.ID, "", nil); response.StatusCode != 200 {
		t.Fatalf("close answered %d", response.StatusCode)
	}
	if reason := closeReason(t, again); reason != "tab closed" {
		t.Fatalf("the page closed with %q", reason)
	}
	var list struct {
		Tabs      []any
		Protocols []string
	}
	s.call(http.MethodGet, Prefix+"/tabs", "", &list)
	if len(list.Tabs) != 0 || strings.Join(list.Protocols, ",") != "ssh,telnet,tcp" {
		t.Fatalf("tabs left: %v, protocols %v", list.Tabs, list.Protocols)
	}
}

func TestBadSessionsAreAnsweredInWords(t *testing.T) {
	s := newStudio(t)
	cases := map[string]string{
		`{"protocol": "tcp", "host": "10.0.0.1"}`:                "Port must be",
		`{"protocol": "serial", "serial_port": "COM3"}`:          "Serial sessions are not available in this build yet",
		`{"protocol": "ssh", "host": "10.0.0.1", "auth": "key"}`: "Choose the private key file",
		`{"protocol": "tcp", "host": "a b", "port": 1}`:          "is not an address",
		`"just text"`: `Send {"session"`,
	}
	for body, want := range cases {
		result, status := s.open(body)
		if status != http.StatusBadRequest || !strings.Contains(result.Error, want) {
			t.Fatalf("%s: %d %q", body, status, result.Error)
		}
	}
}

func TestARefusedConnectionShowsItsReason(t *testing.T) {
	s := newStudio(t)
	listener, _ := net.Listen("tcp4", "127.0.0.1:0")
	host, port := "127.0.0.1", listener.Addr().(*net.TCPAddr).Port
	listener.Close() // nothing listens there now
	tab, _ := s.open(fmt.Sprintf(`{"protocol": "tcp", "host": %q, "port": %d}`, host, port))
	conn, _ := s.dial(tab.Tab.ID, tab.Token, 0, nil)
	page := newBrowserTab(t, conn)
	page.until("failed", func() bool { return page.state.State == "failed" })
	if page.state.Reason != "refused" {
		t.Fatalf("%+v", page.state)
	}
	if !strings.Contains(page.state.Words, host) {
		t.Fatalf("the words do not name the address: %q", page.state.Words)
	}
}
