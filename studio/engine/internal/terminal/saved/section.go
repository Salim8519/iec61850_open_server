package saved

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"studio-engine/internal/pyjson"
)

// Limits of the project's terminal section.
const (
	MaxSessions = 1000
	MaxFolders  = 200
)

// ErrSessionGone and ErrFolderGone answer an edit of what is no longer saved.
var (
	ErrSessionGone = errors.New("That session is no longer saved")
	ErrFolderGone  = errors.New("That folder is no longer saved")
)

var idPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)

// secretWords name keys that must never be stored in the project (TERM-13).
var secretWords = []string{"password", "passwd", "passphrase", "secret", "private", "token", "credential"}

// Folder groups saved sessions in the list.
type Folder struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Entry is one stored session as the page lists it: the checked session, or the stored
// object as written with Problem in words when this build cannot use it.
type Entry struct {
	Session Session
	Stored  *pyjson.Object
	Problem string
}

// Read lists the section's folders and sessions. Entries that fail the checks are listed
// with their problem and stay stored unchanged.
func Read(section *pyjson.Object) ([]Folder, []Entry) {
	folders := []Folder{}
	for _, item := range objects(section, "folders") {
		var folder Folder
		if decode(item, &folder) == nil && idPattern.MatchString(folder.ID) {
			folders = append(folders, folder)
		}
	}
	entries := []Entry{}
	for _, item := range objects(section, "sessions") {
		var session Session
		if err := decode(item, &session); err != nil {
			entries = append(entries, Entry{Stored: item, Problem: "This saved session cannot be read"})
			continue
		}
		checked, err := Check(session)
		if err != nil {
			entries = append(entries, Entry{Session: session, Stored: item, Problem: err.Error()})
			continue
		}
		entries = append(entries, Entry{Session: checked, Stored: item})
	}
	return folders, entries
}

// PutSession stores body as the session id (new or replaced) and returns the new section.
// Keys this build does not know are kept as written; secret-like keys are refused.
func PutSession(section *pyjson.Object, id string, body *pyjson.Object) (*pyjson.Object, Session, error) {
	if !idPattern.MatchString(id) {
		return nil, Session{}, fmt.Errorf("A session id is 1 to 40 letters, digits, - or _")
	}
	for _, key := range body.Keys() {
		if secretKey(key) {
			return nil, Session{}, fmt.Errorf("Passwords and keys are never saved in the project (%q)", key)
		}
	}
	var session Session
	if err := decode(body, &session); err != nil {
		return nil, Session{}, fmt.Errorf("Check the session's fields: %s", plain(err))
	}
	session.ID = id
	checked, err := Check(session)
	if err != nil {
		return nil, Session{}, err
	}
	if checked.Folder != "" && !hasFolder(section, checked.Folder) {
		return nil, Session{}, fmt.Errorf("The folder of %q no longer exists", checked.Name)
	}
	stored, err := merge(body, checked)
	if err != nil {
		return nil, Session{}, err
	}
	sessions, found := replaced(objects(section, "sessions"), id, stored)
	if !found && len(sessions) > MaxSessions {
		return nil, Session{}, fmt.Errorf("A project keeps at most %d terminal sessions", MaxSessions)
	}
	return with(section, "sessions", sessions), checked, nil
}

// DeleteSession removes the session id.
func DeleteSession(section *pyjson.Object, id string) (*pyjson.Object, error) {
	sessions, found := replaced(objects(section, "sessions"), id, nil)
	if !found {
		return nil, ErrSessionGone
	}
	return with(section, "sessions", sessions), nil
}

