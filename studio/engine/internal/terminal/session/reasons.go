package session

import (
	"context"
	"errors"
	"io"
	"strings"
)

// Reason is why a connection ended (TERM-22). Every end has exactly one.
type Reason string

// The reasons a connection can end with.
const (
	PeerClosed      Reason = "peer_closed"
	User            Reason = "user"
	KeepaliveLost   Reason = "keepalive_lost"
	NetLost         Reason = "net_lost"
	ResumeFromSleep Reason = "resume_from_sleep"
	PortGone        Reason = "port_gone"
	AuthRefused     Reason = "auth_refused"
	HostKeyChanged  Reason = "hostkey_changed"
	ConnectTimeout  Reason = "connect_timeout"
	Refused         Reason = "refused"
	Unreachable     Reason = "unreachable"
	AddressGone     Reason = "address_gone"
	ConnectFailed   Reason = "connect_failed"
	Internal        Reason = "internal"
)

// EndError is how a transport or dialer says why its connection ended. Detail is a short
// fact for the words (a duration, an OS message); it never holds typed or received bytes.
type EndError struct {
	Reason Reason
	Detail string
}

func (e *EndError) Error() string {
	if e.Detail == "" {
		return string(e.Reason)
	}
	return string(e.Reason) + ": " + e.Detail
}

// failed reports whether the reason ends in Failed rather than Closed.
func failed(reason Reason) bool { return reason != PeerClosed && reason != User }

// Words is the reason as the page shows it.
func Words(reason Reason, address, detail string) string {
	with := func(text string) string {
		if detail == "" {
			return text
		}
		return text + " (" + detail + ")"
	}
	switch reason {
	case PeerClosed:
		return "Closed by the device"
	case User:
		return "Disconnected by you"
	case KeepaliveLost:
		return with("No answer from " + address)
	case NetLost:
		return with("Network lost")
	case ResumeFromSleep:
		return "PC was asleep"
	case PortGone:
		return "Cable unplugged (" + address + ")"
	case AuthRefused:
		return with("Sign-in refused")
	case HostKeyChanged:
		return "Host key changed: not connected"
	case ConnectTimeout:
		return "No answer from " + address + " in " + detail
	case Refused:
		return "Connection refused by " + address
	case Unreachable:
		return with("No route to " + address)
	case AddressGone:
		return with("This PC no longer has the address chosen to connect from")
	case ConnectFailed:
		return with("Could not connect to " + address)
	}
	return "Terminal error: the session ended; ScadaBench keeps running"
}

// endOf names the end of a connection whose transport returned err.
func endOf(err error) *EndError {
	var end *EndError
	switch {
	case errors.As(err, &end):
		return end
	case errors.Is(err, io.EOF):
		return &EndError{Reason: PeerClosed}
	}
	return &EndError{Reason: NetLost, Detail: shortDetail(err)}
}

// dialEnd names a failed dial: the dialer's own EndError, else the timeout, else the error.
func dialEnd(ctx context.Context, err error, timeout string) *EndError {
	var end *EndError
	if errors.As(err, &end) {
		return end
	}
	if errors.Is(context.Cause(ctx), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
		return &EndError{Reason: ConnectTimeout, Detail: timeout}
	}
	return &EndError{Reason: ConnectFailed, Detail: shortDetail(err)}
}

// shortDetail keeps the last part of an error text ("connect: ..."), at most 120 bytes.
func shortDetail(err error) string {
	text := err.Error()
	if at := strings.LastIndex(text, ": "); at >= 0 {
		text = text[at+2:]
	}
	if len(text) > 120 {
		text = text[:120]
	}
	return text
}
