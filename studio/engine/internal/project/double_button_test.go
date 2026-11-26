package project

import (
	"fmt"
	"strings"
	"testing"

	"studio-engine/internal/project/pyval"
	"studio-engine/internal/pyjson"
)

// diagramOf is a diagram with one two-way button (ADR-0151) holding data.
func diagramOf(data *pyjson.Object) *pyjson.Object {
	data.Set("label", "Local / Remote").Set("kind", DoubleButtonKind)
	node := o("id", "b1", "type", "equipment", "position", o("x", int64(0), "y", int64(0)), "data", data)
	return o("nodes", []any{node}, "edges", []any{})
}

func buttonData(diagram *pyjson.Object) *pyjson.Object {
	node := object(items(pyval.Lookup(diagram, "nodes", nil))[0])
	return object(pyval.Lookup(node, "data", nil))
}

func TestDoubleButtonAcceptsSwitchMappings(t *testing.T) {
	ieds := testIEDs()
	valid := []*pyjson.Object{
		o("state_mapping", direct("ied0", 8), "control_binding", o("ied_id", "ied0", "ref", "LD0/CSWI2.Pos")),
		o("state_mapping", o("mode", "single_to_dbpos", "source", o("ied_id", "ied0", "ref", signalRef(5), "report_ref", nil))),
		o("state_mapping", o("mode", "contacts_to_dbpos",
			"open", o("ied_id", "ied0", "ref", signalRef(1), "report_ref", nil),
			"closed", o("ied_id", "ied0", "ref", signalRef(5), "report_ref", nil))),
		o(),
	}
	for index, data := range valid {
		if _, err := ValidateDiagram(diagramOf(data), ieds); err != nil {
			t.Fatalf("case %d: %v", index, err)
		}
	}
	labelled, err := ValidateDiagram(diagramOf(o("off_label", "Remote", "on_label", "Local")), ieds)
	if err != nil || text(buttonData(labelled), "off_label") != "Remote" || text(buttonData(labelled), "on_label") != "Local" {
		t.Fatalf("labels are kept: %v", err)
	}
	plain, _ := ValidateDiagram(diagramOf(o()), ieds)
	if _, has := buttonData(plain).Get("on_label"); has {
		t.Fatal("a button without labels saves none (the app shows Off/On)")
	}
}

func TestDoubleButtonRefusals(t *testing.T) {
	ieds := testIEDs()
	cases := map[string]*pyjson.Object{
		"requires a DPC control": o("control_binding", o("ied_id", "ied0", "ref", "LD0/CSWI1.Pos")),
		"String should have at most 12 characters": o("on_label", "Thirteen char"),
		"String should have at least 1 character":  o("off_label", ""),
		"State mapping requires a Dbpos signal":    o("state_mapping", direct("ied0", 5)),
	}
	for want, data := range cases {
		_, err := ValidateDiagram(diagramOf(data), ieds)
		if err == nil || !strings.Contains(errText(err), want) {
			t.Fatalf("want %q, got %v", want, err)
		}
	}
	breaker := o("label", "CB", "kind", "CB", "on_label", "On")
	node := o("id", "c1", "type", "equipment", "position", o("x", int64(0), "y", int64(0)), "data", breaker)
	_, err := ValidateDiagram(o("nodes", []any{node}, "edges", []any{}), ieds)
	if err == nil || !strings.Contains(err.Error(), "Only a two-way button has Off and On labels") {
		t.Fatalf("labels belong to two-way buttons, got %v", err)
	}
}

// errText reads a contract error's details (pydantic messages) or an application error's text.
func errText(err error) string {
	if contractErr, ok := err.(*ContractError); ok {
		return fmt.Sprint(contractErr.Details...)
	}
	return err.Error()
}

func TestDoubleButtonTwoSingleCommands(t *testing.T) {
	ieds := testIEDs()
	spc := func(k int) *pyjson.Object { return o("ied_id", "ied0", "ref", fmt.Sprintf("LD0/CSWI%d.Pos", k)) }
	pair, err := ValidateDiagram(diagramOf(o("off_control", spc(1), "on_control", spc(3))), ieds)
	if err != nil || text(object(pyval.Lookup(buttonData(pair), "on_control", nil)), "ref") != "LD0/CSWI3.Pos" {
		t.Fatalf("two SPCs, one per half, are kept: %v", err)
	}
	if _, err := ValidateDiagram(diagramOf(o("on_control", spc(1))), ieds); err != nil {
		t.Fatalf("one half may have its command alone: %v", err)
	}
	plain, _ := ValidateDiagram(diagramOf(o()), ieds)
	if _, has := buttonData(plain).Get("off_control"); has {
		t.Fatal("a button without single commands saves none")
	}
	cases := map[string]*pyjson.Object{
		"Each half of a two-way button sends a single command (SPC)": o("on_control", spc(2)),
		"Equipment references an unknown control":                     o("off_control", o("ied_id", "ied9", "ref", "LD0/CSWI1.Pos")),
		"one double command or two single commands, not both": o("on_control", spc(1),
			"control_binding", o("ied_id", "ied0", "ref", "LD0/CSWI2.Pos")),
	}
	for want, data := range cases {
		if _, err := ValidateDiagram(diagramOf(data), ieds); err == nil || !strings.Contains(errText(err), want) {
			t.Fatalf("want %q, got %v", want, err)
		}
	}
	breaker := o("label", "CB", "kind", "CB", "on_control", spc(1))
	node := o("id", "c1", "type", "equipment", "position", o("x", int64(0), "y", int64(0)), "data", breaker)
	if _, err := ValidateDiagram(o("nodes", []any{node}, "edges", []any{}), ieds); err == nil ||
		!strings.Contains(err.Error(), "Only a two-way button has an Off and an On command") {
		t.Fatalf("single commands per half belong to two-way buttons, got %v", err)
	}
	data := o("kind", DoubleButtonKind, "off_control", spc(1), "on_control", o("ied_id", "ied1", "ref", "LD0/CSWI1.Pos"))
	if !usesIED(data, map[string]bool{"ied1": true}) {
		t.Fatal("deleting the On command's IED lists the button")
	}
	dropNodeLinks(data, map[string]bool{"ied1": true})
	if pyval.Lookup(data, "on_control", nil) != nil || object(pyval.Lookup(data, "off_control", nil)) == nil {
		t.Fatal("only the removed IED's half loses its command")
	}
}
