package scan

import "strings"

// Neighbours reads the addresses Windows has recently reached on this PC's networks (its ARP
// table), fresh at every scan; nil when it cannot be read. A test may replace it.
var Neighbours = readNeighbours

// neighboursFirst moves the targets Windows already knows as neighbours to the front, keeping
// the order within both parts (change 0246): devices that are surely there answer first. Only
// the order changes; every target is still probed with the same wait.
func neighboursFirst(targets []target, known map[string]bool) []target {
	if len(known) == 0 {
		return targets
	}
	ordered := make([]target, 0, len(targets))
	for pass := 0; pass < 2; pass++ {
		for _, item := range targets {
			if known[item.host] == (pass == 0) {
				ordered = append(ordered, item)
			}
		}
	}
	return ordered
}

// firstHosts are the addresses probed before the rest (change 0246): the simulated IEDs on this
// PC (This PC and the ScadaBench Lab card answer at once) and Windows' known neighbours.
func firstHosts(groups []Group, neighbours map[string]bool) map[string]bool {
	known := map[string]bool{}
	for host := range neighbours {
		known[host] = true
	}
	for _, group := range groups {
		if group.Key == ThisPC || strings.HasSuffix(group.Key, "|lab") {
			for _, host := range group.Hosts {
				known[host] = true
			}
		}
	}
	return known
}
