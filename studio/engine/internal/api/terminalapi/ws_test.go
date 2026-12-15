package terminalapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// TERM-60: the socket passes the shared order (wrong origin 403, no session 401, no license
// 402) and also needs the tab's one-time token and an exact same-origin Origin.
func TestUpgradeNeedsOriginSessionLicenseAndToken(t *testing.T) {
	s := newStudio(t)
	host, port := echoDevice(t)
	tab, status := s.open(fmt.Sprintf(`{"protocol": "tcp", "host": %q, "port": %d}`, host, port))
	if status != http.StatusCreated || tab.Token == "" {
		t.Fatalf("open answered %d %+v", status, tab)
	}
	id := tab.Tab.ID
	cases := []struct {
		name   string
		header http.Header
		token  string
		want   int
	}{
		{"another site's page", http.Header{"Origin": {"http://evil.example"}, "Cookie": {s.cookie}}, tab.Token, 403},
		{"no Origin", http.Header{"Cookie": {s.cookie}}, tab.Token, 403},
		{"no session", http.Header{"Origin": {s.url}}, tab.Token, 401},
		{"no token", nil, "", 403},
		{"another token", nil, "0123456789abcdef0123456789abcdef", 403},
	}
	for _, c := range cases {
		if _, got := s.dial(id, c.token, 0, c.header); got != c.want {
			t.Fatalf("%s: %d, want %d", c.name, got, c.want)
		}
	}
	s.gate.licensed.Store(false)
	if _, got := s.dial(id, tab.Token, 0, nil); got != http.StatusPaymentRequired {
		t.Fatalf("unlicensed upgrade answered %d", got)
	}
	s.gate.licensed.Store(true)
	if _, got := s.dial(id, tab.Token, 0, nil); got != http.StatusSwitchingProtocols {
		t.Fatalf("a good upgrade answered %d", got)
	}
	if _, got := s.dial(id, tab.Token, 0, nil); got != http.StatusForbidden {
		t.Fatalf("a used token answered %d", got)
	}
	var token struct{ Token string }
	s.call(http.MethodPost, Prefix+"/tabs/"+id+"/attach", "", &token)
	if _, got := s.dial("t-unknown", token.Token, 0, nil); got != http.StatusForbidden {
		t.Fatalf("a token for another tab answered %d", got)
	}
	if response := s.call(http.MethodPost, Prefix+"/tabs/t-unknown/attach", "", nil); response.StatusCode != 404 {
		t.Fatalf("attach to an unknown tab answered %d", response.StatusCode)
	}
}

func TestTextFramesAndBadFramesCloseOnlyThePage(t *testing.T) {
	s := newStudio(t)
	host, port := echoDevice(t)
	tab, _ := s.open(fmt.Sprintf(`{"protocol": "tcp", "host": %q, "port": %d, "echo": "off"}`, host, port))
	conn, _ := s.dial(tab.Tab.ID, tab.Token, 0, nil)
	page := newBrowserTab(t, conn)
	page.until("connected", func() bool { return page.state.State == "connected" })
	page.send([]byte{0x7e, 1, 2})
	if reason := closeReason(t, conn); reason != "bad frame" {
		t.Fatalf("closed with %q", reason)
	}
	var list struct{ Tabs []map[string]any }
	s.call(http.MethodGet, Prefix+"/tabs", "", &list)
	if len(list.Tabs) != 1 || list.Tabs[0]["state"] != "connected" {
		t.Fatalf("the tab did not stay connected: %v", list.Tabs)
	}
}

// closeReason reads until the engine closes the socket and returns its reason.
func closeReason(t *testing.T, conn *websocket.Conn) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for {
		_, _, err := conn.Read(ctx)
		var closed websocket.CloseError
		if errors.As(err, &closed) {
			return closed.Reason
		}
		if err != nil {
			t.Fatalf("socket ended without a close frame: %v", err)
		}
	}
}
