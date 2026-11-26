package plant

import (
	"testing"

	"studio-engine/internal/pyjson"
	"studio-engine/internal/runtime/pyval"
)

func button(mapping *pyjson.Object) *pyjson.Object {
	return pyval.Obj("kind", DoubleButtonKind, "state_mapping", mapping)
}

func source(ref string) *pyjson.Object { return pyval.Obj("ied_id", "a", "ref", ref) }

func TestDoubleButtonCommandRules(t *testing.T) {
	data := button(nil)
	if cdc, err := ExpectedCDC(DoubleButtonKind); cdc != "DPC" || err != nil {
		t.Fatalf("a two-way button is commanded by a DPC, got %q %v", cdc, err)
	}
	for action, wire := range map[string]bool{"on": true, "off": false} {
		if got, value, err := SemanticCommand(data, action, nil); got != action || value != wire || err != nil {
			t.Fatalf("%s: %q %v %v", action, got, value, err)
		}
		if got, _, err := SemanticCommand(data, "", wire); got != action || err != nil {
			t.Fatalf("raw %v is %s, got %q %v", wire, action, got, err)
		}
	}
	for _, refused := range []string{"open", "close", "press"} {
		if _, _, err := SemanticCommand(data, refused, nil); err == nil {
			t.Fatalf("%s must be refused", refused)
		}
	}
	if Switches[DoubleButtonKind] || !DoublePoint[DoubleButtonKind] {
		t.Fatal("a two-way button is a double point that never carries power")
	}
}

func TestDoubleButtonFeedback(t *testing.T) {
	direct := button(pyval.Obj("mode", "direct", "source", source("Pos")))
	for action, want := range map[string]int64{"on": 2, "off": 1, "close": 2, "open": 1} {
		targets, err := FeedbackTargets(direct, pyval.Map(direct, "state_mapping"), action)
		if err != nil || len(targets) != 1 || !pyval.Equal(targets[0].Value, want) {
			t.Fatalf("%s writes Dbpos %d, got %v %v", action, want, targets, err)
		}
	}
	pair := button(pyval.Obj("mode", "contacts_to_dbpos", "open", source("Off"), "closed", source("On")))
	targets, err := FeedbackTargets(pair, pyval.Map(pair, "state_mapping"), "on")
	if err != nil || len(targets) != 2 || targets[0].Value != false || targets[1].Value != true {
		t.Fatalf("On clears the Off contact and sets the On contact, got %v %v", targets, err)
	}
	writes, err := ButtonWrites(direct, "on", nil, nil, func(Binding) string { return "Dbpos" })
	if err != nil || len(writes) != 1 || !pyval.Equal(writes[0].Value, int64(2)) {
		t.Fatalf("the On test button writes Dbpos 2, got %v %v", writes, err)
	}
	if got := ButtonActions(direct); len(got) != 4 || got[0] != "off" || got[1] != "on" {
		t.Fatalf("test actions %v", got)
	}
}
