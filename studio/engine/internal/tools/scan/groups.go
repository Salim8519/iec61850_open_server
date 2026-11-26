package scan

import (
	"os"

	"studio-engine/internal/apperr"
	"studio-engine/internal/pyjson"
	"studio-engine/internal/tools/numlog"
	"studio-engine/internal/tools/pytext"
)

// Group is one network of a Go-only scan (ADR-0152): its card, the range shown, the card address
// probes go out from ("" = Windows chooses) and the addresses to probe.
type Group struct {
	Key, Card, CardName, Range, Local string
	Hosts                             []string
}

// GroupsOf turns the automatic plan into groups: the networks in state "scan", each probed from
// this PC's own address on it.
func GroupsOf(networks []Network) []Group {
	var groups []Group
	for _, network := range networks {
		if network.State == NetworkScan {
			groups = append(groups, Group{Key: network.Key, Card: network.Card, CardName: network.CardName,
				Range: network.Range, Local: network.Own, Hosts: network.Hosts()})
		}
	}
	return groups
}

// StartGroups starts a scan of whole networks ("auto") or of the Specific range ("range").
// newOnly keeps the last automatic results and scans only networks not in them (a card that was
// just plugged in); with nothing new it changes nothing. Status() answers the result.
func (s *Service) StartGroups(mode, label string, groups []Group, port any, newOnly bool) error {
	defer s.changed()
	if err := CheckPort(port); err != nil {
		return err
	}
	if _, err := os.Stat(s.executable); err != nil {
		return apperr.RuntimeError("The live client (studio_live.exe) is not built yet; rebuild the native programs")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running() {
		return apperr.ValueError("A scan is already running; stop it first")
	}
	keep := newOnly && s.mode == "auto" && s.groups != nil
	if keep {
		known := map[string]bool{}
		for _, group := range s.groups {
			key, _ := group.Get("key")
			known[pytext.Str(key)] = true
		}
		var fresh []Group
		for _, group := range groups {
			if !known[group.Key] {
				fresh = append(fresh, group)
			}
		}
		if len(fresh) == 0 {
			return nil // nothing new
		}
		groups = fresh
	} else {
		s.groups, s.found = []*pyjson.Object{}, nil
	}
	var targets []target
	for _, group := range groups {
		index := len(s.groups)
		s.groups = append(s.groups, pyjson.NewObject().Set("key", group.Key).Set("card", group.Card).
			Set("card_name", group.CardName).Set("range", group.Range).Set("local", group.Local).
			Set("total", int64(len(group.Hosts))).Set("probed", int64(0)).Set("found", int64(0)).Set("checked_at", nil))
		for _, host := range group.Hosts {
			targets = append(targets, target{host: host, local: group.Local, group: index})
		}
	}
	if len(targets) == 0 {
		return apperr.ValueError("Nothing to scan: no connected network card has an address")
	}
	stop, done := make(chan struct{}), make(chan struct{})
	s.stop, s.done, s.mode = stop, done, mode
	message := "Looking for IEDs on " + countText(len(targets)) + " address(es) in " + countText(len(groups)) + " network(s)"
	s.state = newState("scanning", label, port, len(targets), message, numlog.Now())
	number, _ := pytext.Int64(port)
	go s.runLive(neighboursFirst(targets, firstHosts(groups, Neighbours())), number, port, stop, done)
	return nil
}

// countProbe counts one probe of a group; needs s.mu.
func (s *Service) countProbe(group int, open bool) {
	if group < 0 || group >= len(s.groups) {
		return
	}
	entry := s.groups[group]
	probed, _ := entry.Get("probed")
	entry.Set("probed", probed.(int64)+1)
	if open {
		found, _ := entry.Get("found")
		entry.Set("found", found.(int64)+1)
	}
	if total, _ := entry.Get("total"); total == probed.(int64)+1 {
		entry.Set("checked_at", numlog.Now())
	}
}

// placed adds the card and network of a found device of a Go-only scan; needs s.mu.
func (s *Service) placed(entry *pyjson.Object, item target) *pyjson.Object {
	if item.group < 0 || item.group >= len(s.groups) {
		return entry
	}
	group := s.groups[item.group]
	for _, key := range []string{"key", "card_name", "range", "local"} {
		value, _ := group.Get(key)
		name := key
		if key == "key" {
			name = "group"
		}
		entry.Set(name, value)
	}
	return entry
}

// groupsCopy copies the groups for a status answer (nil for a classic scan); needs s.mu.
func (s *Service) groupsCopy() []any {
	if s.groups == nil {
		return nil
	}
	copied := make([]any, len(s.groups))
	for index, group := range s.groups {
		copied[index] = copyObject(group)
	}
	return copied
}
