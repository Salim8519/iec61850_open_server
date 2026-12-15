// Package sshtest is a small SSH server for the Terminal's tests only: password,
// keyboard-interactive and key sign-in, a recorded PTY request, window changes and breaks, an
// echo shell, and a silent mode that never answers keep-alives.
package sshtest

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"

	xssh "golang.org/x/crypto/ssh"
)

// Server is one listening test device.
type Server struct {
	Addr      string
	HostKey   xssh.Signer
	Password  string                   // accepted password ("" refuses password sign-in)
	Questions bool                     // keyboard-interactive only, asking a hidden and a shown question
	UserKey   xssh.PublicKey           // accepted user key, or nil
	Silent    bool                     // never answer keep-alives
	Configure func(*xssh.ServerConfig) // e.g. old algorithms only

	mu     sync.Mutex
	events []string
}

// T is what Start needs of a test (testing.TB has it).
type T interface {
	Helper()
	Fatal(args ...any)
	Cleanup(func())
}

// Start listens on 127.0.0.1 with a new Ed25519 host key; change fields in setup first.
func Start(t T, setup func(*Server)) *Server {
	t.Helper()
	_, private, _ := ed25519.GenerateKey(rand.Reader)
	signer, err := xssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{HostKey: signer, Password: "secret-pw"}
	if setup != nil {
		setup(s)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	s.Addr = listener.Addr().String()
	config := s.config()
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go s.serve(conn, config)
		}
	}()
	return s
}

// Events are what the device saw, in order ("auth password ok", "pty xterm 80x24", ...).
func (s *Server) Events() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.events...)
}

// Saw reports whether an event starting with prefix happened.
func (s *Server) Saw(prefix string) bool {
	for _, event := range s.Events() {
		if strings.HasPrefix(event, prefix) {
			return true
		}
	}
	return false
}

func (s *Server) note(format string, args ...any) {
	s.mu.Lock()
	s.events = append(s.events, fmt.Sprintf(format, args...))
	s.mu.Unlock()
}

func (s *Server) config() *xssh.ServerConfig {
	config := &xssh.ServerConfig{}
	if s.Password != "" && !s.Questions {
		config.PasswordCallback = func(_ xssh.ConnMetadata, password []byte) (*xssh.Permissions, error) {
			if string(password) == s.Password {
				s.note("auth password ok")
				return nil, nil
			}
			s.note("auth password refused")
			return nil, errors.New("refused")
		}
	}
	if s.Questions {
		config.KeyboardInteractiveCallback = func(_ xssh.ConnMetadata, ask xssh.KeyboardInteractiveChallenge) (*xssh.Permissions, error) {
			answers, err := ask("Bay switch", "Two questions", []string{"Password: ", "Site code: "}, []bool{false, true})
			if err == nil && len(answers) == 2 && answers[0] == s.Password && answers[1] == "S1" {
				s.note("auth questions ok")
				return nil, nil
			}
			s.note("auth questions refused")
			return nil, errors.New("refused")
		}
	}
	if s.UserKey != nil {
		config.PublicKeyCallback = func(_ xssh.ConnMetadata, key xssh.PublicKey) (*xssh.Permissions, error) {
			if bytes.Equal(key.Marshal(), s.UserKey.Marshal()) {
				s.note("auth key ok")
				return nil, nil
			}
			return nil, errors.New("unknown key")
		}
	}
	config.AddHostKey(s.HostKey)
	if s.Configure != nil {
		s.Configure(config)
	}
	return config
}

func (s *Server) serve(conn net.Conn, config *xssh.ServerConfig) {
	server, channels, requests, err := xssh.NewServerConn(conn, config)
	if err != nil {
		s.note("handshake failed")
		return
	}
	defer server.Close()
	go func() {
		for request := range requests {
			s.note("global %s", request.Type)
			if !s.Silent && request.WantReply {
				_ = request.Reply(false, nil) // as OpenSSH answers keepalive@openssh.com
			}
		}
	}()
	for newChannel := range channels {
		if newChannel.ChannelType() != "session" {
			_ = newChannel.Reject(xssh.UnknownChannelType, "session only")
			continue
		}
		channel, channelRequests, err := newChannel.Accept()
		if err != nil {
			return
		}
		go s.session(channel, channelRequests)
	}
}

func (s *Server) session(channel xssh.Channel, requests <-chan *xssh.Request) {
	for request := range requests {
		switch request.Type {
		case "pty-req":
			var pty struct {
				Term                      string
				Cols, Rows, Width, Height uint32
				Modes                     string
			}
			if xssh.Unmarshal(request.Payload, &pty) == nil {
				s.note("pty %s %dx%d", pty.Term, pty.Cols, pty.Rows)
			}
			_ = request.Reply(true, nil)
		case "window-change":
			var size struct{ Cols, Rows, Width, Height uint32 }
			if xssh.Unmarshal(request.Payload, &size) == nil {
				s.note("window %dx%d", size.Cols, size.Rows)
			}
		case "break":
			s.note("break")
		case "shell":
			_ = request.Reply(true, nil)
			go s.echo(channel)
		default:
			if request.WantReply {
				_ = request.Reply(false, nil)
			}
		}
	}
}

// echo greets, then sends back what it gets; "exit\r" ends the shell with status 0.
func (s *Server) echo(channel xssh.Channel) {
	_, _ = channel.Write([]byte("ready\r\n"))
	buffer := make([]byte, 4096)
	for {
		n, err := channel.Read(buffer)
		if err != nil {
			return
		}
		data := buffer[:n]
		s.note("input %q", data)
		if bytes.Contains(data, []byte("exit\r")) {
			_, _ = channel.Write([]byte("bye\r\n"))
			_, _ = channel.SendRequest("exit-status", false, xssh.Marshal(struct{ Status uint32 }{0}))
			_ = channel.Close()
			return
		}
		_, _ = channel.Write(data)
	}
}
