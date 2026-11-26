package scan

import "strconv"

// LabKind is the ScadaBench Lab card (netcfg's adapter kind): the app's own card, holding one
// address per simulated IED on the lab network.
const LabKind = "virtual_lab"

// labNetwork is the Lab card as one automatic network (change 0246): exactly its addresses,
// because each one is a simulated IED's address. Windows lists them as /32s, so a per-network
// plan would have nothing to probe. Probes leave from whatever address Windows chooses.
func labNetwork(card Card) (Network, bool) {
	var list []uint32
	seen := map[uint32]bool{}
	for _, address := range card.Addresses {
		if value, ok := usableAddress(address); ok && !seen[value] {
			seen[value] = true
			list = append(list, value)
		}
	}
	if len(list) == 0 { // the station is stopped: listed, so the user sees why nothing is found
		return Network{Key: card.GUID + "|lab", Card: card.GUID, CardName: card.Name, Kind: card.Kind,
			State: NetworkEmpty, Note: "No IEDs running on the lab network: press Run"}, true
	}
	words := strconv.Itoa(len(list)) + " IEDs running"
	if len(list) == 1 {
		words = format(list[0])
	}
	item := Network{Key: card.GUID + "|lab", Card: card.GUID, CardName: card.Name, Kind: card.Kind, Range: words,
		State: NetworkScan, Count: len(list), list: list}
	if card.Status != "Up" {
		item.State, item.Note = NetworkDown, "Not connected: the lab network is set up when the IEDs run"
	}
	return item, true
}
