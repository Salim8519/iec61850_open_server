package runtime

import (
	"strings"
	"testing"

	"studio-engine/internal/pyjson"
	"studio-engine/internal/runtime/pyval"
	"studio-engine/internal/testutil"
)

// The two-way button (ADR-0151) on the fake workers: BayA's breaker cb1 becomes a two-way button
// on the same Pos (Dbpos status, DPC command), with or without its command mapping.
func doubleButtonRun(t *testing.T, portBase int64, command, sbo bool,
	edits ...func(data *pyjson.Object, iedID string)) (*Coordinator, *MemoryProject) {
	t.Helper()
	project, a, _ := fakeProject(t, 13, portBase, false)
	for _, node := range diagramNodes(project) {
		if pyval.Str(node, "id") == "cb1" {
			data := pyval.Map(node, "data")
			data.Set("kind", "DOUBLE_BUTTON").Set("off_label", "Remote").Set("on_label", "Local")
			if !command {
				data.Set("control_binding", nil)
			}
			for _, change := range edits { // before Start, so the run knows the button's mappings
				change(data, a)
			}
		}
	}
	if sbo {
		for _, item := range pyval.List(projectIeds(project)[0], "controls") {
			if control := item.(*pyjson.Object); pyval.Str(control, "ref") == "BayACTRL/XCBR1.Pos" {
				control.Set("model", int64(4))
			}
		}
	}
	store := NewMemoryProject(project)
	c := New(Options{NativeDir: fakeNativeDir(t), DataDir: testutil.TempDir(t), Bus: &MemoryBus{}, Project: store})
	t.Cleanup(c.Close)
	if err := c.Start([]string{a}); err != nil {
		t.Fatal(err)
	}
	return c, store
}

func startPosition(store *MemoryProject, id string) any {
	for _, node := range diagramNodes(store.Current()) {
		if pyval.Str(node, "id") == id {
			return pyval.Get(pyval.Map(node, "data"), "initial_position")
		}
	}
	return nil
}

func TestDoubleButtonSendsItsDPC(t *testing.T) {
	c, store := doubleButtonRun(t, 23400, true, false)
	result, err := c.Operate("cb1", nil, "on")
	if err != nil || pyval.Get(result, "action") != "on" || pyval.Get(result, "wire_value") != true {
		t.Fatalf("On sends the DPC with true: %v %v", result, err)
	}
	if state := c.plant.evaluate("cb1"); !pyval.Equal(state, int64(2)) {
		t.Fatalf("On reads back as Dbpos 2, got %v", state)
	}
	if startPosition(store, "cb1") != "closed" {
		t.Fatal("On is remembered as the next start position")
	}
	if result, err = c.Operate("cb1", nil, "off"); err != nil || pyval.Get(result, "wire_value") != false {
		t.Fatalf("Off sends false: %v %v", result, err)
	}
	if state := c.plant.evaluate("cb1"); !pyval.Equal(state, int64(1)) || startPosition(store, "cb1") != "open" {
		t.Fatalf("Off reads back as Dbpos 1, got %v", state)
	}
	if _, err := c.Operate("cb1", nil, "close"); err == nil {
		t.Fatal("a two-way button takes On and Off, not the switch words")
	}
	if result, err = c.Operate("cb1", true, ""); err != nil || pyval.Get(result, "action") != "on" {
		t.Fatalf("a raw true is On: %v %v", result, err)
	}
}

func TestDoubleButtonSelectsBeforeOperate(t *testing.T) {
	c, _ := doubleButtonRun(t, 23410, true, true)
	answer, err := c.EquipmentSelect("cb1", "on", nil)
	if err != nil || pyval.Get(answer, "selected") != true || pyval.Get(answer, "action") != "on" {
		t.Fatalf("an SBO two-way button is selected like a breaker: %v %v", answer, err)
	}
	if _, err := c.Operate("cb1", nil, "off"); err == nil || !strings.Contains(err.Error(), "is selected to") {
		t.Fatalf("the other half is refused while selected, got %v", err)
	}
	if _, err := c.Operate("cb1", nil, "on"); err != nil {
		t.Fatal(err)
	}
	if state := c.plant.evaluate("cb1"); !pyval.Equal(state, int64(2)) {
		t.Fatalf("operate after select reads back On, got %v", state)
	}
}

func TestDoubleButtonLatchesWithoutCommand(t *testing.T) {
	c, store := doubleButtonRun(t, 23420, false, false)
	result, err := c.Operate("cb1", nil, "on")
	if err != nil || pyval.Get(result, "action") != "on" || pyval.Get(result, "wire_value") != nil {
		t.Fatalf("without a command On is written to the simulated point: %v %v", result, err)
	}
	if state := c.plant.evaluate("cb1"); !pyval.Equal(state, int64(2)) || startPosition(store, "cb1") != "closed" {
		t.Fatalf("latched On reads back as Dbpos 2, got %v", state)
	}
	if _, err := c.Operate("cb1", nil, "off"); err != nil {
		t.Fatal(err)
	}
	if state := c.plant.evaluate("cb1"); !pyval.Equal(state, int64(1)) {
		t.Fatalf("latched Off reads back as Dbpos 1, got %v", state)
	}
	if _, err := c.Operate("cb1", nil, "press"); err == nil || !strings.Contains(err.Error(), "Choose On or Off") {
		t.Fatalf("press is refused in words, got %v", err)
	}
}
