package service

import (
	"strings"
	"testing"

	"studio-engine/internal/pyjson"
	"studio-engine/internal/terminal/saved"
)

func putSession(t *testing.T, s *Service, id, host string) {
	t.Helper()
	body := pyjson.NewObject().Set("protocol", "ssh").Set("host", host)
	err := s.UpdateTerminal(func(section *pyjson.Object) (*pyjson.Object, error) {
		next, _, err := saved.PutSession(section, id, body)
		return next, err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func hosts(s *Service) string {
	_, entries := saved.Read(s.Terminal())
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Session.Host)
	}
	return strings.Join(names, ",")
}

// TestProjectsWithoutTerminalStayByteIdentical (TERM-10): a project that never used the
// Terminal has no terminal key, and the public snapshot never carries one.
func TestProjectsWithoutTerminalStayByteIdentical(t *testing.T) {
	s := newService(t)
	before := publicSnapshot(t, s)
	if _, present := s.Project().Get("terminal"); present {
		t.Fatal("a new project has a terminal section")
	}
	putSession(t, s, "s1", "10.0.0.1")
	if _, present := s.Snapshot().Get("terminal"); present {
		t.Fatal("the snapshot carries the terminal section")
	}
	if hosts(s) != "10.0.0.1" {
		t.Fatalf("stored: %q", hosts(s))
	}
	if strings.Contains(before, "terminal") {
		t.Fatal("snapshot names the terminal")
	}
}

// TestSessionsChangeWhileRunningWithUndo (TERM-12): sessions are edited while IEDs run; when
// stopped, an edit is an undo step named "Terminal session change".
func TestSessionsChangeWhileRunningWithUndo(t *testing.T) {
	s := newService(t)
	spaced(s)
	s.SetRunning(true)
	putSession(t, s, "s1", "10.0.0.1")
	s.SetRunning(false)
	putSession(t, s, "s2", "10.0.0.2")
	if label, _ := s.HistoryStatus().Get("undo"); label != "Terminal session change" {
		t.Fatalf("label %v", label)
	}
	must(t, s.Undo())
	if hosts(s) != "10.0.0.1" {
		t.Fatalf("after undo: %q", hosts(s))
	}
	must(t, s.Redo())
	if hosts(s) != "10.0.0.1,10.0.0.2" {
		t.Fatalf("after redo: %q", hosts(s))
	}
}

// TestSavedSessionsSurviveExportAndReopen: the terminal section travels with the project file.
func TestSavedSessionsSurviveExportAndReopen(t *testing.T) {
	s := newService(t)
	putSession(t, s, "s1", "10.0.0.7")
	payload, err := s.Export()
	if err != nil {
		t.Fatal(err)
	}
	reopened := newService(t)
	must(t, reopened.Restore(payload, false))
	if hosts(reopened) != "10.0.0.7" {
		t.Fatalf("reopened: %q", hosts(reopened))
	}
}
