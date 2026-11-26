package project

import (
	"studio-engine/internal/apperr"
	"studio-engine/internal/pyjson"
	"studio-engine/internal/project/pyval"
)

// DoubleButtonKind is the two-way button (ADR-0151): a general Off/On operator control. Its
// state is one double point or two single points (the switch state mappings); its command is
// one double command (DPC, control_binding) or two single commands, one per half (SPC,
// off_control and on_control, ADR-0153).
const DoubleButtonKind = "DOUBLE_BUTTON"

// buttonCommands are the two single-command fields of a two-way button, Off then On.
var buttonCommands = []string{"off_control", "on_control"}

// isDoublePoint says whether a kind has a double-point state and a DPC command.
func isDoublePoint(kind string) bool { return isSwitch(kind) || kind == DoubleButtonKind }

// checkDoubleButton keeps the Off/On labels and the two single commands on two-way buttons;
// other kinds never carry them.
func checkDoubleButton(data *pyjson.Object, kind string) error {
	if kind == DoubleButtonKind {
		return nil
	}
	for _, key := range []string{"off_label", "on_label"} {
		if _, has := data.Get(key); has {
			return apperr.New("Only a two-way button has Off and On labels")
		}
	}
	for _, key := range buttonCommands {
		if _, has := data.Get(key); has {
			return apperr.New("Only a two-way button has an Off and an On command")
		}
	}
	return nil
}

// validateButtonCommands checks a two-way button's Off and On single commands: each names an
// SPC of a project IED, and they never sit beside a double command.
func validateButtonCommands(data *pyjson.Object, kind string, ieds *Lookup) error {
	if kind != DoubleButtonKind {
		return nil
	}
	pair := false
	for _, key := range buttonCommands {
		binding := object(pyval.Lookup(data, key, nil))
		if binding == nil {
			continue
		}
		pair = true
		var control *pyjson.Object
		if ied := ieds.IED(text(binding, "ied_id")); ied != nil {
			control = ieds.Entry(pyval.Lookup(ied, "controls", nil), text(binding, "ref"))
		}
		if control == nil {
			return apperr.New("Equipment references an unknown control")
		}
		if pyval.Lookup(control, "cdc", nil) != "SPC" {
			return apperr.New("Each half of a two-way button sends a single command (SPC)")
		}
	}
	if pair && pyval.Truthy(pyval.Lookup(data, "control_binding", nil)) {
		return apperr.New("A two-way button sends one double command or two single commands, not both")
	}
	return nil
}

// controlKindError is the message for a command of the wrong class.
func controlKindError(kind, expected string) error {
	if kind == DoubleButtonKind {
		return apperr.New("A two-way button's double command requires a DPC control")
	}
	return apperr.New(kind + " equipment requires a " + expected + " control")
}
