package terminalapi

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"studio-engine/internal/httpapi"
	"studio-engine/internal/pyjson"
	"studio-engine/internal/terminal/creds"
	"studio-engine/internal/terminal/manager"
	"studio-engine/internal/terminal/rawtcp"
	"studio-engine/internal/terminal/saved"
	"studio-engine/internal/terminal/session"
	terminalssh "studio-engine/internal/terminal/ssh"
	"studio-engine/internal/terminal/telnet"
	"studio-engine/internal/terminal/wire"
	"studio-engine/internal/testutil"
)

const launchToken = "launch-token-for-tests"

// gate is the license gate of the packaged app, switchable by the test.
type gate struct{ licensed atomic.Bool }

func (*gate) Enforced() bool   { return true }
func (g *gate) Licensed() bool { return g.licensed.Load() }

// memoryProjects is an open project held in memory.
type memoryProjects struct {
	mu      sync.Mutex
	section *pyjson.Object
}

func (*memoryProjects) Current() *pyjson.Object {
	return pyjson.NewObject().Set("id", "p1").Set("name", "Untitled substation")
}

func (p *memoryProjects) Terminal() *pyjson.Object {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.section
}

func (p *memoryProjects) UpdateTerminal(change func(*pyjson.Object) (*pyjson.Object, error)) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	next, err := change(p.section)
	if err == nil {
		p.section = next
	}
	return err
}

// studio is the engine's HTTP front with only the terminal routes, as the browser meets it.
type studio struct {
	t       *testing.T
	url     string
	cookie  string
	gate    *gate
	tabs    *manager.Manager
	secrets *creds.Memory
	project *memoryProjects
}

func (s *studio) projects() *memoryProjects { return s.project }

func newStudio(t *testing.T) *studio {
	t.Helper()
	g := &gate{}
	g.licensed.Store(true)
	secrets, project := creds.NewMemory(), &memoryProjects{}
	sshOptions := terminalssh.Options{HostKeys: terminalssh.NewHostKeys(filepath.Join(testutil.TempDir(t), "known_hosts")),
		Secrets: secrets}
	tabs := manager.New(manager.Dialers{
		"tcp": func(s saved.Session) session.DialFunc { return rawtcp.Dialer(s.Target(), s.Card) },
		"ssh": func(s saved.Session) session.DialFunc { return terminalssh.Dialer(s, sshOptions) },
		"telnet": func(s saved.Session) session.DialFunc {
			return telnet.Dialer(s.Target(), s.Card, telnet.Options{Term: s.Term, Passive: s.TelnetMode == "passive"})
		},
	}, session.Options{})
	server, err := httpapi.New(httpapi.Config{Token: launchToken, SecretKey: "secret", License: g,
		Routes: New(tabs, project, secrets, "").WithPorts(testPorts).Routes()})
	if err != nil {
		t.Fatal(err)
	}
	front := httptest.NewServer(server)
	t.Cleanup(func() {
		tabs.Shutdown(2 * time.Second)
		front.Close()
	})
	s := &studio{t: t, url: front.URL, gate: g, tabs: tabs, secrets: secrets, project: project}
	response := s.call(http.MethodPost, "/api/v1/session", `{"token": "`+launchToken+`"}`, nil)
	s.cookie = strings.Split(response.Header.Get("Set-Cookie"), ";")[0]
	return s
}

func (s *studio) call(method, path, body string, into any) *http.Response {
	s.t.Helper()
	request, _ := http.NewRequest(method, s.url+path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if s.cookie != "" {
		request.Header.Set("Cookie", s.cookie)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		s.t.Fatal(err)
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(response.Body)
	if into != nil {
		_ = json.Unmarshal(raw, into)
	}
	return response
}

type opened struct {
	Tab   session.Info `json:"tab"`
	Token string       `json:"token"`
	Error string       `json:"error"`
}

func (s *studio) open(sessionJSON string) (opened, int) {
	var result opened
	response := s.call(http.MethodPost, Prefix+"/tabs", `{"session": `+sessionJSON+`}`, &result)
	return result, response.StatusCode
}

// dial opens a tab's socket; header overrides the browser's Origin and Cookie.
func (s *studio) dial(tab, token string, after uint64, header http.Header) (*websocket.Conn, int) {
	s.t.Helper()
	if header == nil {
		header = http.Header{"Origin": {s.url}, "Cookie": {s.cookie}}
	}
	url := strings.Replace(s.url, "http", "ws", 1) + Prefix + "/socket?tab=" + tab + "&token=" + token +
		"&after=" + strconv.FormatUint(after, 10)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, response, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: header})
	if err != nil {
		if response == nil {
			s.t.Fatal(err)
		}
		return nil, response.StatusCode
	}
	s.t.Cleanup(func() { conn.CloseNow() })
	return conn, http.StatusSwitchingProtocols
}

// browserTab reads a socket as the page does.
type browserTab struct {
	t      *testing.T
	conn   *websocket.Conn
	out    bytes.Buffer
	next   uint64
	state  session.Info
	acked  map[uint32]uint32
	frames int
}

func newBrowserTab(t *testing.T, conn *websocket.Conn) *browserTab {
	return &browserTab{t: t, conn: conn, acked: map[uint32]uint32{}}
}

func (b *browserTab) until(what string, done func() bool) {
	b.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for !done() {
		_, frame, err := b.conn.Read(ctx)
		if err != nil {
			b.t.Fatalf("waiting for %s: %v", what, err)
		}
		b.frames++
		body := frame[1:]
		switch frame[0] {
		case wire.TypeOutput:
			b.out.Write(body[8:])
			b.next = binary.BigEndian.Uint64(body) + uint64(len(body)-8)
			b.send(append([]byte{wire.TypeFlow}, binary.BigEndian.AppendUint64(nil, b.next)...))
		case wire.TypeState:
			_ = json.Unmarshal(body, &b.state)
		case wire.TypeAck:
			b.acked[binary.BigEndian.Uint32(body)] = binary.BigEndian.Uint32(body[4:])
		}
	}
}

func (b *browserTab) send(frame []byte) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := b.conn.Write(ctx, websocket.MessageBinary, frame); err != nil {
		b.t.Fatal(err)
	}
}

func (b *browserTab) input(epoch, seq uint32, text string) {
	frame := append([]byte{wire.TypeInput}, binary.BigEndian.AppendUint32(nil, epoch)...)
	frame = binary.BigEndian.AppendUint32(frame, seq)
	b.send(append(frame, text...))
}

// echoDevice is a TCP device that echoes what it receives.
func echoDevice(t *testing.T) (host string, port int) {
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
			go func() { defer conn.Close(); _, _ = io.Copy(conn, conn) }()
		}
	}()
	address := listener.Addr().(*net.TCPAddr)
	return address.IP.String(), address.Port
}
