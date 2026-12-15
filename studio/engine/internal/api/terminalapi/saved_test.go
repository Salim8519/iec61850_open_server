package terminalapi

import (
	"net/http"
	"testing"
)

type savedAnswer struct {
	Project  string           `json:"project"`
	Folders  []map[string]any `json:"folders"`
	Sessions []map[string]any `json:"sessions"`
	Session  map[string]any   `json:"session"`
	Folder   map[string]any   `json:"folder"`
	Error    string           `json:"error"`
}

// TestSavedSessionsRoundTrip: a folder and a session are saved, listed with the address the
// page shows, edited, and deleted with their folder.
func TestSavedSessionsRoundTrip(t *testing.T) {
	s := newStudio(t)
	var list savedAnswer
	if s.call(http.MethodGet, Prefix+"/saved", "", &list).StatusCode != http.StatusOK ||
		list.Project != "Untitled substation" || len(list.Sessions) != 0 || len(list.Folders) != 0 {
		t.Fatalf("empty list: %+v", list)
	}
	var folder savedAnswer
	if s.call(http.MethodPost, Prefix+"/saved/folders", `{"name": " Bay 1 "}`, &folder).StatusCode != http.StatusCreated ||
		folder.Folder["name"] != "Bay 1" {
		t.Fatalf("folder: %+v", folder)
	}
	folderID := folder.Folder["id"].(string)
	body := `{"name": "Bay 1 switch", "protocol": "ssh", "host": "10.10.1.22", "user": "admin", "folder": "` + folderID + `", "newer_option": 7}`
	var created savedAnswer
	if s.call(http.MethodPost, Prefix+"/saved/sessions", body, &created).StatusCode != http.StatusCreated {
		t.Fatalf("create: %+v", created)
	}
	if created.Session["address"] != "admin@10.10.1.22:22" || created.Session["port"] != float64(22) {
		t.Fatalf("defaults: %+v", created.Session)
	}
	id := created.Session["id"].(string)
	var edited savedAnswer
	if s.call(http.MethodPut, Prefix+"/saved/sessions/"+id, `{"name": "Bay 1 switch", "protocol": "telnet", "host": "10.10.1.22", "folder": "`+folderID+`"}`, &edited).StatusCode != http.StatusOK ||
		edited.Session["address"] != "10.10.1.22:23" {
		t.Fatalf("edit: %+v", edited)
	}
	s.call(http.MethodGet, Prefix+"/saved", "", &list)
	if len(list.Sessions) != 1 || list.Sessions[0]["protocol"] != "telnet" || len(list.Folders) != 1 {
		t.Fatalf("list: %+v", list)
	}
	var gone map[string]any
	if s.call(http.MethodDelete, Prefix+"/saved/folders/"+folderID, "", &gone).StatusCode != http.StatusOK ||
		gone["sessions"] != float64(1) {
		t.Fatalf("delete folder: %+v", gone)
	}
	s.call(http.MethodGet, Prefix+"/saved", "", &list)
	if len(list.Sessions) != 0 || len(list.Folders) != 0 {
		t.Fatalf("after delete: %+v", list)
	}
	if s.call(http.MethodDelete, Prefix+"/saved/sessions/"+id, "", nil).StatusCode != http.StatusNotFound {
		t.Fatal("deleting a gone session is not 404")
	}
}

// TestSavedSessionsRefuseSecretsAndBadInput: a password key, a bad port or a missing folder is
// a 400 in words and nothing is stored (TERM-13).
func TestSavedSessionsRefuseSecretsAndBadInput(t *testing.T) {
	s := newStudio(t)
	for body, want := range map[string]string{
		`{"protocol": "ssh", "host": "10.0.0.1", "password": "x"}`:     `Passwords and keys are never saved in the project ("password")`,
		`{"protocol": "ssh", "host": "10.0.0.1", "Private_Key": "x"}`:  `Passwords and keys are never saved in the project ("Private_Key")`,
		`{"protocol": "ssh", "host": "10.0.0.1", "port": "22"}`:        "Check the session's fields: port must be a number",
		`{"protocol": "ssh", "host": "10.0.0.1", "port": 70000}`:       "Port must be a number from 1 to 65535",
		`{"protocol": "ssh", "host": "10.0.0.1", "folder": "nowhere"}`: `The folder of "10.0.0.1:22" no longer exists`,
		`["not", "an", "object"]`:                                      "Send a JSON object",
	} {
		var answer savedAnswer
		if s.call(http.MethodPost, Prefix+"/saved/sessions", body, &answer).StatusCode != http.StatusBadRequest ||
			answer.Error != want {
			t.Errorf("%s: %q, want %q", body, answer.Error, want)
		}
	}
	var list savedAnswer
	s.call(http.MethodGet, Prefix+"/saved", "", &list)
	if len(list.Sessions) != 0 {
		t.Fatalf("stored after refusals: %+v", list.Sessions)
	}
}
