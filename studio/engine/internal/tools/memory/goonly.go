package memory

import "studio-engine/internal/pyjson"

// MaxIncluded caps the virtual/VPN cards remembered as included in the automatic scan.
const MaxIncluded = 32

// goOnlyFind keeps the Go-only Find IEDs settings (ADR-0152) when they are valid: the mode
// ("auto" or "range"), the Specific range text, its card and the included virtual cards. Each key
// is written only when set, so a memory file without them keeps the frozen Python bytes.
func goOnlyFind(raw, clean *pyjson.Object) {
	if mode := get(raw, "mode"); mode == "auto" || mode == "range" {
		clean.Set("mode", mode)
	}
	if specific, ok := text(get(raw, "specific"), 500); ok {
		clean.Set("specific", specific)
	}
	if card, ok := text(get(raw, "card"), 200); ok {
		clean.Set("card", card)
	}
	if list, ok := get(raw, "include").([]any); ok {
		included := []any{}
		seen := map[string]bool{}
		for _, item := range list {
			if guid, ok := text(item, 200); ok && guid != "" && !seen[guid] && len(included) < MaxIncluded {
				seen[guid] = true
				included = append(included, guid)
			}
		}
		clean.Set("include", included)
	}
}

// goOnlyExplorer keeps the network card IED Explorer connects through (ADR-0152), when set.
func goOnlyExplorer(raw, clean *pyjson.Object) {
	if card, ok := text(get(raw, "card"), 200); ok {
		clean.Set("card", card)
	}
}
