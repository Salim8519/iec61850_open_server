package saved

import (
	"testing"

	"studio-engine/internal/pyjson"
)

func object(t *testing.T, text string) *pyjson.Object {
	t.Helper()
	value, err := pyjson.Decode([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return value.(*pyjson.Object)
}

func text(t *testing.T, value *pyjson.Object) string {
	t.Helper()
	data, err := pyjson.Compact(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestUnusableSessionsStayAsStored: a session this build cannot use is listed with its
// problem, and editing another session keeps it byte for byte (nothing is silently dropped).
func TestUnusableSessionsStayAsStored(t *testing.T) {
	section := object(t, `{"folders": [], "sessions": [
		{"id": "s1", "protocol": "rlogin", "host": "10.0.0.9", "future": [1, 2]},
		{"id": "s2", "protocol": "tcp", "host": "10.0.0.2", "port": 4000}]}`)
	_, entries := Read(section)
	if len(entries) != 2 || entries[0].Problem == "" || entries[1].Problem != "" || entries[1].Session.Name != "10.0.0.2:4000" {
		t.Fatalf("entries: %+v", entries)
	}
	next, _, err := PutSession(section, "s2", object(t, `{"protocol": "tcp", "host": "10.0.0.3", "port": 4000}`))
	if err != nil {
		t.Fatal(err)
	}
	first := objects(next, "sessions")[0]
	if text(t, first) != `{"id":"s1","protocol":"rlogin","host":"10.0.0.9","future":[1,2]}` {
		t.Fatalf("unusable session changed: %s", text(t, first))
	}
	if host, _ := objects(section, "sessions")[1].Get("host"); host != "10.0.0.2" {
		t.Fatal("the stored section was changed in place")
	}
}

// TestUnknownKeysAreKept: a key from a newer build survives an edit by this one.
func TestUnknownKeysAreKept(t *testing.T) {
	next, checked, err := PutSession(nil, "s1", object(t, `{"protocol": "ssh", "host": "h1", "newer": true}`))
	if err != nil {
		t.Fatal(err)
	}
	stored := objects(next, "sessions")[0]
	if value, _ := stored.Get("newer"); value != true || checked.Port != 22 || checked.ID != "s1" {
		t.Fatalf("stored %s, checked %+v", text(t, stored), checked)
	}
	if folders, _ := next.Get("folders"); folders == nil {
		t.Fatal("a new section has no folders list")
	}
}

// TestIDsAndLimits: ids are short words; folders need a name.
func TestIDsAndLimits(t *testing.T) {
	if _, _, err := PutSession(nil, "../x", object(t, `{"protocol": "ssh", "host": "h"}`)); err == nil {
		t.Fatal("a path-like id was accepted")
	}
	if _, err := PutFolder(nil, "f1", "  "); err == nil {
		t.Fatal("an empty folder name was accepted")
	}
	if _, err := DeleteSession(nil, "s9"); err != ErrSessionGone {
		t.Fatalf("delete of nothing: %v", err)
	}
	if _, _, err := DeleteFolder(nil, "f9"); err != ErrFolderGone {
		t.Fatalf("delete of no folder: %v", err)
	}
}
