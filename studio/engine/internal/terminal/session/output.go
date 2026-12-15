package session

// readBuffer is the most one read takes from a transport.
const readBuffer = 32 << 10

// readLoop moves device output into the ring. A pausable transport is not read while the
// page has a full window undrawn, so the device waits and no byte is lost; an unpausable one
// (serial) keeps being read and the page is told what it missed (TERM-51).
func (s *Session) readLoop(c *connection) {
	defer s.work.Done()
	defer s.recoverInto(c, "reader")
	_, unpausable := c.transport.(Unpausable)
	buffer := make([]byte, readBuffer)
	for {
		if !unpausable && !s.waitForCredit(c) {
			return
		}
		n, err := c.transport.Read(buffer)
		if n > 0 {
			s.output(s.spec.Keys.Output(buffer[:n]))
		}
		if err != nil {
			s.end(c, endOf(err))
			return
		}
	}
}

// waitForCredit blocks while the page has a full window not yet drawn; false once c ended.
func (s *Session) waitForCredit(c *connection) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for !c.ended && s.ring.end-s.drawn >= uint64(s.opt.Window) {
		s.credit.Wait()
	}
	return !c.ended
}

func (s *Session) output(shown []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ring.append(shown)
	if s.drawn < s.ring.start {
		s.drawn = s.ring.start // bytes gone from the ring can never be drawn
	}
	s.wakeLocked()
}

// Flow is the page's FLOW frame: it drew the stream up to drawn, which frees credit.
func (s *Session) Flow(a *Attachment, drawn uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sink != a {
		return ErrDetached
	}
	drawn = min(drawn, a.sent)
	if drawn > s.drawn {
		s.drawn = drawn
		s.credit.Broadcast()
		s.wakeLocked()
	}
	return nil
}
