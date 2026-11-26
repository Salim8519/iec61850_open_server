package scan

import (
	"strconv"
	"strings"

	"studio-engine/internal/pyjson"
	"studio-engine/internal/tools/numlog"
	"studio-engine/internal/tools/pytext"
)

// target is one address to probe, the card address it goes out from ("" = Windows chooses) and
// the index of its network in s.groups (-1 for a classic scan).
type target struct {
	host, local string
	group       int
}

func classicTargets(hosts []string) []target {
	targets := make([]target, len(hosts))
	for index, host := range hosts {
		targets[index] = target{host: host, group: -1}
	}
	return targets
}

// run probes every host (64 at a time, results taken in address order like the
// ThreadPoolExecutor loop), then asks every open port who it is.
func (s *Service) run(hosts []target, port int64, portValue any, stop, done chan struct{}) {
	defer close(done)
	defer s.changed() // done, stopped or failed
	defer func() {
		if failure := recover(); failure != nil {
			s.mu.Lock()
			s.state.Set("state", "failed").Set("message", "The scan stopped: "+pytext.Str(failure))
			s.mu.Unlock()
		}
	}()
	// Parallel workers take the addresses in order (ADR-0152), so the /24 around this PC that an
	// automatic plan lists first really is probed first; results are still read in address order.
	results := make([]chan probeResult, len(hosts))
	for index := range results {
		results[index] = make(chan probeResult, 1)
	}
	jobs := make(chan int)
	for worker := 0; worker < Parallel && worker < len(hosts); worker++ {
		go func() {
			for index := range jobs {
				item := hosts[index]
				if stopped(stop) {
					results[index] <- probeResult{}
					continue
				}
				var ms float64
				var open bool
				if item.local != "" {
					ms, open = s.probeFrom(item.local, item.host, port)
				} else {
					ms, open = s.probe(item.host, port)
				}
				results[index] <- probeResult{ms, open}
			}
		}()
	}
	go func() {
		for index := range hosts {
			jobs <- index
		}
		close(jobs)
	}()
	var open []target
	for index, host := range hosts {
		result := <-results[index]
		s.mu.Lock()
		probed, _ := s.state.Get("probed")
		s.state.Set("probed", probed.(int64)+1)
		s.countProbe(host.group, result.open)
		if result.open {
			entry := pyjson.NewObject().Set("ip", host.host).Set("port", portValue).
				Set("tcp_ms", result.ms).Set("identified", nil).Set("vendor", "").Set("model", "").
				Set("revision", "").Set("devices", []any{}).Set("reason", "Identifying\xe2\x80\xa6")
			s.found = append(s.found, s.placed(entry, host))
		}
		s.mu.Unlock()
		s.changed() // probed and found
		if result.open {
			open = append(open, host)
		}
	}
	if !stopped(stop) && len(open) > 0 {
		s.identify(open, portValue, stop)
	}
	s.finish(stop)
}

type probeResult struct {
	ms   float64
	open bool
}

func (s *Service) identify(hosts []target, port any, stop chan struct{}) {
	s.mu.Lock()
	s.state.Set("message", "Asking "+strconv.Itoa(len(hosts))+" device(s) who they are")
	s.mu.Unlock()
	s.changed()
	process, err := s.spawn(s.executable, nil)
	if err != nil {
		panic(err.Error())
	}
	defer process.Close()
	for _, item := range hosts {
		if stopped(stop) {
			break
		}
		host := item.host
		fields := pyjson.NewObject().Set("ip", host).Set("port", port).Set("timeout_ms", int64(3000))
		if item.local != "" { // the card it was found on (change 0233's identify "local")
			fields.Set("local", item.local)
		}
		reply, err := process.Request("identify", identifyWait, fields)
		answer, _ := reply.(*pyjson.Object)
		if err != nil {
			answer = pyjson.NewObject().Set("identified", false).Set("reason", err.Error())
		} else if answer == nil {
			answer = pyjson.NewObject()
		}
		s.update(host, answer)
	}
}

func (s *Service) update(host string, answer *pyjson.Object) {
	defer s.changed()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, entry := range s.found {
		if ip, _ := entry.Get("ip"); ip != host {
			continue
		}
		for _, key := range []string{"identified", "vendor", "model", "revision", "devices", "connect_ms"} {
			if value, found := answer.Get(key); found {
				entry.Set(key, value)
			}
		}
		var notes []string
		for _, key := range []string{"reason", "identity_note", "devices_note"} {
			if value, _ := answer.Get(key); pytext.Truthy(value) {
				notes = append(notes, pytext.Str(value))
			}
		}
		entry.Set("reason", strings.Join(notes, "; "))
	}
}

func (s *Service) finish(stop chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	started, _ := s.state.Get("started")
	s.state.Set("seconds", round1(numlog.Now()-started.(float64)))
	named := 0
	for _, entry := range s.found {
		if value, _ := entry.Get("identified"); pytext.Truthy(value) {
			named++
		}
	}
	count := strconv.Itoa(len(s.found))
	if stopped(stop) {
		s.state.Set("state", "stopped").Set("message", "Stopped. "+count+" device(s) found so far.")
		return
	}
	message := "Done. No device answered on this port."
	if len(s.found) > 0 {
		port, _ := s.state.Get("port")
		message = "Done. " + count + " address(es) answer on port " + pytext.Str(port) + ", " +
			strconv.Itoa(named) + " identified as IEC 61850."
	}
	s.state.Set("state", "done").Set("message", message)
}
