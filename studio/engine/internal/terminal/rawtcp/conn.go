// Package rawtcp is the terminal's raw TCP transport: bytes pass unchanged both ways
// (TERM-45); keep-alive, no-delay and the card address come from package dial.
package rawtcp

import (
	"context"
	"net"

	"studio-engine/internal/terminal/dial"
	"studio-engine/internal/terminal/session"
)

// Conn is one raw TCP connection.
type Conn struct{ tcp *net.TCPConn }

// Dialer connects to address ("host:port") from the card address local ("" for any).
func Dialer(address, local string) session.DialFunc {
	return func(ctx context.Context, _ session.Size, _ session.Asker) (session.Transport, error) {
		tcp, err := dial.TCP(ctx, address, local)
		if err != nil {
			return nil, err
		}
		return &Conn{tcp: tcp}, nil
	}
}

func (c *Conn) Read(p []byte) (int, error) {
	n, err := c.tcp.Read(p)
	return n, dial.ReadError(err)
}

func (c *Conn) Write(p []byte) (int, error) {
	n, err := c.tcp.Write(p)
	return n, dial.ReadError(err)
}

// Resize does nothing: raw TCP has no window size.
func (c *Conn) Resize(int, int) error { return nil }

// Close closes the socket; a blocked Read or Write returns at once.
func (c *Conn) Close() error { return c.tcp.Close() }
