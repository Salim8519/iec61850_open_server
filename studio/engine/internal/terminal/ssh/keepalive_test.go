package ssh

import (
	"testing"
	"time"

	"studio-engine/internal/terminal/session"
	"studio-engine/internal/terminal/ssh/sshtest"
)

// TERM-23: a device that stops answering keep-alives is lost after three misses, with that
// reason; one that answers stays connected however quiet it is.
func TestSilentPeerIsLostAfterThreeMisses(t *testing.T) {
	d := newDevice(t, func(s *sshtest.Server) { s.Silent = true })
	d.options.KeepAlive, d.options.Misses = 40*time.Millisecond, 3
	conn := d.mustOpen(t, trustAndType("secret-pw"))
	out := read(conn)
	out.until(t, "ready")
	started := time.Now()
	err := out.ended(t)
	if reasonOf(t, err) != session.KeepaliveLost || time.Since(started) < 100*time.Millisecond {
		t.Fatalf("%v after %v", err, time.Since(started))
	}
	if _, err := conn.Write([]byte("x")); reasonOf(t, err) != session.KeepaliveLost {
		t.Fatal(err)
	}

	alive := newDevice(t, nil)
	alive.options.KeepAlive, alive.options.Misses = 20*time.Millisecond, 3
	conn = alive.mustOpen(t, trustAndType("secret-pw"))
	out = read(conn)
	out.until(t, "ready")
	time.Sleep(300 * time.Millisecond)
	if _, err := conn.Write([]byte("still here\r")); err != nil {
		t.Fatal(err)
	}
	out.until(t, "still here")
	if !alive.server.Saw("global keepalive@openssh.com") {
		t.Fatal(alive.server.Events())
	}
}

// Break is passed to the device as an RFC 4335 break request.
func TestBreakReachesTheDevice(t *testing.T) {
	d := newDevice(t, nil)
	conn := d.mustOpen(t, trustAndType("secret-pw"))
	read(conn).until(t, "ready")
	if err := conn.Break(); err != nil {
		t.Fatal(err)
	}
	eventually(t, "break", func() bool { return d.server.Saw("break") })
}
