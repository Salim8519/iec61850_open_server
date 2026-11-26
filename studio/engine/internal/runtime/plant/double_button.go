package plant

// DoubleButtonKind is the two-way button (ADR-0151): an operator control whose state is a
// double point (Off/On) and whose optional command is a DPC. It reuses the switch command,
// feedback, start-position and test rules, but it carries no power: energisation and
// switching hints keep using Switches, so a button can never open or close a power path.
const DoubleButtonKind = "DOUBLE_BUTTON"

// DoublePoint are the kinds with a double-point (Dbpos) state commanded by a DPC.
var DoublePoint = map[string]bool{"CB": true, "DS": true, "ES": true, DoubleButtonKind: true}

// buttonPositions maps a two-way button's actions to the switch action with the same
// double-point value: Off writes 1 (like Open) and On writes 2 (like Close).
var buttonPositions = map[string]string{"off": "open", "on": "close"}

// buttonTests maps a two-way button's test actions to the switch test action they write.
var buttonTests = map[string]string{"off": "open", "on": "closed", "moving": "moving", "bad": "bad"}

// positionAction is the open/close action behind a command action. A two-way button takes
// On/Off from the operator; the start position ("open"/"close") passes through unchanged.
func positionAction(kind, action string) string {
	if kind == DoubleButtonKind {
		if mapped, ok := buttonPositions[action]; ok {
			return mapped
		}
	}
	return action
}

// IsOnPosition says whether a double-point command action leaves the equipment closed/On.
func IsOnPosition(kind, action string) bool {
	return DoublePoint[kind] && positionAction(kind, action) == "close"
}
