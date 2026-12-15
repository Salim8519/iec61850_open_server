// Package ssh is the Terminal's SSH transport (ADR-0154): sign-in by password,
// keyboard-interactive or key file, host keys checked against the app's known_hosts before
// anything is sent, a PTY with the session's terminal type and size, window-change, break,
// keep-alive and old algorithms only when a session allows them.
package ssh

import (
	"context"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	xssh "golang.org/x/crypto/ssh"

	"studio-engine/internal/terminal/creds"
	"studio-engine/internal/terminal/dial"
	"studio-engine/internal/terminal/saved"
	"studio-engine/internal/terminal/session"
)

// Options are shared by every SSH tab.
type Options struct {
	HostKeys  *HostKeys
	Secrets   creds.Store
	Logf      func(format string, args ...any)
	KeepAlive time.Duration // between keep-alives (30 s)
	Misses    int           // unanswered keep-alives that end the connection (3)
}

func (o *Options) defaults() {
	if o.Secrets == nil {
		o.Secrets = creds.System()
	}
	if o.Logf == nil {
		o.Logf = func(string, ...any) {}
	}
	if o.KeepAlive <= 0 {
		o.KeepAlive = 30 * time.Second
	}
	if o.Misses <= 0 {
		o.Misses = 3
	}
}

// dialing is one connection attempt.
type dialing struct {
	ctx     context.Context
	session saved.Session
	options Options
	ask     session.Asker

	savedUsed, savedFound, savedRefused bool
	remember                            *string // typed with Remember; kept only after sign-in works
	typed                               int     // passwords typed so far: a later ask says the last was refused
}

// Dialer connects the checked session s.
func Dialer(s saved.Session, options Options) session.DialFunc {
	options.defaults()
	return func(ctx context.Context, size session.Size, ask session.Asker) (session.Transport, error) {
		d := &dialing{ctx: ctx, session: s, options: options, ask: ask}
		return d.connect(size)
	}
}

func (d *dialing) connect(size session.Size) (session.Transport, error) {
	user, err := d.userName()
	if err != nil {
		return nil, err
	}
	tcp, err := dial.TCP(d.ctx, d.session.Target(), d.session.Card)
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(d.ctx, func() { _ = tcp.Close() }) // timeout or Disconnect while signing in
	conn := newWatched(tcp)
	offered := offerFor(d.session.Legacy, d.options.HostKeys.KeyTypes(d.session.Target()))
	config := &xssh.ClientConfig{User: user, Auth: d.methods(), HostKeyCallback: d.hostKey, ClientVersion: "SSH-2.0-ScadaBench"}
	offered.apply(config)
	client, channels, requests, err := xssh.NewClientConn(conn, d.session.Target(), config)
	if err != nil {
		stop()
		_ = tcp.Close()
		return nil, d.handshakeError(err, conn)
	}
	agreed := choose(offered, conn.lists())
	agreed.server = software(client.ServerVersion())
	conn.stopKeeping()
	d.keep()
	c := &Conn{client: xssh.NewClient(client, channels, requests), tcp: conn, done: make(chan struct{}),
		detail: session.Detail{Text: agreed.text(), Weak: agreed.weak()}}
	if err := c.openShell(d.session, size); err != nil {
		stop()
		_ = c.Close()
		return nil, err
	}
	if !stop() {
		_ = c.Close()
		return nil, d.ctx.Err()
	}
	if c.detail.Weak {
		d.options.Logf("terminal ssh: %s uses old algorithms (allowed by the session)", d.session.Target())
	}
	go c.keepAlive(d.options.KeepAlive, d.options.Misses)
	return c, nil
}

// userName is the session's user, or asked for when the session has none (PuTTY's "login as").
func (d *dialing) userName() (string, error) {
	if d.session.User != "" {
		return d.session.User, nil
	}
	answer, err := d.ask.Ask(d.ctx, session.Question{Kind: session.AskSecret, Title: "Sign in to " + d.session.Target(),
		Prompts: []session.Prompt{{Text: "User name", Echo: true}}})
	if err != nil {
		return "", err
	}
	if answer.Choice == "cancel" || len(answer.Answers) != 1 || strings.TrimSpace(answer.Answers[0]) == "" {
		return "", errCancelled
	}
	d.session.User = strings.TrimSpace(answer.Answers[0])
	return d.session.User, nil
}

// software is the server's version line without "SSH-2.0-": "OpenSSH_9.6p1 Ubuntu".
func software(version []byte) string {
	text := string(version)
	if dash := strings.Index(text, "-"); strings.HasPrefix(text, "SSH-") && dash >= 0 {
		if second := strings.Index(text[dash+1:], "-"); second >= 0 {
			text = text[dash+second+2:]
		}
	}
	text = strings.Map(func(r rune) rune {
		if r > unicode.MaxASCII || !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, text)
	if len(text) > 40 {
		text = text[:40]
	}
	return text
}

// Conn is one SSH shell.
type Conn struct {
	client *xssh.Client
	shell  *xssh.Session
	stdin  io.WriteCloser
	out    *io.PipeReader
	tcp    *watched
	detail session.Detail
	ending atomic.Pointer[session.EndError] // set by the keep-alive before it closes
	slept  atomic.Bool
	done   chan struct{}
	once   sync.Once
}

func (c *Conn) Read(p []byte) (int, error) {
	n, err := c.out.Read(p)
	if err != nil {
		err = c.why(err)
	}
	return n, err
}

func (c *Conn) Write(p []byte) (int, error) {
	n, err := c.stdin.Write(p)
	if err != nil {
		err = c.why(err)
	}
	return n, err
}

// why names the end: the keep-alive's verdict, else the network error under SSH, else the
// shell's own end (closed by the device).
func (c *Conn) why(err error) error {
	if end := c.ending.Load(); end != nil {
		return end
	}
	if failure := c.tcp.failure(); failure != nil && failure != io.EOF {
		if c.slept.Load() {
			return &session.EndError{Reason: session.ResumeFromSleep}
		}
		return failure
	}
	return err
}

// Resize sends window-change.
func (c *Conn) Resize(cols, rows int) error { return c.shell.WindowChange(rows, cols) }

// Break sends an RFC 4335 break of 500 ms.
func (c *Conn) Break() error {
	_, err := c.shell.SendRequest("break", false, xssh.Marshal(struct{ Length uint32 }{500}))
	return err
}

// Describe is the server and cipher for the status bar.
func (c *Conn) Describe() session.Detail { return c.detail }

// Close ends the shell and the connection; a blocked Read or Write returns at once.
func (c *Conn) Close() error {
	c.once.Do(func() { close(c.done) })
	if c.out != nil {
		_ = c.out.Close()
	}
	if c.shell != nil {
		_ = c.shell.Close()
	}
	return c.client.Close()
}