// PutFolder names folder id (new or renamed).
func PutFolder(section *pyjson.Object, id, name string) (*pyjson.Object, error) {
	if !idPattern.MatchString(id) {
		return nil, fmt.Errorf("A folder id is 1 to 40 letters, digits, - or _")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("Type a folder name")
	}
	if err := checkText("Folder name", name, 100); err != nil {
		return nil, err
	}
	folder := pyjson.NewObject().Set("id", id).Set("name", name)
	folders, found := replaced(objects(section, "folders"), id, folder)
	if !found && len(folders) > MaxFolders {
		return nil, fmt.Errorf("A project keeps at most %d terminal folders", MaxFolders)
	}
	return with(section, "folders", folders), nil
}

// DeleteFolder removes folder id and the sessions in it; it returns how many went with it.
func DeleteFolder(section *pyjson.Object, id string) (*pyjson.Object, int, error) {
	folders, found := replaced(objects(section, "folders"), id, nil)
	if !found {
		return nil, 0, ErrFolderGone
	}
	kept, removed := []any{}, 0
	for _, item := range objects(section, "sessions") {
		if folder, _ := item.Get("folder"); folder == id {
			removed++
			continue
		}
		kept = append(kept, item)
	}
	return with(with(section, "folders", folders), "sessions", kept), removed, nil
}

func secretKey(key string) bool {
	lower := strings.ToLower(key)
	for _, word := range secretWords {
		if strings.Contains(lower, word) {
			return true
		}
	}
	return false
}

// merge writes the checked fields over the body, keeping keys this build does not know.
func merge(body *pyjson.Object, checked Session) (*pyjson.Object, error) {
	data, err := json.Marshal(checked)
	if err != nil {
		return nil, err
	}
	known, err := pyjson.Decode(data)
	if err != nil {
		return nil, err
	}
	out := pyjson.NewObject()
	for _, key := range body.Keys() {
		value, _ := body.Get(key)
		out.Set(key, value)
	}
	fields := known.(*pyjson.Object)
	for _, key := range fields.Keys() {
		value, _ := fields.Get(key)
		out.Set(key, value)
	}
	return out, nil
}

// replaced is items with the object of id replaced by item (removed when item is nil, added
// at the end when absent); found says whether id was there.
func replaced(items []*pyjson.Object, id string, item *pyjson.Object) ([]any, bool) {
	out, found := []any{}, false
	for _, existing := range items {
		if value, _ := existing.Get("id"); value == id {
			found = true
			if item != nil {
				out = append(out, item)
			}
			continue
		}
		out = append(out, existing)
	}
	if !found && item != nil {
		out = append(out, item)
	}
	return out, found
}

func hasFolder(section *pyjson.Object, id string) bool {
	for _, item := range objects(section, "folders") {
		if value, _ := item.Get("id"); value == id {
			return true
		}
	}
	return false
}

// with is a copy of section (never changed in place) with key set to items.
func with(section *pyjson.Object, key string, items []any) *pyjson.Object {
	out := pyjson.NewObject()
	if section != nil {
		for _, name := range section.Keys() {
			value, _ := section.Get(name)
			out.Set(name, value)
		}
	}
	for _, name := range []string{"folders", "sessions"} {
		if _, present := out.Get(name); !present {
			out.Set(name, []any{})
		}
	}
	return out.Set(key, items)
}

func objects(section *pyjson.Object, key string) []*pyjson.Object {
	if section == nil {
		return nil
	}
	value, _ := section.Get(key)
	list, _ := value.([]any)
	out := []*pyjson.Object{}
	for _, item := range list {
		if object, isObject := item.(*pyjson.Object); isObject {
			out = append(out, object)
		}
	}
	return out
}

func decode(object *pyjson.Object, into any) error {
	data, err := pyjson.Compact(object)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, into)
}

// plain turns a JSON type error into words: "port must be a number".
func plain(err error) string {
	var typeError *json.UnmarshalTypeError
	if !errors.As(err, &typeError) {
		return "the session is not valid JSON"
	}
	switch typeError.Type.Kind().String() {
	case "int":
		return typeError.Field + " must be a number"
	case "bool":
		return typeError.Field + " must be true or false"
	}
	return typeError.Field + " must be text"
}
