// Package session is one terminal tab in the engine (ADR-0154): its connection state, the
// connection epoch, exactly-once input, the output ring and the page's credit window. Each
// connection runs in its own goroutines with panic recovery, so a failing session ends as
// Failed with a reason and never stops the engine or other sessions (TERM-21). Terminal
// bytes stay here: they never reach the event bus, the push stream or a log (TERM-52).
package session

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"studio-engine/internal/terminal/keys"
)

// Transport is one open connection to a device.
type Transport interface {
	Read(p []byte) (int, error)
	Write(p []byte) (int, error)
	Resize(cols, rows int) error
	Close() error
}

// Unpausable is implemented by transports that cannot make the device wait (serial): the
// session keeps reading into the ring and reports what the page missed.
type Unpausable interface{ Unpausable() }

// Breaker is implemented by transports that can send a break (serial, Telnet).
type Breaker interface{ Break() error }

// DeviceEcho is implemented by transports that learn whether the device echoes (Telnet's
// ECHO option); local echo "auto" follows it.
type DeviceEcho interface{ DeviceEchoes() bool }

// Size is the terminal window in cells.
type Size struct{ Cols, Rows int }

// DialFunc opens a connection; ctx ends at the connect timeout or on Disconnect. ask puts a
// question to the user (a host key, a password); the timeout is paused while it is open.
type DialFunc func(ctx context.Context, size Size, ask Asker) (Transport, error)

// Describer is implemented by transports that can say what the link is, such as the SSH
// server and cipher; Weak marks old algorithms (TERM-42).
type Describer interface{ Describe() Detail }

// Detail is the link as the status bar shows it.
type Detail struct {
	Text string `json:"text"`
	Weak bool   `json:"weak"`
}

// Spec is what a tab connects to and how its keys are sent.
type Spec struct {
	Name     string
	Protocol string // tcp, telnet, ssh, serial
	Address  string // as shown: "10.0.0.1:23", "admin@10.0.0.2:22", "COM3 9600 8N1"
	Keys     keys.Settings
	Dial     DialFunc
	// EchoFollowsDevice shows typed text locally while the device does not echo it, on
	// transports that know (Telnet with local echo "auto"); otherwise Keys.Echo decides.
	EchoFollowsDevice bool
	// AutoReconnect reconnects after a lost connection, after a countdown the page shows
	// (TERM-24); off by default.
	AutoReconnect bool
	// Waiter, when set, waits for an unplugged device (PortGone) and reconnects (TERM-25).
	Waiter Waiter
}

// Options bound a session; zero fields take the documented defaults.
type Options struct {
	RingBytes       int             // output kept for a reload (4 MB)
	Window          int             // undrawn output the page may have (256 KB)
	ConnectTimeout  time.Duration   // 10 s
	FlushEvery      time.Duration   // output frames at most this often while busy (16 ms)
	FlushBytes      int             // output frame size (32 KB)
	MaxPendingInput int             // input waiting to be written (1 MB)
	RetryDelays     []time.Duration // waits before automatic reconnects, the last repeated (5, 10, 20, 30 s)
	Logf            func(format string, args ...any)
	Now             func() time.Time
}

func (o *Options) defaults() {
	o.RingBytes = cmpOr(o.RingBytes, 4<<20)
	o.Window = cmpOr(o.Window, 256<<10)
	o.ConnectTimeout = cmpOr(o.ConnectTimeout, 10*time.Second)
	o.FlushEvery = cmpOr(o.FlushEvery, 16*time.Millisecond)
	o.FlushBytes = cmpOr(o.FlushBytes, 32<<10)
	o.MaxPendingInput = cmpOr(o.MaxPendingInput, 1<<20)
	if len(o.RetryDelays) == 0 {
		o.RetryDelays = []time.Duration{5 * time.Second, 10 * time.Second, 20 * time.Second, 30 * time.Second}
	}
	if o.Logf == nil {
		o.Logf = func(string, ...any) {}
	}
	if o.Now == nil {
		o.Now = time.Now
	}
}

func cmpOr[T int | time.Duration](value, fallback T) T {
	if value > 0 {
		return value
	}
	return fallback
}

// States of a tab.
const (
	Connecting = "connecting"
	Connected  = "connected"
	Closed     = "closed"
	Failed     = "failed"
)

