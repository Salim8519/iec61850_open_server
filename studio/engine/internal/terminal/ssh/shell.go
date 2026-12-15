package ssh

import (
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	xssh "golang.org/x/crypto/ssh"

	"studio-engine/internal/terminal/saved"
	"studio-engine/internal/terminal/session"
)

// iutf8 is the RFC 8160 terminal mode that tells the device input is UTF-8.
const iutf8 = 42

// openShell asks for a PTY with the session's terminal type and size, then the shell. A device
// that refuses a PTY still gets the shell (as PuTTY does).
func (c *Conn) openShell(s saved.Session, size session.Size) error {
	shell, err := c.client.NewSession()
	if err != nil {
		return &session.EndError{Reason: session.ConnectFailed, Detail: "the device refused a shell session"}
	}
	c.shell = shell
	modes := xssh.TerminalModes{xssh.ECHO: 1, xssh.TTY_OP_ISPEED: 38400, xssh.TTY_OP_OSPEED: 38400, xssh.VERASE: 127}
	if s.Backspace == "bs" {
		modes[xssh.VERASE] = 8
	}
	if s.Encoding == "" || s.Encoding == "utf-8" {
		modes[iutf8] = 1
	}
	cols, rows := max(size.Cols, 1), max(size.Rows, 1)
	_ = shell.RequestPty(s.Term, rows, cols, modes)
	if c.stdin, err = shell.StdinPipe(); err != nil {
		return err
	}
	reader, writer := io.Pipe()
	shell.Stdout, shell.Stderr = writer, writer // one stream, as the device's terminal shows it
	c.out = reader
	if err := shell.Shell(); err != nil {
		return &session.EndError{Reason: session.ConnectFailed, Detail: "the device refused a shell"}
	}
	go func() {
		_ = shell.Wait()
		_ = writer.Close()
	}()
	return nil
}

// hostKey checks the server's key before anything is sent (TERM-41). A new key is asked about
// with its fingerprint; a changed one blocks unless the user replaces it or connects once.
func (d *dialing) hostKey(address string, remote net.Addr, key xssh.PublicKey) error {
	verdict, known, err := d.options.HostKeys.Check(address, remote, key)
	switch {
	case err != nil:
		return &session.EndError{Reason: session.ConnectFailed, Detail: err.Error()}
	case verdict == Trusted:
		return nil
	case verdict == Revoked:
		return &session.EndError{Reason: session.HostKeyChanged, Detail: "the key is marked revoked"}
	}
	question := session.Question{Kind: session.AskHostKeyNew, KeyType: key.Type(), Fingerprint: xssh.FingerprintSHA256(key)}
	if verdict == Changed {
		question.Kind, question.Known = session.AskHostKeyChanged, known
	}
	answer, err := d.ask.Ask(d.ctx, question)
	if err != nil {
		return err
	}
	switch {
	case answer.Choice == "once":
		return nil
	case answer.Choice == "trust" && verdict == Unknown, answer.Choice == "replace" && verdict == Changed:
		if err := d.options.HostKeys.Trust(address, key, verdict == Changed); err != nil {
			d.options.Logf("terminal ssh: the host key could not be saved: %v", err)
		}
		return nil
	case verdict == Changed:
		return &session.EndError{Reason: session.HostKeyChanged}
	}
	return &session.EndError{Reason: session.User, Detail: "host key not trusted"}
}

// handshakeError names a failed sign-in.
func (d *dialing) handshakeError(err error, conn *watched) error {
	if d.ctx.Err() != nil {
		return d.ctx.Err() // the session words its timeout or Disconnect
	}
	var end *session.EndError
	if errors.As(err, &end) {
		return end
	}
	if failure := conn.failure(); failure != nil && errors.As(failure, &end) {
		return end
	}
	text := err.Error()
	switch {
	case strings.Contains(text, "unable to authenticate"):
		return &session.EndError{Reason: session.AuthRefused}
	case strings.Contains(text, "no common algorithm"):
		if !d.session.Legacy && onlyOld(conn.lists()) {
			return &session.EndError{Reason: session.ConnectFailed, Detail: "the device only offers old encryption; allow old algorithms in the session"}
		}
		return &session.EndError{Reason: session.ConnectFailed, Detail: "no encryption in common with the device"}
	case errors.Is(err, io.EOF):
		return &session.EndError{Reason: session.ConnectFailed, Detail: "the device closed the connection while signing in"}
	}
	return err
}

// keepAlive sends keepalive@openssh.com every interval; any reply (OpenSSH answers "failure")
// proves the device is there. misses intervals without one end the connection (TERM-23). A
// jump of the wall clock past the monotonic clock means this PC was asleep.
func (c *Conn) keepAlive(every time.Duration, misses int) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	answered := make(chan struct{}, 1)
	waiting := false
	last := time.Now()
	lastWall, lastTick := last.Round(0), last
	for {
		select {
		case <-c.done:
			return
		case <-answered:
			waiting, last = false, time.Now()
		case now := <-ticker.C:
			if now.Round(0).Sub(lastWall)-now.Sub(lastTick) > every {
				c.slept.Store(true)
			}
			lastWall, lastTick = now.Round(0), now
			if !waiting {
				waiting = true
				go func() {
					if _, _, err := c.client.SendRequest("keepalive@openssh.com", true, nil); err == nil {
						answered <- struct{}{}
					}
				}()
			}
			if silent := now.Sub(last); silent >= every*time.Duration(misses) {
				end := &session.EndError{Reason: session.KeepaliveLost, Detail: fmt.Sprintf("%d keep-alives unanswered", misses)}
				if c.slept.Load() {
					end = &session.EndError{Reason: session.ResumeFromSleep}
				}
				c.ending.Store(end)
				_ = c.Close()
				return
			}
		}
	}
}
