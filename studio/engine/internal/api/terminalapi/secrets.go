package terminalapi

import (
	"net/http"

	"studio-engine/internal/api"
	"studio-engine/internal/httpapi"
	"studio-engine/internal/pyjson"
	"studio-engine/internal/terminal/creds"
	"studio-engine/internal/terminal/saved"
)

// Remembered passwords and passphrases (TERM-13) live in Credential Manager under the open
// project and the saved session. Deleting a session or its folder deletes them; Undo of that
// delete brings the session back but not its password, which is asked for again.

func (a *Area) secretRoutes() []api.Route {
	return []api.Route{
		{Method: http.MethodDelete, Pattern: Prefix + "/saved/sessions/{id}/secret", Handler: httpapi.Handle(a.forgetSecret)},
	}
}

// forgetSecret removes a session's remembered password ("Forget password" in the dialog).
func (a *Area) forgetSecret(w http.ResponseWriter, r *http.Request) error {
	a.forget(r.PathValue("id"))
	httpapi.WriteJSON(w, http.StatusOK, pyjson.NewObject().Set("forgotten", true))
	return nil
}

// secretName is the Credential Manager entry of saved session id in the open project.
func (a *Area) secretName(id string) string {
	project, _ := a.projects.Current().Get("id")
	text, _ := project.(string)
	return creds.Name(text, id)
}

func (a *Area) forget(ids ...string) {
	for _, id := range ids {
		if name := a.secretName(id); name != "" {
			_ = a.secrets.Delete(name)
		}
	}
}

// rememberable is the entry an opened session may use: only a session saved in the open
// project and opened unchanged (same protocol, address, user and key file), so a password is
// never sent to a host it was not typed for.
func (a *Area) rememberable(opened saved.Session) string {
	if opened.ID == "" {
		return ""
	}
	checked, err := saved.Check(opened)
	if err != nil {
		return ""
	}
	_, entries := saved.Read(a.projects.Terminal())
	for _, entry := range entries {
		stored := entry.Session
		if entry.Problem != "" || stored.ID != opened.ID {
			continue
		}
		if stored.Protocol == checked.Protocol && stored.Target() == checked.Target() && stored.User == checked.User &&
			stored.Auth == checked.Auth && stored.KeyFile == checked.KeyFile && stored.Card == checked.Card {
			return a.secretName(opened.ID)
		}
	}
	return ""
}

// sessionsIn lists the ids of the sessions saved in folder.
func sessionsIn(section *pyjson.Object, folder string) []string {
	_, entries := saved.Read(section)
	var ids []string
	for _, entry := range entries {
		in, id := entry.Session.Folder, entry.Session.ID
		if entry.Problem != "" {
			value, _ := entry.Stored.Get("folder")
			in, _ = value.(string)
			value, _ = entry.Stored.Get("id")
			id, _ = value.(string)
		}
		if in == folder && id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}
