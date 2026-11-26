package runtime

import (
	"studio-engine/internal/apperr"
	"studio-engine/internal/pyjson"
	"studio-engine/internal/runtime/plant"
	"studio-engine/internal/runtime/pyval"
)

// isUnboundDoubleButton says whether a node is a two-way button without a command mapping.
// With a DPC command it goes the switch way (select, operate, feedback); without one it
// latches its simulated double point directly, like a latching push button (ADR-0151).
func isUnboundDoubleButton(data *pyjson.Object) bool {
	if pyval.Str(data, "kind") != plant.DoubleButtonKind {
		return false
	}
	for _, key := range []string{"control_binding", "off_control", "on_control"} {
		if binding := pyval.Map(data, key); binding != nil && binding.Len() > 0 {
			return false
		}
	}
	return true
}

// buttonCommand is the single command (SPC) behind one half of a two-way button that sends
// two single commands (ADR-0153): off_control for "off", on_control for "on". pair is false
// for every other node, and for a button with a double command or no command.
func buttonCommand(data *pyjson.Object, semantic string) (binding *pyjson.Object, pair bool) {
	if pyval.Str(data, "kind") != plant.DoubleButtonKind {
		return nil, false
	}
	off, on := pyval.Map(data, "off_control"), pyval.Map(data, "on_control")
	if (off == nil || off.Len() == 0) && (on == nil || on.Len() == 0) {
		return nil, false
	}
	if semantic == "on" {
		return on, true
	}
	return off, true
}

// halfLabel is the word on a two-way button's half: its own label, else Off or On.
func halfLabel(data *pyjson.Object, semantic string) string {
	key, fallback := "off_label", "Off"
	if semantic == "on" {
		key, fallback = "on_label", "On"
	}
	if label := pyval.Str(data, key); label != "" {
		return label
	}
	return fallback
}

// pairAction is the half an outside client operated through one of a two-way button's single
// commands: true on the Off command is "off", true on the On command is "on". A false value
// leaves the button as it is (ok false). handled is false when the node has no such pair.
func pairAction(data *pyjson.Object, iedID, ref string, value any) (action string, ok, handled bool) {
	if _, pair := buttonCommand(data, "off"); !pair {
		return "", false, false
	}
	for _, half := range []string{"off", "on"} {
		binding, _ := buttonCommand(data, half)
		if binding != nil && pyval.Str(binding, "ied_id") == iedID && pyval.Str(binding, "ref") == ref {
			return half, value == true, true
		}
	}
	return "", false, true
}

// latchDouble writes On or Off straight onto a two-way button's mapped state point(s) on a
// simulated IED: Dbpos 2/1, a Boolean true/false, or the open/closed contact pair.
func (c *Coordinator) latchDouble(node *pyjson.Object, action string) (*pyjson.Object, error) {
	if action != "on" && action != "off" {
		return nil, apperr.ValueError("Choose On or Off for this two-way button")
	}
	data := pyval.Map(node, "data")
	mapping := pyval.Map(data, "state_mapping")
	if mapping == nil || mapping.Len() == 0 {
		return nil, apperr.ValueError("Assign a state point or a DPC command before using this two-way button")
	}
	targets, err := plant.FeedbackTargets(data, mapping, action)
	if err != nil {
		return nil, err
	}
	for _, target := range targets {
		if c.simulatedRun(target.Binding.IedID) == nil {
			return nil, apperr.ValueError("This two-way button's state point is on an IED that is not simulated " +
				"in this run, so it can only show the value the IED reports")
		}
		if _, err := c.validateTarget(target.Binding); err != nil {
			return nil, err
		}
	}
	applied, _, err := c.applyFeedback(targets)
	if err != nil {
		return nil, err
	}
	position := "open"
	if action == "on" {
		position = "closed"
	}
	nodeID := pyval.Str(node, "id")
	if err := c.opt.Project.NodeData(nodeID, pyval.Obj("initial_position", position)); err != nil {
		return nil, err
	}
	c.emit("equipment_button_applied", pyval.Obj("node_id", nodeID, "action", action, "value", position))
	c.plant.publishNode(nodeID)
	return pyval.Obj("node_id", nodeID, "action", action, "wire_value", nil, "feedback", applied), nil
}
