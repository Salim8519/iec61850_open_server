package dial

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"testing"
	"time"

	"studio-engine/internal/terminal/session"
)

func reason(t *testing.T, err error) session.Reason {
	t.Helper()
	var end *session.EndError
	if !errors.As(err, &end) {
		t.Fatalf("not an end reason: %v", err)
	}
	return end.Reason
}

// TERM-46: a session leaves from the chosen card address; an address this PC does not have
// fails with a reason instead of leaving from another card.
func TestChosenCardAddressIsUsed(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	seen := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err == nil {
			seen <- conn.RemoteAddr().(*net.TCPAddr).IP.String()
			conn.Close()
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := TCP(ctx, listener.Addr().String(), "127.0.0.2")
	if err != nil {
		t.Skipf("this system cannot leave from 127.0.0.2: %v", err)
	}
	conn.Close()
	if from := <-seen; from != "127.0.0.2" {
		t.Fatalf("left from %s", from)
	}
	_, err = TCP(ctx, listener.Addr().String(), "192.0.2.77")
	if reason(t, err) != session.AddressGone {
		t.Fatal(err)
	}
	if _, err = TCP(ctx, listener.Addr().String(), "card-7"); reason(t, err) != session.AddressGone {
		t.Fatal(err)
	}
}

func TestAClosedPortIsRefused(t *testing.T) {
	listener, _ := net.Listen("tcp4", "127.0.0.1:0")
	address := listener.Addr().String()
	listener.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := TCP(ctx, address, ""); reason(t, err) != session.Refused {
		t.Fatal(err)
	}
}

func TestACancelledConnectIsLeftToTheSession(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := TCP(ctx, "192.0.2.1:23", "")
	var end *session.EndError
	if err == nil || errors.As(err, &end) {
		t.Fatalf("cancel became %v", err)
	}
}

func TestOpenConnectionErrorsAreNamed(t *testing.T) {
	wrap := func(code error) error { return &net.OpError{Op: "read", Err: os.NewSyscallError("wsarecv", code)} }
	cases := map[error]session.Reason{
		wrap(timedOut[0]): session.KeepaliveLost,
		wrap(reset[0]):    session.NetLost,
		wrap(aborted[0]):  session.NetLost,
	}
	for err, want := range cases {
		if got := reason(t, ReadError(err)); got != want {
			t.Fatalf("%v: %s", err, got)
		}
	}
	if ReadError(io.EOF) != io.EOF || ReadError(nil) != nil {
		t.Fatal("EOF and nil must pass unchanged")
	}
	other := fmt.Errorf("odd")
	if ReadError(other) != other {
		t.Fatal("unknown errors pass unchanged")
	}
}
