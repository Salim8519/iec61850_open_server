package runtime

import (
	"strings"
	"testing"

	"studio-engine/internal/pyjson"
	"studio-engine/internal/runtime/plant"
	"studio-engine/internal/runtime/pyval"
)

// A two-way button with two single points and two single commands (ADR-0153), on the fake
// workers: the Off point is XSWI1.Loc, the On point XSWI2.Loc, and the On half sends GGIO1.SPCSO1
// (the fake worker does not move the SPC's own status; a real device does). The Off half has no
// command, so it is refused in words.
func pairButtonRun(t *testing.T, portBase int64) (*Coordinator, *MemoryProject, string) {
	t.Helper()
	var iedID string
	c, store := doubleButtonRun(t, portBase, false, false, func(data *pyjson.Object, id string) {
		iedID = id
		point := func(ref string) *pyjson.Object { return pyval.Obj("ied_id", id, "ref", ref, "report_ref", nil) }
		data.Set("state_mapping", pyval.Obj("mode", "contacts_to_dbpos",
			"open", point("BayACTRL/XSWI1.Loc.stVal"), "closed", point("BayACTRL/XSWI2.Loc.stVal"))).
			Set("on_control", pyval.Obj("ied_id", id, "ref", "BayACTRL/GGIO1.SPCSO1"))
	})
	return c, store, iedID
}

func TestDoubleButtonHalfSendsItsSingleCommand(t *testing.T) {
	c, store, iedID := pairButtonRun(t, 23430)
	result, err := c.Operate("cb1", nil, "on")
	if err != nil || pyval.Get(result, "action") != "on" || pyval.Get(result, "wire_value") != true {
		t.Fatalf("the On half sends its SPC with true: %v %v", result, err)
	}
	if !pyval.Equal(c.plant.read(plant.Binding{IedID: iedID, Ref: "BayACTRL/XSWI2.Loc.stVal"}), true) ||
		!pyval.Equal(c.plant.read(plant.Binding{IedID: iedID, Ref: "BayACTRL/XSWI1.Loc.stVal"}), false) {
		t.Fatal("On sets the On point and clears the Off point")
	}
	if state := c.plant.evaluate("cb1"); !pyval.Equal(state, int64(2)) || startPosition(store, "cb1") != "closed" {
		t.Fatalf("the button reads On and remembers it, got %v", state)
	}
	if _, err := c.Operate("cb1", nil, "off"); err == nil || !strings.Contains(err.Error(), "No command is linked to the Remote half") {
		t.Fatalf("a half without a command is refused in words, got %v", err)
	}
}

func TestOutsideSingleCommandMovesTheMatchingHalf(t *testing.T) {
	data := pyval.Obj("kind", "DOUBLE_BUTTON", "off_control", pyval.Obj("ied_id", "a", "ref", "LD/GGIO1.SPCSO1"),
		"on_control", pyval.Obj("ied_id", "a", "ref", "LD/GGIO1.SPCSO2"))
	cases := []struct {
		ref      string
		value    any
		action   string
		ok, pair bool
	}{
		{"LD/GGIO1.SPCSO1", true, "off", true, true},
		{"LD/GGIO1.SPCSO2", true, "on", true, true},
		{"LD/GGIO1.SPCSO2", false, "on", false, true},
		{"LD/GGIO1.SPCSO9", true, "", false, true},
	}
	for _, want := range cases {
		action, ok, pair := pairAction(data, "a", want.ref, want.value)
		if action != want.action || ok != want.ok || pair != want.pair {
			t.Fatalf("%s=%v: got %q %v %v", want.ref, want.value, action, ok, pair)
		}
	}
	if _, _, pair := pairAction(pyval.Obj("kind", "DOUBLE_BUTTON"), "a", "LD/GGIO1.SPCSO1", true); pair {
		t.Fatal("a button with a double command or none is not a pair")
	}
}
