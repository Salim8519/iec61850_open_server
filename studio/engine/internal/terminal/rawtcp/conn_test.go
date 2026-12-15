package rawtcp

import (
	"bytes"
	"context"
	"io"
	"net"
	"testing"
	"time"

	"studio-engine/internal/terminal/session"
)

func echoServer(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				_, _ = io.Copy(conn, conn)
			}()
		}
	}()
	return listener.Addr().String()
}

// TERM-45: raw TCP passes every byte value unchanged both ways (255, NUL, CR, LF included).
func TestBytesPassUnchanged(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	transport, err := Dialer(echoServer(t), "")(ctx, session.Size{Cols: 80, Rows: 24}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer transport.Close()
	var sent []byte
	for round := 0; round < 64; round++ {
		for value := 0; value < 256; value++ {
			sent = append(sent, byte(value))
		}
	}
	go func() { _, _ = transport.Write(sent) }()
	got := make([]byte, len(sent))
	if _, err := io.ReadFull(transport, got); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, sent) {
		t.Fatal("bytes changed on the way")
	}
	if transport.Resize(120, 40) != nil {
		t.Fatal("resize must be a no-op")
	}
}

func TestCloseEndsABlockedRead(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	transport, err := Dialer(echoServer(t), "")(ctx, session.Size{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		_, _ = transport.Read(make([]byte, 1))
		close(done)
	}()
	time.Sleep(20 * time.Millisecond)
	transport.Close()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("read did not return after close")
	}
}
