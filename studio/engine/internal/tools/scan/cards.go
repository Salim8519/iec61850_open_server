package scan

import "strconv"

// Card is one network card as Find IEDs sees it (built from netcfg's adapter list by the app).
type Card struct {
	GUID, Name, Kind, Status string
	Addresses                []CardAddress
}

// CardAddress is one IPv4 address of a card and its prefix length.
type CardAddress struct {
	IP     string
	Prefix int
}

// Network states of the automatic plan (ADR-0152).
const (
	NetworkScan = "scan" // scanned by the automatic mode
	NetworkOff  = "off"  // a virtual or VPN card the user has not included
	NetworkDown = "down" // the card is not connected
)

// ThisPC is the key of the simulated IEDs on this PC (127.50.0.x).
const ThisPC = "this-pc"

// WidestPrefix is the widest network one scan covers: a /20 is 4096 addresses.
const WidestPrefix = 20

// automaticKinds are scanned by themselves; virtual, VPN and Bluetooth cards need Include. The
// ScadaBench Lab card is the app's own: its addresses are the simulated IEDs (change 0246).
var automaticKinds = map[string]bool{"ethernet": true, "wifi": true, LabKind: true}

// Network is one network Find IEDs may scan: the card, this PC's own address on it, the range
// (at most a /20 around the own address) and whether the automatic mode scans it.
type Network struct {
	Key, Card, CardName, Kind, Own, Range, State, Note string
	Count                                              int
	Optional                                           bool // a virtual/VPN card: scanned only when included
	first, last                                        uint32
	list                                               []uint32 // set: exactly these addresses (the Lab card)
}

// usableAddress keeps addresses a scan can use: valid IPv4, not link-local, not loopback.
func usableAddress(address CardAddress) (uint32, bool) {
	value, err := parseAddress(address.IP)
	if err != nil || address.Prefix < 1 || address.Prefix > 32 {
		return 0, false
	}
	if value>>16 == 169<<8|254 || value>>24 == 127 {
		return 0, false
	}
	return value, true
}

// Networks is the automatic plan: every network of every card, in the cards' order, then this
// PC. include names the virtual/VPN cards the user switched on. A network wider than a /20 is
// narrowed to the /20 around this PC's address, and the note says so.
func Networks(cards []Card, include map[string]bool) []Network {
	var result []Network
	for _, card := range cards {
		if card.Kind == LabKind {
			if lab, ok := labNetwork(card); ok {
				result = append(result, lab)
			}
			continue
		}
		seen := map[string]bool{}
		for _, address := range card.Addresses {
			own, ok := usableAddress(address)
			if !ok {
				continue
			}
			prefix := address.Prefix
			note := ""
			if prefix < WidestPrefix {
				note = "Only the /20 around this PC: the whole /" + strconv.Itoa(prefix) + " network is too big to scan"
				prefix = WidestPrefix
			}
			network := own & mask(prefix)
			first, last := network, network|^mask(prefix)
			if prefix < 31 {
				first, last = first+1, last-1
			}
			text := format(network) + "/" + strconv.Itoa(prefix)
			if seen[text] {
				continue
			}
			seen[text] = true
			item := Network{Key: card.GUID + "|" + text, Card: card.GUID, CardName: card.Name, Kind: card.Kind,
				Own: address.IP, Range: text, State: NetworkScan, Note: note, Optional: !automaticKinds[card.Kind],
				first: first, last: last}
			item.Count = int(last - first + 1) // this PC's own address too: an IED may listen on it
			switch {
			case card.Status != "Up":
				item.State, item.Note = NetworkDown, "Not connected: plug it in and it is scanned by itself"
			case !automaticKinds[card.Kind] && !include[card.GUID]:
				item.State, item.Note = NetworkOff, "Virtual or VPN card: switch Include on to scan it"
			}
			result = append(result, item)
		}
	}
	local, _ := parseAddress("127.50.0.0")
	return append(result, Network{Key: ThisPC, Card: ThisPC, CardName: "This PC: simulated IEDs", Kind: "this_pc",
		Range: "127.50.0.0/24", State: NetworkScan, Count: 254, first: local + 1, last: local + 254})
}

// Hosts lists a network's addresses to probe: the /24 around this PC first (nearby devices answer
// within seconds), then the rest in order. This PC's own address is probed too (change 0246): a
// simulated IED may listen on it, and a port nobody listens on answers at once.
func (n Network) Hosts() []string {
	if n.list != nil {
		hosts := make([]string, len(n.list))
		for index, address := range n.list {
			hosts[index] = format(address)
		}
		return hosts
	}
	own, _ := parseAddress(n.Own)
	near := own &^ 255
	inNear := func(address uint32) bool { return n.Own != "" && address&^255 == near }
	hosts := make([]string, 0, n.Count)
	for pass := 0; pass < 2; pass++ {
		for address := n.first; ; address++ {
			if inNear(address) == (pass == 0) {
				hosts = append(hosts, format(address))
			}
			if address == n.last {
				break
			}
		}
	}
	return hosts
}
