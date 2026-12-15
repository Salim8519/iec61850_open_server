package session

import (
	"time"

	"studio-engine/internal/terminal/wire"
)

// Sink is the page's socket. Send writes one binary frame (bounded by its own timeout);
// Close ends the socket with a reason the page shows and must be safe to call twice.
type Sink interface {
	Send(frame []byte) error
	Close(reason string)
}

// Attachment is one page attached to the tab. At most one is attached at a time.
type Attachment struct {
	sink      Sink
	sent      uint64 // output sent up to here
	stateSent uint64 // version of the last STATE frame sent
	skipped   uint64 // SKIPPED count still to send
	lastFlush time.Time
	notify    chan struct{}
	stop      chan struct{}
	gone      bool
}

// Attach makes sink the tab's page, resuming the output stream at offset after: the page
// receives what the ring still holds from there, and SKIPPED first for what it no longer
// holds (TERM-20). An earlier page is closed with "opened elsewhere".
func (s *Session) Attach(sink Sink, after uint64) (*Attachment, error) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil, ErrClosed
	}
	a := &Attachment{sink: sink, notify: make(chan struct{}, 1), stop: make(chan struct{})}
	from := min(after, s.ring.end)
	if from < s.ring.start {
		a.skipped, from = s.ring.start-from, s.ring.start
	}
	a.sent, s.drawn = from, from
	s.credit.Broadcast()
	old := s.sink
	if old != nil {
		old.gone = true
		close(old.stop)
	}
	s.sink, s.refusals = a, nil
	s.version++
	s.work.Add(1)
	go s.sendLoop(a)
	s.mu.Unlock()
	if old != nil {
		old.sink.Close("opened elsewhere")
	}
	return a, nil
}

// Detach ends page a; the connection to the device stays as it is.
func (s *Session) Detach(a *Attachment, reason string) {
	s.mu.Lock()
	if !a.gone {
		a.gone = true
		close(a.stop)
	}
	if s.sink == a {
		s.sink, s.refusals = nil, nil
		s.version++
	}
	s.mu.Unlock()
	a.sink.Close(reason)
}

// Current reports whether a is the attached page.
func (s *Session) Current(a *Attachment) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sink == a
}

// Control runs a CONTROL frame from page a.
func (s *Session) Control(a *Attachment, control wire.Control) error {
	if !s.Current(a) {
		return ErrDetached
	}
	switch control.Op {
	case "disconnect":
		s.Disconnect()
	case "reconnect":
		_, err := s.Connect()
		return err
	case "view_only":
		s.SetViewOnly(control.On)
	case "break":
		return s.Break()
	case "answer":
		s.answer(control.ID, Answer{Choice: control.Choice, Answers: control.Answers, Remember: control.Remember})
	}
	return nil
}

func (s *Session) wakeLocked() {
	if s.sink == nil {
		return
	}
	select {
	case s.sink.notify <- struct{}{}:
	default:
	}
}

// sendLoop is the only writer of page a's socket, so frames keep their order.
func (s *Session) sendLoop(a *Attachment) {
	defer s.work.Done()
	defer func() {
		if recover() != nil {
			s.Detach(a, "terminal error")
		}
	}()
	for {
		frames, wait, stop := s.collect(a)
		if stop {
			return
		}
		for _, frame := range frames {
			if a.sink.Send(frame) != nil {
				s.Detach(a, "")
				return
			}
		}
		if len(frames) == 0 && !a.idle(wait) {
			return
		}
	}
}

func (a *Attachment) idle(wait time.Duration) bool {
	var fire <-chan time.Time
	if wait > 0 {
		timer := time.NewTimer(wait)
		defer timer.Stop()
		fire = timer.C
	}
	select {
	case <-a.notify:
	case <-fire:
	case <-a.stop:
		return false
	}
	return true
}

// collect takes what page a should receive now. Output goes at once after a quiet spell and
// at most every FlushEvery while busy (or when FlushBytes are waiting), and only within the
// credit window; when the window is full the next FLOW wakes the sender (TERM-50, TERM-51).
// A state change first sends the output before it, so "closed by the device" follows the
// device's last words on the page.
func (s *Session) collect(a *Attachment) (frames [][]byte, wait time.Duration, stop bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if a.gone {
		return nil, 0, true
	}
	if a.sent < s.ring.start {
		a.skipped += s.ring.start - a.sent
		a.sent = s.ring.start
	}
	if a.skipped > 0 {
		frames = append(frames, wire.Skipped(a.skipped))
		a.skipped = 0
	}
	for epoch, seq := range s.acks {
		frames = append(frames, wire.Ack(epoch, seq))
	}
	clear(s.acks)
	frames, s.refusals = append(frames, s.refusals...), nil
	changed := a.stateSent != s.version
	frames, wait = s.outputLocked(a, frames, changed)
	if changed {
		frames = append(frames, wire.State(s.stateFrameLocked()))
		a.stateSent = s.version
	}
	return frames, wait, false
}

// outputLocked adds the output page a may have now; now skips the flush timer.
func (s *Session) outputLocked(a *Attachment, frames [][]byte, now bool) ([][]byte, time.Duration) {
	available := int(s.ring.end - a.sent)
	room := s.opt.Window
	if s.drawn < a.sent {
		room -= int(a.sent - s.drawn)
	}
	if available == 0 || room <= 0 {
		return frames, 0
	}
	at := s.opt.Now()
	if quiet := at.Sub(a.lastFlush); !now && available < s.opt.FlushBytes && quiet < s.opt.FlushEvery {
		return frames, s.opt.FlushEvery - quiet
	}
	for available > 0 && room > 0 {
		chunk := s.ring.read(a.sent, min(s.opt.FlushBytes, room, available))
		frames = append(frames, wire.Output(a.sent, chunk))
		a.sent += uint64(len(chunk))
		available -= len(chunk)
		room -= len(chunk)
	}
	a.lastFlush = at
	return frames, 0
}
