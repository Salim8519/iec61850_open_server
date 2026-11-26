package memory

import (
	"path/filepath"
	"testing"

	"studio-engine/internal/pyjson"
)

// TestGoOnlySettingsAreKeptOnlyWhenSet: the Find IEDs network, typed addresses and their card and
// the Explorer card (change 0248) are remembered, and a file without them is unchanged.
func TestGoOnlySettingsAreKeptOnlyWhenSet(t *testing.T) {
	plain := Clean(nil)
	find, _ := plain.Get("find")
	explorer, _ := plain.Get("explorer")
	for _, key := range []string{"network", "specific", "card"} {
		if _, has := find.(*pyjson.Object).Get(key); has {
			t.Fatalf("%s is written only when set", key)
		}
	}
	if _, has := explorer.(*pyjson.Object).Get("card"); has {
		t.Fatal("the Explorer card is written only when set")
	}
	store := New(t.TempDir())
	saved, err := store.Update("find", pyjson.NewObject().Set("network", "eth|172.26.0.0/24").
		Set("specific", "172.26.0.38, 172.26.0.40-45").Set("card", "eth").Set("mode", "auto"))
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := pyjson.Dumps(saved)
	want := `{"range": "", "port": 102, "choice": "", "network": "eth|172.26.0.0/24", ` +
		`"specific": "172.26.0.38, 172.26.0.40-45", "card": "eth"}`
	if string(encoded) != want {
		t.Fatalf("saved\n%s\nwant\n%s", encoded, want)
	}
	again, _ := New(filepath.Dir(store.path)).Get().Get("find")
	if card, _ := again.(*pyjson.Object).Get("card"); card != "eth" {
		t.Fatalf("read back from the file: %v", again)
	}
	if _, has := saved.Get("mode"); has {
		t.Fatalf("the old automatic mode is not kept: %v", saved)
	}
	explorerSaved, err := store.Update("explorer", pyjson.NewObject().Set("card", "wifi"))
	if card, _ := explorerSaved.Get("card"); err != nil || card != "wifi" {
		t.Fatalf("explorer card %v %v", explorerSaved, err)
	}
}
