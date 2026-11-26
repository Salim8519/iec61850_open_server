package project

import (
	"studio-engine/internal/project/pyval"
	"studio-engine/internal/pyjson"
)

// buttonCommandsUseIED says whether a two-way button's Off or On single command is on one of
// the IEDs (ADR-0153), so deleting that IED lists the button among the affected links.
func buttonCommandsUseIED(data *pyjson.Object, ids map[string]bool) bool {
	for _, key := range buttonCommands {
		if binding := object(pyval.Lookup(data, key, nil)); binding != nil && ids[text(binding, "ied_id")] {
			return true
		}
	}
	return false
}

// dropButtonCommandsOf clears the Off or On single command that points at a removed IED; the
// other half keeps its command.
func dropButtonCommandsOf(data *pyjson.Object, ids map[string]bool) {
	for _, key := range buttonCommands {
		if binding := object(pyval.Lookup(data, key, nil)); binding != nil && ids[text(binding, "ied_id")] {
			data.Set(key, nil)
		}
	}
}

// pruneButtonCommands keeps each half's single command that the re-imported file still has.
func (p *pruner) pruneButtonCommands(data *pyjson.Object, where string) {
	for _, key := range buttonCommands {
		if binding := object(pyval.Lookup(data, key, nil)); binding != nil && !p.keep(binding, where+" command", true, false) {
			data.Set(key, nil)
		}
	}
}
