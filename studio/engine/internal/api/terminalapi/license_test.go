package terminalapi

import (
	"fmt"
	"net/http"
	"testing"
)

// TERM-64: when the license stops (trial ended), a tab already open keeps working, so no
// command to a device is cut in the middle; opening or reattaching a tab answers 402.
func TestOpenSessionsAreNotCutByTheGate(t *testing.T) {
	s := newStudio(t)
	host, port := echoDevice(t)
	tab, _ := s.open(fmt.Sprintf(`{"protocol": "tcp", "host": %q, "port": %d, "echo": "off"}`, host, port))
	conn, _ := s.dial(tab.Tab.ID, tab.Token, 0, nil)
	page := newBrowserTab(t, conn)
	page.until("connected", func() bool { return page.state.State == "connected" })
	s.gate.licensed.Store(false)
	page.input(page.state.Epoch, 1, "copy run start\r")
	page.until("the device's answer", func() bool { return page.out.String() == "copy run start\r" })
	if _, status := s.open(fmt.Sprintf(`{"protocol": "tcp", "host": %q, "port": %d}`, host, port)); status != 402 {
		t.Fatalf("a new tab while unlicensed answered %d", status)
	}
	if response := s.call(http.MethodPost, Prefix+"/tabs/"+tab.Tab.ID+"/attach", "", nil); response.StatusCode != 402 {
		t.Fatalf("a new token while unlicensed answered %d", response.StatusCode)
	}
}