// Session is one tab.
type Session struct {
	id   string
	spec Spec
	opt  Options

	mu         sync.Mutex
	credit     *sync.Cond // the reader waits here for the page to draw
	state      string
	reason     Reason
	words      string
	epoch      uint32
	conn       *connection
	ring       ring
	drawn      uint64 // the page drew the stream up to here
	size       Size
	viewOnly   bool
	written    map[uint32]uint32 // epoch -> last input seq written to the device
	acks       map[uint32]uint32 // ACKs not yet sent to the page
	refusals   [][]byte          // REFUSED frames not yet sent
	sink       *Attachment
	version    uint64      // grows with every state change the page must see
	asked      uint32      // questions put so far; the next one's id
	retries    int         // automatic reconnects since the last connection worked
	retryTimer *time.Timer // the waiting automatic reconnect, or nil
	retryGen   uint64      // grows when a countdown starts or stops
	retryAt    time.Time
	waitCancel context.CancelFunc // ends the wait for an unplugged device, or nil
	waitGen    uint64             // grows when a wait starts or stops
	closed     bool
	work       sync.WaitGroup
}

// New makes a tab in state Closed; Connect starts its first connection.
func New(id string, spec Spec, options Options) *Session {
	options.defaults()
	s := &Session{id: id, spec: spec, opt: options, state: Closed, ring: newRing(options.RingBytes),
		size: Size{Cols: 80, Rows: 24}, written: map[uint32]uint32{}, acks: map[uint32]uint32{}}
	s.credit = sync.NewCond(&s.mu)
	return s
}

// ID is the tab id.
func (s *Session) ID() string { return s.id }

// Info is the tab as the page and the tab list see it.
type Info struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Protocol string    `json:"protocol"`
	Address  string    `json:"address"`
	State    string    `json:"state"`
	Reason   string    `json:"reason"`
	Words    string    `json:"words"`
	Epoch    uint32    `json:"epoch"`
	Seq      uint32    `json:"seq"` // the last input seq of this epoch taken or refused: a new page continues after it
	ViewOnly bool      `json:"view_only"`
	Attached bool      `json:"attached"`
	Ask      *Question `json:"ask,omitempty"`      // open question while connecting
	Detail   Detail    `json:"detail"`             // the link once connected (SSH server and cipher)
	RetryAt  int64     `json:"retry_at,omitempty"` // Unix ms of the waiting automatic reconnect
}

// Info is the tab now.
func (s *Session) Info() Info {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.infoLocked()
}

func (s *Session) infoLocked() Info {
	var seq uint32
	var detail Detail
	if s.conn != nil && s.conn.epoch == s.epoch {
		seq, detail = s.conn.consumed, s.conn.detail
	}
	return Info{ID: s.id, Name: s.spec.Name, Protocol: s.spec.Protocol, Address: s.spec.Address, State: s.state,
		Reason: string(s.reason), Words: s.words, Epoch: s.epoch, Seq: seq, ViewOnly: s.viewOnly, Attached: s.sink != nil,
		Ask: s.questionLocked(), Detail: detail, RetryAt: unixMilli(s.retryAt)}
}

func (s *Session) stateFrameLocked() []byte {
	document, _ := json.Marshal(s.infoLocked())
	return document
}

func (s *Session) setStateLocked(state string, reason Reason, words string) {
	s.state, s.reason, s.words = state, reason, words
	s.version++
	s.wakeLocked()
}

// SetViewOnly switches view only: while on, no byte is sent (TERM-36).
func (s *Session) SetViewOnly(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.viewOnly != on {
		s.viewOnly = on
		s.version++
		s.wakeLocked()
	}
}

func (s *Session) logf(format string, args ...any) {
	s.opt.Logf("terminal %s: "+format, append([]any{s.id}, args...)...)
}

// recoverInto ends connection c as Failed (internal) when the calling goroutine panics. Locks
// are always released by defer, so the session is usable afterwards.
func (s *Session) recoverInto(c *connection, where string) {
	if recovered := recover(); recovered != nil {
		text := fmt.Sprint(recovered)
		if len(text) > 160 {
			text = text[:160]
		}
		s.logf("internal error in the %s %s (session ended; the engine keeps running): %s", s.spec.Protocol, where, text)
		s.end(c, &EndError{Reason: Internal})
	}
}

// Close ends the tab for good: the connection is closed, the page detached, and Close waits
// up to wait for the tab's goroutines. It reports whether they all ended.
func (s *Session) Close(wait time.Duration) bool {
	s.mu.Lock()
	s.closed = true
	s.stopRetryLocked()
	s.stopWaitLocked()
	c, sink := s.conn, s.sink
	s.mu.Unlock()
	if c != nil {
		s.end(c, &EndError{Reason: User})
	}
	if sink != nil {
		s.Detach(sink, "tab closed")
	}
	done := make(chan struct{})
	go func() {
		s.work.Wait()
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-time.After(wait):
		return false
	}
}
