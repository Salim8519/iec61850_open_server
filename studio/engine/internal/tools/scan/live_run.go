package scan

import (
	"sort"
	"sync"
	"time"

	"studio-engine/internal/pyjson"
	"studio-engine/internal/tools/pytext"
	"studio-engine/internal/tools/worker"
)

// Probing of the Automatic and Specific range modes (change 0246). More probes are in flight at
// once than in the classic scan, with the same wait per address, so nothing is missed that the
// classic scan finds; a probe only waits on the network, so this costs no CPU. The classic scan
// (Python parity) keeps run.
const (
	LiveParallel = 256
	// progressEvery limits progress pushes to the page; a found device is pushed at once.
	progressEvery = 250 * time.Millisecond
)

// runLive probes the targets in order with LiveParallel workers. A device is listed the moment it
// answers (kept in address order) and is asked who it is straight away, while the sweep goes on.
func (s *Service) runLive(targets []target, port int64, portValue any, stop, done chan struct{}) {
	defer close(done)
	defer s.changed()
	asks := make(chan target, len(targets))
	asked := make(chan struct{})
	go s.identifyLive(asks, portValue, stop, asked)
	defer func() {
		if failure := recover(); failure != nil {
			s.mu.Lock()
			s.state.Set("state", "failed").Set("message", "The scan stopped: "+pytext.Str(failure))
			s.mu.Unlock()
		}
	}()
	jobs := make(chan target)
	var workers sync.WaitGroup
	var pushed time.Time
	var pushMu sync.Mutex
	for worker := 0; worker < LiveParallel && worker < len(targets); worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for item := range jobs {
				result := probeResult{}
				if !stopped(stop) {
					if item.local != "" {
						result.ms, result.open = s.probeFrom(item.local, item.host, port)
					} else {
						result.ms, result.open = s.probe(item.host, port)
					}
				}
				s.recordLive(item, result, portValue)
				if result.open {
					asks <- item
				}
				pushMu.Lock()
				due := result.open || time.Since(pushed) >= progressEvery
				if due {
					pushed = time.Now()
				}
				pushMu.Unlock()
				if due {
					s.changed()
				}
			}
		}()
	}
	for _, item := range targets {
		jobs <- item
	}
	close(jobs)
	workers.Wait()
	s.mu.Lock()
	waiting := 0
	for _, entry := range s.found {
		if value, _ := entry.Get("identified"); value == nil {
			waiting++
		}
	}
	if waiting > 0 && !stopped(stop) {
		s.state.Set("message", "Asking "+countText(waiting)+" device(s) who they are")
	}
	s.mu.Unlock()
	s.changed()
	close(asks)
	<-asked
	s.finish(stop)
}

// recordLive counts one probe and lists an answering device in address order.
func (s *Service) recordLive(item target, result probeResult, portValue any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	probed, _ := s.state.Get("probed")
	s.state.Set("probed", probed.(int64)+1)
	s.countProbe(item.group, result.open)
	if !result.open {
		return
	}
	entry := pyjson.NewObject().Set("ip", item.host).Set("port", portValue).
		Set("tcp_ms", result.ms).Set("identified", nil).Set("vendor", "").Set("model", "").
		Set("revision", "").Set("devices", []any{}).Set("reason", "Identifying\xe2\x80\xa6")
	address, _ := parseAddress(item.host)
	at := sort.Search(len(s.found), func(index int) bool {
		ip, _ := s.found[index].Get("ip")
		other, _ := parseAddress(pytext.Str(ip))
		return other > address
	})
	s.found = append(s.found, nil)
	copy(s.found[at+1:], s.found[at:])
	s.found[at] = s.placed(entry, item)
}

// identifyLive asks each answering device who it is as it arrives, through one studio_live that
// is started only when the first device answers. Without studio_live each device says why.
func (s *Service) identifyLive(asks chan target, port any, stop, asked chan struct{}) {
	defer close(asked)
	var process worker.Process
	var spawnErr error
	defer func() {
		if process != nil {
			process.Close()
		}
	}()
	for item := range asks {
		if stopped(stop) {
			continue
		}
		if process == nil && spawnErr == nil {
			process, spawnErr = s.spawn(s.executable, nil)
		}
		if spawnErr != nil {
			s.update(item.host, pyjson.NewObject().Set("identified", false).Set("reason", spawnErr.Error()))
			continue
		}
		fields := pyjson.NewObject().Set("ip", item.host).Set("port", port).Set("timeout_ms", int64(3000))
		if item.local != "" {
			fields.Set("local", item.local)
		}
		reply, err := process.Request("identify", identifyWait, fields)
		answer, _ := reply.(*pyjson.Object)
		if err != nil {
			answer = pyjson.NewObject().Set("identified", false).Set("reason", err.Error())
		} else if answer == nil {
			answer = pyjson.NewObject()
		}
		s.update(item.host, answer)
	}
}
