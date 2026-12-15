package session

import (
	"errors"

	"studio-engine/internal/terminal/keys"
	"studio-engine/internal/terminal/wire"
)

// Page protocol errors: the page's socket is closed; nothing is written out of order.
var (
	ErrOutOfOrder   = errors.New("terminal input arrived out of order")
	ErrTooMuchInput = errors.New("terminal input is waiting beyond the limit")
	ErrDetached     = errors.New("terminal page is no longer attached")
)

// Refusal reasons sent in REFUSED frames.
const (
	refusedOld        = "old_connection"
	refusedNotConnect = "not_connected"
	refusedViewOnly   = "view_only"
	refusedNotSent    = "not_sent"
)

// keptEpochs bounds the per-epoch record of written input.
const keptEpochs = 16

// Input takes one INPUT frame from the attached page. Each seq of an epoch is written to the
// device at most once and in order; a resend is acknowledged again, never written again
// (TERM-30). Input for another epoch, or while not connected or view only, is refused and
// dropped: nothing waits for a later connection (TERM-31, TERM-36).
func (s *Session) Input(a *Attachment, epoch, seq uint32, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sink != a {
		return ErrDetached
	}
	if last, known := s.written[epoch]; known && seq <= last {
		s.acks[epoch] = last
		s.wakeLocked()
		return nil
	}
	c := s.conn
	if c == nil || c.epoch != epoch {
		s.refusals = append(s.refusals, wire.Refused(epoch, seq, refusedOld))
		s.wakeLocked()
		return nil
	}
	if seq <= c.consumed {
		if reason, refused := c.refused[seq]; refused {
			s.refusals = append(s.refusals, wire.Refused(epoch, seq, reason))
			s.wakeLocked()
		}
		return nil // queued: its ACK follows the write
	}
	if seq != c.consumed+1 {
		return ErrOutOfOrder
	}
	switch {
	case c.ended || s.state != Connected:
		s.refuseLocked(c, seq, refusedNotConnect)
	case s.viewOnly:
		s.refuseLocked(c, seq, refusedViewOnly)
	case c.pending+len(data) > s.opt.MaxPendingInput:
		return ErrTooMuchInput
	default:
		c.consumed = seq
		c.queue = append(c.queue, inputJob{seq: seq, data: data})
		c.pending += len(data)
		select {
		case c.wake <- struct{}{}:
		default:
		}
	}
	return nil
}

// refuseLocked records seq of c as not sent and tells the page.
func (s *Session) refuseLocked(c *connection, seq uint32, reason string) {
	c.consumed = max(c.consumed, seq)
	if len(c.refused) < 4096 {
		c.refused[seq] = reason
	}
	if s.sink != nil && len(s.refusals) < 4096 {
		s.refusals = append(s.refusals, wire.Refused(c.epoch, seq, reason))
		s.wakeLocked()
	}
}

// writeLoop writes queued input one frame at a time, in order, on its own goroutine, so a
// device that stops reading never blocks the page's FLOW frames.
func (s *Session) writeLoop(c *connection) {
	defer s.work.Done()
	defer s.recoverInto(c, "writer")
	for {
		job, ok := s.nextInput(c)
		if !ok {
			return
		}
		if _, err := c.transport.Write(s.spec.Keys.Input(job.data)); err != nil {
			s.mu.Lock()
			s.refuseLocked(c, job.seq, refusedNotSent)
			s.mu.Unlock()
			s.end(c, endOf(err))
			return
		}
		s.wrote(c, job)
	}
}

func (s *Session) nextInput(c *connection) (inputJob, bool) {
	for {
		s.mu.Lock()
		if c.ended {
			s.mu.Unlock()
			return inputJob{}, false
		}
		if len(c.queue) > 0 {
			job := c.queue[0]
			c.queue = c.queue[1:]
			c.pending -= len(job.data)
			s.mu.Unlock()
			return job, true
		}
		s.mu.Unlock()
		select {
		case <-c.wake:
		case <-c.done:
		}
	}
}

// wrote records job as written, acknowledges it and shows local echo.
func (s *Session) wrote(c *connection, job inputJob) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.written[c.epoch] = job.seq
	if len(s.written) > keptEpochs {
		for epoch := range s.written {
			if epoch+keptEpochs <= c.epoch {
				delete(s.written, epoch)
			}
		}
	}
	s.acks[c.epoch] = job.seq
	if s.localEcho(c) {
		s.ring.append(keys.EchoOf(job.data))
	}
	s.wakeLocked()
}

// localEcho says whether typed text is shown by ScadaBench: as the session's setting, or
// while the device does not echo when the setting follows the device.
func (s *Session) localEcho(c *connection) bool {
	if device, ok := c.transport.(DeviceEcho); ok && s.spec.EchoFollowsDevice {
		return !device.DeviceEchoes()
	}
	return s.spec.Keys.Echo
}
