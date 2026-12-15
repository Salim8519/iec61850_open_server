package session

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// connection is one epoch: from Connect until it ends. Input carries its epoch, so nothing
// typed for one connection can reach another (TERM-31).
type connection struct {
	epoch     uint32
	transport Transport // nil while connecting
	cancel    context.CancelFunc
	ended     bool
	done      chan struct{} // closed when ended
	wake      chan struct{} // the writer has queued input
	queue     []inputJob
	pending   int               // bytes in queue
	consumed  uint32            // highest seq taken (queued, written or refused)
	refused   map[uint32]string // seqs of this epoch refused, by reason
	timer     *time.Timer       // the connect limit; paused while a question is open
	question  *Question         // open question, or nil
	reply     chan Answer
	detail    Detail // what the transport says about the link once connected
	auto      bool   // started by an automatic reconnect
}

type inputJob struct {
	seq  uint32
	data []byte
}

// ErrClosed is returned for a tab that was closed for good.
var ErrClosed = errors.New("terminal tab is closed")

// Connect starts a new connection with a new epoch. While connecting or connected it does
// nothing; it never reconnects by itself (TERM-24). It returns the current epoch.
func (s *Session) Connect() (uint32, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopRetryLocked()
	s.stopWaitLocked()
	s.retries = 0
	return s.connectLocked(false)
}

// connectLocked starts a connection; auto marks an automatic reconnect (TERM-24).
func (s *Session) connectLocked(auto bool) (uint32, error) {
	if s.closed {
		return 0, ErrClosed
	}
	if s.state == Connecting || s.state == Connected {
		return s.epoch, nil
	}
	s.epoch++
	ctx, cancel := context.WithCancelCause(context.Background())
	c := &connection{epoch: s.epoch, cancel: func() { cancel(context.Canceled) }, done: make(chan struct{}),
		wake: make(chan struct{}, 1), refused: map[uint32]string{}, auto: auto}
	c.timer = time.AfterFunc(s.opt.ConnectTimeout, func() { cancel(context.DeadlineExceeded) })
	s.conn = c
	s.setStateLocked(Connecting, "", "")
	s.logf("connecting %s %s (connection %d)", s.spec.Protocol, logAddress(s.spec.Address), c.epoch)
	s.work.Add(1)
	go s.dial(ctx, c, s.size)
	return s.epoch, nil
}

// Disconnect ends the current connection as the user's choice, and stops a waiting automatic
// reconnect or a wait for an unplugged device.
func (s *Session) Disconnect() {
	s.mu.Lock()
	c := s.conn
	if s.retryTimer != nil {
		s.stopRetryLocked()
		s.version++
		s.wakeLocked()
	}
	if s.stopWaitLocked() && s.state == Waiting {
		s.setStateLocked(Closed, User, Words(User, s.spec.Address, ""))
	}
	s.mu.Unlock()
	if c != nil {
		s.end(c, &EndError{Reason: User})
	}
}

func (s *Session) dial(ctx context.Context, c *connection, size Size) {
	defer s.work.Done()
	defer s.recoverInto(c, "connect")
	transport, err := s.spec.Dial(ctx, size, connectionAsker{s: s, c: c})
	if err == nil && transport == nil {
		err = errors.New("no connection")
	}
	if err != nil {
		s.end(c, dialEnd(ctx, err, seconds(s.opt.ConnectTimeout)))
		c.cancel()
		return
	}
	c.timer.Stop()
	c.cancel() // the timeout covers connecting only
	s.mu.Lock()
	defer s.mu.Unlock()
	if c.ended {
		_ = transport.Close() // disconnected or closed while connecting
		return
	}
	c.transport = transport
	if describer, ok := transport.(Describer); ok {
		c.detail = describer.Describe()
	}
	s.retries = 0
	s.setStateLocked(Connected, "", "")
	s.logf("connected (connection %d)", c.epoch)
	s.work.Add(2)
	go s.readLoop(c)
	go s.writeLoop(c)
}

// logAddress is the address without a user name ("admin@10.0.0.2:22" logs "10.0.0.2:22").
func logAddress(address string) string {
	if at := strings.LastIndex(address, "@"); at >= 0 {
		return address[at+1:]
	}
	return address
}

// seconds words a duration as "10 s" (or "50 ms" below a second).
func seconds(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%d ms", d.Milliseconds())
	}
	return fmt.Sprintf("%d s", int(d.Round(time.Second)/time.Second))
}

// end finishes connection c once: input still queued is refused (never sent later), the
// transport is closed, and the tab shows the reason, unless a newer connection replaced c.
func (s *Session) end(c *connection, why *EndError) {
	s.mu.Lock()
	if c.ended {
		s.mu.Unlock()
		return
	}
	c.ended = true
	c.timer.Stop()
	c.cancel()
	for _, job := range c.queue {
		s.refuseLocked(c, job.seq, "not_sent")
	}
	c.queue, c.pending = nil, 0
	close(c.done)
	s.credit.Broadcast()
	transport := c.transport
	if s.conn == c && !s.waitLocked(why) {
		state := Closed
		if failed(why.Reason) {
			state = Failed
		}
		s.setStateLocked(state, why.Reason, Words(why.Reason, s.spec.Address, why.Detail))
		s.scheduleRetryLocked(c, why.Reason)
	}
	s.logf("connection %d ended: %s", c.epoch, why.Reason)
	s.mu.Unlock()
	if transport != nil {
		_ = transport.Close()
	}
}

// Resize records the window size and passes it to the open connection.
func (s *Session) Resize(cols, rows int) error {
	s.mu.Lock()
	s.size = Size{Cols: cols, Rows: rows}
	var transport Transport
	if s.conn != nil && !s.conn.ended {
		transport = s.conn.transport
	}
	s.mu.Unlock()
	if transport == nil {
		return nil
	}
	return transport.Resize(cols, rows)
}

// Break sends a break on transports that have one.
func (s *Session) Break() error {
	s.mu.Lock()
	var transport Transport
	if s.conn != nil && !s.conn.ended && !s.viewOnly {
		transport = s.conn.transport
	}
	s.mu.Unlock()
	if breaker, ok := transport.(Breaker); ok {
		return breaker.Break()
	}
	return nil
}
