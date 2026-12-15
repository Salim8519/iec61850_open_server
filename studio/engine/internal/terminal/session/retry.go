package session

import "time"

// MaxRetries is how many automatic reconnects follow one lost connection before the tab stays
// closed (about 15 minutes at the usual delays).
const MaxRetries = 30

// retryable reports whether an end may be followed by an automatic reconnect: a lost link, or
// a failed automatic attempt. Never after the user's Disconnect, the device closing the
// session, a refused sign-in or a changed host key (TERM-24).
func retryable(reason Reason, auto bool) bool {
	switch reason {
	case KeepaliveLost, NetLost, ResumeFromSleep:
		return true
	case ConnectTimeout, Refused, Unreachable, ConnectFailed:
		return auto
	}
	return false
}

// scheduleRetryLocked starts the countdown to an automatic reconnect when the session has one.
func (s *Session) scheduleRetryLocked(c *connection, reason Reason) {
	if !s.spec.AutoReconnect || s.closed || !retryable(reason, c.auto) || s.retries >= MaxRetries {
		return
	}
	delay := s.opt.RetryDelays[min(s.retries, len(s.opt.RetryDelays)-1)]
	s.retries++
	s.retryAt = s.opt.Now().Add(delay)
	s.retryGen++
	generation := s.retryGen
	s.retryTimer = time.AfterFunc(delay, func() { s.retryNow(generation) })
	s.logf("reconnecting by itself in %s (try %d)", seconds(delay), s.retries)
}

func (s *Session) retryNow(generation uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.retryGen != generation || s.retryTimer == nil || s.closed {
		return // stopped, or replaced by the user's own Connect
	}
	s.retryTimer, s.retryAt = nil, time.Time{}
	_, _ = s.connectLocked(true)
}

func (s *Session) stopRetryLocked() {
	if s.retryTimer != nil {
		s.retryTimer.Stop()
	}
	s.retryGen++ // a timer already firing finds it stale
	s.retryTimer, s.retryAt = nil, time.Time{}
}

func unixMilli(at time.Time) int64 {
	if at.IsZero() {
		return 0
	}
	return at.UnixMilli()
}
