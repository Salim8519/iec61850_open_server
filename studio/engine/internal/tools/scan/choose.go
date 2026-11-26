package scan

// TypedChoice is the Network list's "Type addresses" entry, remembered like a network key.
const TypedChoice = "range"

// Lookup finds a network by its key.
func Lookup(networks []Network, key string) (Network, bool) {
	for _, network := range networks {
		if network.Key == key {
			return network, true
		}
	}
	return Network{}, false
}

// Choose is the network selected when Find IEDs opens (change 0248): the remembered one while it
// is still listed (or "Type addresses"), else the ScadaBench Lab while IEDs run on it, else the
// first connected Ethernet card, then Wi-Fi, then This PC. Nothing is scanned until Search.
func Choose(networks []Network, remembered string) string {
	if remembered == TypedChoice {
		return TypedChoice
	}
	if _, listed := Lookup(networks, remembered); listed && remembered != "" {
		return remembered
	}
	for _, kind := range []string{LabKind, "ethernet", "wifi", "this_pc"} {
		for _, network := range networks {
			if network.Kind == kind && network.State == NetworkScan {
				return network.Key
			}
		}
	}
	return ThisPC
}
