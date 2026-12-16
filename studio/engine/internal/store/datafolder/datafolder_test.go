package datafolder

import (
	"os"
	"path/filepath"
	"testing"

	"studio-engine/internal/store/autosave"
	"studio-engine/internal/store/projectfile"
	"studio-engine/internal/store/recovery"
	"studio-engine/internal/store/settings"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		return "<missing>"
	}
	return string(data)
}

func TestNamesAgreeWithTheStores(t *testing.T) {
	want := []string{projectfile.AutosaveName, "autosave" + projectfile.OldExtension, autosave.JournalName}
	for index, name := range want {
		if workNames[index] != name {
			t.Fatalf("work name %q, the store says %q", workNames[index], name)
		}
	}
	if keptNames[0] != settings.PreferencesName || keptNames[1] != settings.ToolSettingsName || keptNames[2] != recovery.FolderName {
		t.Fatalf("kept names %v disagree with the stores", keptNames)
	}
}

func TestDefaultIsTheUsersLocalFolder(t *testing.T) {
	t.Setenv("LOCALAPPDATA", filepath.Join("C:", "Users", "me", "AppData", "Local"))
	if got := Default(); got != filepath.Join("C:", "Users", "me", "AppData", "Local", "ScadaBench", "data") {
		t.Fatalf("Default = %q", got)
	}
	t.Setenv("LOCALAPPDATA", "")
	if Default() != "" {
		t.Fatal("no LOCALAPPDATA means no default")
	}
}

func TestAdoptCopiesWorkAndSettingsOnce(t *testing.T) {
	root := t.TempDir()
	legacy, target := filepath.Join(root, "ScadaBench-data"), filepath.Join(root, "local", "data")
	write(t, filepath.Join(legacy, "autosave.scadabench"), "project")
	write(t, filepath.Join(legacy, "autosave.journal"), "journal")
	write(t, filepath.Join(legacy, "preferences.json"), `{"autosave_off": true}`)
	write(t, filepath.Join(legacy, "terminal", "known_hosts"), "host key")
	write(t, filepath.Join(legacy, "logs", "runs.jsonl"), "runs")
	write(t, filepath.Join(legacy, "logs", "studio.log"), "log")
	write(t, filepath.Join(legacy, "app", "abc", "ScadaBench.exe"), "exe")
	write(t, filepath.Join(target, "preferences.json"), "{}") // the new folder's own choice stays
	adopted, err := Adopt(target, legacy)
	if err != nil || !adopted {
		t.Fatalf("Adopt = %v, %v", adopted, err)
	}
	for name, want := range map[string]string{"autosave.scadabench": "project", "autosave.journal": "journal",
		"preferences.json": "{}", filepath.Join("terminal", "known_hosts"): "host key",
		filepath.Join("logs", "runs.jsonl"): "runs", filepath.Join("logs", "studio.log"): "<missing>",
		filepath.Join("app", "abc", "ScadaBench.exe"): "<missing>"} {
		if got := read(t, filepath.Join(target, name)); got != want {
			t.Fatalf("%s = %q, want %q", name, got, want)
		}
	}
	if read(t, filepath.Join(legacy, "autosave.scadabench")) != "project" {
		t.Fatal("the old folder changed")
	}
	write(t, filepath.Join(legacy, "autosave.scadabench"), "newer in the old folder")
	if adopted, _ := Adopt(target, legacy); adopted || read(t, filepath.Join(target, "autosave.scadabench")) != "project" {
		t.Fatal("a folder with a project is never overwritten")
	}
}

func TestAdoptNeedsWorkToCopy(t *testing.T) {
	root := t.TempDir()
	legacy, target := filepath.Join(root, "old"), filepath.Join(root, "new")
	write(t, filepath.Join(legacy, "preferences.json"), "{}")
	if adopted, err := Adopt(target, legacy); adopted || err != nil {
		t.Fatalf("settings alone are not adopted: %v %v", adopted, err)
	}
	if adopted, _ := Adopt(legacy, legacy); adopted {
		t.Fatal("a folder never adopts itself")
	}
	if adopted, _ := Adopt(target, ""); adopted {
		t.Fatal("no old folder, nothing to adopt")
	}
}
