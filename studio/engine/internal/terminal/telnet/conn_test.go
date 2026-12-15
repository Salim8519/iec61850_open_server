package telnet

import (
	"bytes"
	"context"
	"net"
	"sync"
	"testing"
	"time"

	"studio-engine/internal/terminal/session"
)

// device is the far end of one Telnet connection: it records every byte it receives.
type device struct {
	conn net.Conn
	mu   sync.Mutex
	got  []byte
}

func (d *device) received() []byte {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]byte(nil), d.got...)
}

func (d *device) send(t *testing.T, data []byte) {
	t.Helper()
	if _, err := d.conn.Write(data); err != nil {
		t.Fatal(err)
	}
}

// open dials a listening device with options and returns both ends.
func open(t *testing.T, options Options, size session.Size) (*Conn, *device) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	accepted := make(chan net.Conn, 1)
	go func() {
		conn, err := listener.Accept()
		if err == nil {
			accepted <- conn
		}
	}()
	transport, err := Dialer(listener.Addr().String(), "", options)(context.Background(), size, nil)
	if err != nil {
		t.Fatal(err)
	}
	c := transport.(*Conn)
	t.Cleanup(func() { c.Close() })
	d := &device{conn: <-accepted}
	t.Cleanup(func() { d.conn.Close() })
	go func() {
		buffer := make([]byte, 4096)
		for {
			n, err := d.conn.Read(buffer)
			d.mu.Lock()
			d.got = append(d.got, buffer[:n]...)
			d.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	return c, d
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

// read returns the next data the connection gives.
func read(t *testing.T, c *Conn) string {
	t.Helper()
	buffer := make([]byte, 1024)
	n, err := c.Read(buffer)
	if err != nil {
		t.Fatal(err)
	}
	return string(buffer[:n])
}

// Active mode asks at once; the device's answers are answered from Read without data; NAWS
// follows a resize; byte 255 is doubled both ways; Break is IAC BRK.
func TestActiveStartResizeAndBreak(t *testing.T) {
	c, d := open(t, Options{Term: "vt100"}, session.Size{Cols: 120, Rows: 30})
	until(t, "opening requests", func() bool { return bytes.Equal(d.received(), opening) })

	d.send(t, join(cmd(cmdDO, optNAWS), cmd(cmdDO, optTType), cmd(cmdWILL, optEcho), []byte{iac, cmdSB, optTType, ttypeSend, iac, se},
		[]byte{'o', 'k', iac, iac}))
	if got := read(t, c); got != "ok\xff" {
		t.Fatalf("data %q", got)
	}
	answers := join(opening, []byte{iac, cmdSB, optNAWS, 0, 120, 0, 30, iac, se},
		[]byte{iac, cmdSB, optTType, ttypeIs, 'v', 't', '1', '0', '0', iac, se})
	until(t, "answers", func() bool { return bytes.Equal(d.received(), answers) })
	if !c.DeviceEchoes() {
		t.Fatal("device echo not seen")
	}

	if err := c.Resize(132, 43); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Write([]byte{'a', 0xff, '\r'}); err != nil {
		t.Fatal(err)
	}
	if err := c.Break(); err != nil {
		t.Fatal(err)
	}
	want := join(answers, []byte{iac, cmdSB, optNAWS, 0, 132, 0, 43, iac, se}, []byte{'a', iac, iac, '\r', 0}, []byte{iac, cmdBRK})
	until(t, "resize, data and break", func() bool { return bytes.Equal(d.received(), want) })
}

// Passive mode sends nothing until the device negotiates.
func TestPassiveStartWaits(t *testing.T) {
	c, d := open(t, Options{Term: "vt100", Passive: true}, session.Size{Cols: 80, Rows: 24})
	d.send(t, []byte("login: "))
	if got := read(t, c); got != "login: " {
		t.Fatalf("data %q", got)
	}
	time.Sleep(50 * time.Millisecond)
	if got := d.received(); len(got) != 0 {
		t.Fatalf("passive sent % x before the device negotiated", got)
	}
	d.send(t, join(cmd(cmdWILL, optEcho), []byte("x")))
	if got := read(t, c); got != "x" {
		t.Fatalf("data %q", got)
	}
	want := join(cmd(cmdDO, optEcho), cmd(cmdWILL, optNAWS), cmd(cmdWILL, optTType), cmd(cmdWILL, optSGA), cmd(cmdDO, optSGA))
	until(t, "requests after the device's", func() bool { return bytes.Equal(d.received(), want) })
}

// The keep-alive sends IAC NOP while the link is quiet (TERM-23).
func TestKeepAliveSendsNOP(t *testing.T) {
	_, d := open(t, Options{Term: "vt100", Passive: true, KeepAlive: 20 * time.Millisecond}, session.Size{Cols: 80, Rows: 24})
	until(t, "two NOPs", func() bool { return bytes.Equal(d.received(), join(NOP(), NOP())) || len(d.received()) > 4 })
	if got := d.received(); !bytes.HasPrefix(got, join(NOP(), NOP())) || len(bytes.ReplaceAll(got, NOP(), nil)) != 0 {
		t.Fatalf("keep-alive sent % x", got)
	}
}

// A device that closes ends Read with an error; reading never waits for an answer that
// cannot be written.
func TestReadEndsWhenTheDeviceCloses(t *testing.T) {
	c, d := open(t, Options{Term: "vt100"}, session.Size{Cols: 80, Rows: 24})
	d.send(t, append(cmd(cmdDO, 39), 'z'))
	if got := read(t, c); got != "z" {
		t.Fatalf("data %q", got)
	}
	d.conn.Close()
	done := make(chan error, 1)
	go func() {
		_, err := c.Read(make([]byte, 64))
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("no error after the device closed")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Read did not end")
	}
}
