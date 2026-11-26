package memory

import "studio-engine/internal/pyjson"

// goOnlyFind keeps the Go-only Find IEDs settings (change 0248) when they are valid: the chosen
// network (a network key, or "range" for typed addresses), the typed addresses and their card.
// Each key is written only when set, so a memory file without them keeps the frozen Python bytes.
func goOnlyFind(raw, clean *pyjson.Object) {
	if network, ok := text(get(raw, "network"), 300); ok && network != "" {
		clean.Set("network", network)
	}
	if specific, ok := text(get(raw, "specific"), 500); ok {
		clean.Set("specific", specific)
	}
	if card, ok := text(get(raw, "card"), 200); ok {
		clean.Set("card", card)
	}
}

// goOnlyExplorer keeps the network card IED Explorer connects through (ADR-0152), when set.
func goOnlyExplorer(raw, clean *pyjson.Object) {
	if card, ok := text(get(raw, "card"), 200); ok {
		clean.Set("card", card)
	}
}
