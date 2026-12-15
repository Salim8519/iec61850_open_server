package terminalapi

import (
	"bytes"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"studio-engine/internal/terminal/session"
)

// telnetDevice accepts one connection, says "login: " without negotiating and records what
// it receives.
type telnetDevice struct {
	listener net.Listener
	conns    chan net.Conn
	mu       sync.Mutex
	got      []byte
}

func startTelnetDevice(t *testing.T) *telnetDevice {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	d := &telnetDevice{listener: listener, conns: make(chan net.Conn, 1)}
	t.Cleanup(func() { listener.Close() })
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		t.Cleanup(func() { conn.Close() })
		_, _ = conn.Write([]byte("login: "))
		d.conns <- conn
		buffer := make([]byte, 1024)
		for {
			n, err := conn.Read(buffer)
			d.mu.Lock()
			d.got = append(d.got, buffer[:n]...)
			d.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	return d
}

func (d *telnetDevice) received() []byte {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]byte(nil), d.got...)
}

// TERM-43 through the engine: local echo "auto" shows typed text until the device agrees to
// echo, Enter leaves as CR NUL, and the opening requests come first.
func TestTelnetEchoFollowsTheDevice(t *testing.T) {
	s := newStudio(t)
	device := startTelnetDevice(t)
	address := device.listener.Addr().(*net.TCPAddr)
	tab, _ := s.open(fmt.Sprintf(`{"protocol": "telnet", "host": %q, "port": %d}`, address.IP, address.Port))
	conn, _ := s.dial(tab.Tab.ID, tab.Token, 0, nil)
	browser := newBrowserTab(t, conn)
	browser.until("login prompt", func() bool {
		return browser.state.State == session.Connected && browser.out.String() == "login: "
	})
	epoch := browser.state.Epoch
	browser.input(epoch, 1, "ad\r")
	browser.until("local echo", func() bool { return browser.out.String() == "login: ad\r\n" })

	var link net.Conn
	select {
	case link = <-device.conns:
	case <-time.After(5 * time.Second):
		t.Fatal("no connection")
	}
	// IAC WILL ECHO with the password prompt: what is typed now is not shown.
	if _, err := link.Write(append([]byte{255, 251, 1}, "\r\nPassword: "...)); err != nil {
		t.Fatal(err)
	}
	browser.until("password prompt", func() bool { return browser.out.String() == "login: ad\r\n\r\nPassword: " })
	opening := []byte{255, 251, 31, 255, 251, 24, 255, 253, 1, 255, 251, 3, 255, 253, 3}
	want := append(append([]byte(nil), opening...), "ad\r\x00"...)
	until(t, "opening and CR NUL", func() bool { return bytes.Equal(device.received(), want) })
	browser.input(epoch, 2, "pw\r")
	until(t, "password", func() bool { return bytes.Equal(device.received(), append(want, "pw\r\x00"...)) })
	browser.until("ack", func() bool { return browser.acked[epoch] == 2 })
	if _, err := link.Write([]byte("\r\n$ ")); err != nil {
		t.Fatal(err)
	}
	browser.until("shell prompt", func() bool { return bytes.HasSuffix(browser.out.Bytes(), []byte("$ ")) })
	if got := browser.out.String(); got != "login: ad\r\n\r\nPassword: \r\n$ " {
		t.Fatalf("page shows %q", got)
	}
}

func until(t *testing.T, what string, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
