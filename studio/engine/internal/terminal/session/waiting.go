package session

import (
	"context"
	"fmt"
)

// Waiting is the state of a tab whose device is unplugged and expected back: a serial adapter
// (TERM-25). Nothing typed is sent; Disconnect stops waiting; Connect tries at once.
const Waiting = "waiting"

// Waiter is how a session waits for its device to come back. Name is what the page shows
// ("COM3"); Wait returns nil once the same device is back, or ctx's error.
type Waiter interface {
	Name() string
	Wait(ctx context.Context) error
}

// waitLocked starts waiting after an end with PortGone when the session has a waiter, and
// reports whether it did. Coming back reconnects as an automatic attempt that sends nothing.
func (s *Session) waitLocked(why *EndError) bool {
	if s.spec.Waiter == nil || why.Reason != PortGone || s.closed {
		return false
	}
	s.stopWaitLocked()
	ctx, cancel := context.WithCancel(context.Background())
	s.waitCancel = cancel
	generation := s.waitGen
	detail := why.Detail
	if detail == "" {
		detail = "cable unplugged"
	}
	s.setStateLocked(Waiting, PortGone, "Waiting for "+s.spec.Waiter.Name()+" ("+detail+")")
	s.logf("waiting for %s to come back", s.spec.Waiter.Name())
	go s.waitForDevice(ctx, generation)
	return true
}

func (s *Session) waitForDevice(ctx context.Context, generation uint64) {
	err := s.waited(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.waitGen || s.closed {
		return // stopped, or replaced by the user's own Connect or Disconnect
	}
	s.waitCancel = nil
	if err != nil {
		s.setStateLocked(Failed, Internal, Words(Internal, s.spec.Address, ""))
		return
	}
	s.logf("%s is back: reconnecting", s.spec.Waiter.Name())
	_, _ = s.connectLocked(true)
}

// waited runs the waiter; a panic in it ends the wait as an internal error.
func (s *Session) waited(ctx context.Context) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			s.logf("internal error while waiting for the device (the engine keeps running): %.160s", fmt.Sprint(recovered))
			err = fmt.Errorf("waiter failed")
		}
	}()
	return s.spec.Waiter.Wait(ctx)
}

// stopWaitLocked ends a wait in progress and reports whether there was one.
func (s *Session) stopWaitLocked() bool {
	waiting := s.waitCancel != nil
	if waiting {
		s.waitCancel()
		s.waitCancel = nil
	}
	s.waitGen++ // a waiter already returning finds it stale
	return waiting
}
