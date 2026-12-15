package app

import "time"

// resumeWait bounds how long Close waits for a gateway resume that is still starting.
const resumeWait = 15 * time.Second

// Close stops the engine after the HTTP server stopped, in the order that keeps every
// consumer ahead of what it consumes: background loops, the push stream, gateway and master (their
// auto-start choice is kept, as when Python's process ended), live acquisition, the
// coordinator (Stop, then its own goroutines), Explorer and Find IEDs, the command client
// and the XSD helper, and last the project service (final snapshot, journal removed). The
// caller releases the data-folder lease afterwards. Close is safe to call twice.
func (e *Engine) Close() error {
	var err error
	e.closeOnce.Do(func() {
		if e.cancel != nil {
			e.cancel()
		}
		if e.resumed != nil && e.App != nil {
			select {
			case <-e.resumed:
			case <-time.After(resumeWait):
				e.options.Logf("Gateway resume did not finish within %s; stopping anyway", resumeWait)
			}
		}
		if e.Push != nil {
			e.Push.Close() // no topic build or ProjectChanged call into a stopping service
		}
		if e.Terminal != nil {
			e.Terminal.Shutdown(2 * time.Second) // each tab closes its connection and its page
		}
		if e.Gateway != nil {
			_, _ = e.Gateway.Stop(false)
		}
		if e.Master != nil {
			_, _ = e.Master.Disconnect(false)
		}
		if e.SNMP != nil {
			e.SNMP.Close() // devices and the trap receiver keep their auto-start choice
		}
		if e.Live != nil {
			e.Live.Stop()
			e.Live.Engine.Discard()
		}
		if e.Runtime != nil {
			e.Runtime.Close()
		}
		e.labEndSession() // the addresses kept for the session come off too (ADR-0141)
		if e.Explorer != nil {
			e.Explorer.Close()
		}
		if e.Scanner != nil {
			e.Scanner.Stop()
		}
		if e.Control != nil {
			e.Control.Close()
		}
		e.closeValidator()
		if e.Recovery != nil {
			e.Recovery.Wait(-1) // a restore still running must not race the final snapshot
		}
		if e.Projects != nil {
			err = e.Projects.Close()
		}
	})
	return err
}

func (e *Engine) closeValidator() {
	if e.validator != nil {
		e.validator.Close()
	}
}
