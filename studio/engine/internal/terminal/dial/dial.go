// Package dial opens the terminal's TCP connections (raw TCP, Telnet, SSH): a 10 s connect
// limit set by the session, TCP keep-alive on every socket (TERM-23), no Nagle delay (TERM-50),
// an optional card address to leave from (TERM-46, as the SCADA master in ADR-0123), and
// operating-system errors named as session end reasons.
package dial

import (
	"context"
	"errors"
	"net"
	"syscall"
	"time"

	"studio-engine/internal/terminal/session"
)

// KeepAlive is the TCP keep-alive: first probe after Idle silence, then every Interval;
// Count unanswered probes end the connection (about 30 s in all).
var KeepAlive = net.KeepAliveConfig{Enable: true, Idle: 15 * time.Second, Interval: 5 * time.Second, Count: 3}

// TCP connects to address ("host:port") from local ("" lets Windows choose the card). Errors
// are *session.EndError where the reason is known.
func TCP(ctx context.Context, address, local string) (*net.TCPConn, error) {
	dialer := net.Dialer{KeepAliveConfig: KeepAlive}
	if local != "" {
		ip := net.ParseIP(local)
		if ip == nil {
			return nil, &session.EndError{Reason: session.AddressGone, Detail: local + " is not an address"}
		}
		dialer.LocalAddr = &net.TCPAddr{IP: ip}
	}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, connectError(ctx, err, local)
	}
	tcp := conn.(*net.TCPConn)
	_ = tcp.SetNoDelay(true) // keystrokes leave at once
	return tcp, nil
}

func connectError(ctx context.Context, err error, local string) error {
	if ctx.Err() != nil {
		return err // the session words its own timeout or cancel
	}
	var code syscall.Errno
	if !errors.As(err, &code) {
		return err
	}
	switch {
	case is(code, refused):
		return &session.EndError{Reason: session.Refused}
	case is(code, unreachable):
		return &session.EndError{Reason: session.Unreachable, Detail: "network or host unreachable"}
	case is(code, addressGone):
		return &session.EndError{Reason: session.AddressGone, Detail: local}
	case is(code, timedOut):
		return &session.EndError{Reason: session.ConnectTimeout, Detail: "the system's connect limit"}
	}
	return err
}

// ReadError names an error from an open connection's Read or Write; io.EOF and anything
// unknown pass unchanged (the session words them).
func ReadError(err error) error {
	var code syscall.Errno
	if err == nil || !errors.As(err, &code) {
		return err
	}
	switch {
	case is(code, timedOut):
		return &session.EndError{Reason: session.KeepaliveLost, Detail: "keep-alive unanswered"}
	case is(code, reset):
		return &session.EndError{Reason: session.NetLost, Detail: "connection reset"}
	case is(code, aborted):
		return &session.EndError{Reason: session.NetLost, Detail: "connection aborted"}
	case is(code, unreachable):
		return &session.EndError{Reason: session.NetLost, Detail: "network or host unreachable"}
	}
	return err
}

func is(code syscall.Errno, list []syscall.Errno) bool {
	for _, known := range list {
		if code == known {
			return true
		}
	}
	return false
}
