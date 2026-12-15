package terminalapi

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"

	"studio-engine/internal/api"
	"studio-engine/internal/apperr"
	"studio-engine/internal/httpapi"
	"studio-engine/internal/pyjson"
	"studio-engine/internal/terminal/saved"
)

// Projects is the project service as the saved-session routes use it.
type Projects interface {
	Current() *pyjson.Object
	Terminal() *pyjson.Object
	UpdateTerminal(change func(section *pyjson.Object) (*pyjson.Object, error)) error
}

func (a *Area) savedRoutes() []api.Route {
	return []api.Route{
		{Method: http.MethodGet, Pattern: Prefix + "/saved", Handler: httpapi.Handle(a.savedList)},
		{Method: http.MethodPost, Pattern: Prefix + "/saved/sessions", Handler: httpapi.Handle(a.putSession)},
		{Method: http.MethodPut, Pattern: Prefix + "/saved/sessions/{id}", Handler: httpapi.Handle(a.putSession)},
		{Method: http.MethodDelete, Pattern: Prefix + "/saved/sessions/{id}", Handler: httpapi.Handle(a.deleteSession)},
		{Method: http.MethodPost, Pattern: Prefix + "/saved/folders", Handler: httpapi.Handle(a.putFolder)},
		{Method: http.MethodPut, Pattern: Prefix + "/saved/folders/{id}", Handler: httpapi.Handle(a.putFolder)},
		{Method: http.MethodDelete, Pattern: Prefix + "/saved/folders/{id}", Handler: httpapi.Handle(a.deleteFolder)},
	}
}

// savedList is the open project's folders and sessions; a session this build cannot use is
// listed as stored with its problem in words.
func (a *Area) savedList(w http.ResponseWriter, _ *http.Request) error {
	folders, entries := saved.Read(a.projects.Terminal())
	folderList := make([]any, len(folders))
	for index, folder := range folders {
		folderList[index] = pyjson.NewObject().Set("id", folder.ID).Set("name", folder.Name)
	}
	sessions := make([]any, len(entries))
	for index, entry := range entries {
		if entry.Problem != "" {
			sessions[index] = copyOf(entry.Stored).Set("problem", entry.Problem)
			continue
		}
		object, err := sessionObject(entry.Session)
		if err != nil {
			return err
		}
		sessions[index] = object
	}
	name, _ := a.projects.Current().Get("name")
	httpapi.WriteJSON(w, http.StatusOK, pyjson.NewObject().Set("project", name).
		Set("folders", folderList).Set("sessions", sessions).Set("remember", a.secrets.Available()))
	return nil
}

// putSession saves a new session (POST, the engine picks the id) or replaces one (PUT).
func (a *Area) putSession(w http.ResponseWriter, r *http.Request) error {
	body, err := objectBody(r)
	if err != nil {
		return err
	}
	id, status := r.PathValue("id"), http.StatusOK
	if id == "" {
		id, status = newID("s"), http.StatusCreated
	}
	var stored saved.Session
	err = a.projects.UpdateTerminal(func(section *pyjson.Object) (*pyjson.Object, error) {
		next, session, err := saved.PutSession(section, id, body)
		stored = session
		return next, words(err)
	})
	if err != nil {
		return err
	}
	object, err := sessionObject(stored)
	if err != nil {
		return err
	}
	httpapi.WriteJSON(w, status, pyjson.NewObject().Set("session", object))
	return nil
}

func (a *Area) deleteSession(w http.ResponseWriter, r *http.Request) error {
	err := a.projects.UpdateTerminal(func(section *pyjson.Object) (*pyjson.Object, error) {
		next, err := saved.DeleteSession(section, r.PathValue("id"))
		return next, words(err)
	})
	if err != nil {
		return err
	}
	a.forget(r.PathValue("id"))
	httpapi.WriteJSON(w, http.StatusOK, pyjson.NewObject().Set("deleted", true))
	return nil
}

// putFolder names a new folder (POST) or renames one (PUT): {"name": "Bay 1"}.
func (a *Area) putFolder(w http.ResponseWriter, r *http.Request) error {
	body, err := objectBody(r)
	if err != nil {
		return err
	}
	name, _ := body.Get("name")
	text, _ := name.(string)
	id, status := r.PathValue("id"), http.StatusOK
	if id == "" {
		id, status = newID("f"), http.StatusCreated
	}
	err = a.projects.UpdateTerminal(func(section *pyjson.Object) (*pyjson.Object, error) {
		next, err := saved.PutFolder(section, id, text)
		return next, words(err)
	})
	if err != nil {
		return err
	}
	folders, _ := saved.Read(a.projects.Terminal())
	for _, folder := range folders {
		if folder.ID == id {
			text = folder.Name
		}
	}
	httpapi.WriteJSON(w, status, pyjson.NewObject().Set("folder", pyjson.NewObject().Set("id", id).Set("name", text)))
	return nil
}

// deleteFolder removes the folder and the sessions in it (the page asks first; Undo restores).
func (a *Area) deleteFolder(w http.ResponseWriter, r *http.Request) error {
	removed, ids := 0, []string(nil)
	err := a.projects.UpdateTerminal(func(section *pyjson.Object) (*pyjson.Object, error) {
		ids = sessionsIn(section, r.PathValue("id"))
		next, count, err := saved.DeleteFolder(section, r.PathValue("id"))
		removed = count
		return next, words(err)
	})
	if err != nil {
		return err
	}
	a.forget(ids...)
	httpapi.WriteJSON(w, http.StatusOK, pyjson.NewObject().Set("deleted", true).Set("sessions", int64(removed)))
	return nil
}

// words turns a saved-session rule error into the answer the page shows.
func words(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, saved.ErrSessionGone), errors.Is(err, saved.ErrFolderGone):
		return &httpapi.HTTPError{Code: http.StatusNotFound, Description: err.Error()}
	}
	return apperr.New(err.Error())
}

func objectBody(r *http.Request) (*pyjson.Object, error) {
	raw, err := httpapi.ReadBody(r)
	if err != nil {
		return nil, err
	}
	value, err := pyjson.Decode(raw)
	object, isObject := value.(*pyjson.Object)
	if err != nil || !isObject {
		return nil, apperr.New("Send a JSON object")
	}
	return object, nil
}

// sessionObject is a checked session for the page, with the address it shows.
func sessionObject(session saved.Session) (*pyjson.Object, error) {
	data, err := json.Marshal(session)
	if err != nil {
		return nil, err
	}
	value, err := pyjson.Decode(data)
	if err != nil {
		return nil, err
	}
	return value.(*pyjson.Object).Set("address", session.Address()), nil
}

func copyOf(object *pyjson.Object) *pyjson.Object {
	out := pyjson.NewObject()
	for _, key := range object.Keys() {
		value, _ := object.Get(key)
		out.Set(key, value)
	}
	return out
}

func newID(prefix string) string {
	random := make([]byte, 5)
	_, _ = rand.Read(random)
	return prefix + hex.EncodeToString(random)
}
