// Package terminalapi serves the Go-only Terminal tool (ADR-0154) under /api/v1/terminal:
// the tab list, opening and closing tabs, socket tokens, and the WebSocket that carries a
// tab's frames, and the sessions saved in the open project and their remembered passwords. Every route passes
// the shared security order first (403, 401, 402); the socket also needs a one-time token and an exact same-origin Origin (TERM-60). The frozen
// Python engine answers these routes 404, so the page hides the tool.
package terminalapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"studio-engine/internal/api"
	"studio-engine/internal/apperr"
	"studio-engine/internal/httpapi"
	"studio-engine/internal/pyjson"
	"studio-engine/internal/terminal/creds"
	"studio-engine/internal/terminal/manager"
	"studio-engine/internal/terminal/saved"
	"studio-engine/internal/terminal/session"
)

// Prefix starts every route of this area.
const Prefix = "/api/v1/terminal"

// Area is the Terminal tool's routes.
type Area struct {
	tabs        *manager.Manager
	projects    Projects
	secrets     creds.Store
	adminOrigin string     // the dev page's origin; "" in the packaged app (same origin only)
	ports       PortLister // serial ports; nil lists none
}

// New returns the area. secrets keeps remembered passwords; adminOrigin is the engine's
// AdminOrigin.
func New(tabs *manager.Manager, projects Projects, secrets creds.Store, adminOrigin string) *Area {
	return &Area{tabs: tabs, projects: projects, secrets: secrets, adminOrigin: strings.TrimRight(adminOrigin, "/")}
}

// GoOnly reports whether a route key ("GET /api/v1/...") belongs to this area.
func GoOnly(key string) bool {
	_, pattern, _ := strings.Cut(key, " ")
	return pattern == Prefix || strings.HasPrefix(pattern, Prefix+"/")
}

// Routes lists every route of the tool.
func (a *Area) Routes() []api.Route {
	return append([]api.Route{
		{Method: http.MethodGet, Pattern: Prefix + "/tabs", Handler: httpapi.Handle(a.list)},
		{Method: http.MethodPost, Pattern: Prefix + "/tabs", Handler: httpapi.Handle(a.open)},
		{Method: http.MethodPost, Pattern: Prefix + "/tabs/{tab_id}/attach", Handler: httpapi.Handle(a.attach)},
		{Method: http.MethodDelete, Pattern: Prefix + "/tabs/{tab_id}", Handler: httpapi.Handle(a.close)},
		{Method: http.MethodGet, Pattern: Prefix + "/socket", Handler: http.HandlerFunc(a.socket)},
	}, append(append(a.savedRoutes(), a.secretRoutes()...), a.portRoutes()...)...)
}

func (a *Area) list(w http.ResponseWriter, _ *http.Request) error {
	infos := a.tabs.Tabs()
	tabs := make([]any, len(infos))
	for index, info := range infos {
		tabs[index] = infoObject(info)
	}
	protocols := []any{}
	for _, protocol := range a.tabs.Protocols() {
		protocols = append(protocols, protocol)
	}
	httpapi.WriteJSON(w, http.StatusOK, pyjson.NewObject().Set("tabs", tabs).Set("protocols", protocols))
	return nil
}

// open is POST {"session": {...}}: a saved session or one typed for Connect without saving.
func (a *Area) open(w http.ResponseWriter, r *http.Request) error {
	raw, err := httpapi.ReadBody(r)
	if err != nil {
		return err
	}
	var body struct {
		Session *saved.Session `json:"session"`
	}
	if json.Unmarshal(raw, &body) != nil || body.Session == nil {
		return apperr.New(`Send {"session": {"protocol", "host", "port", ...}}`)
	}
	body.Session.SecretName = a.rememberable(*body.Session)
	opened, err := a.tabs.Open(*body.Session)
	if err != nil {
		return openError(err)
	}
	httpapi.WriteJSON(w, http.StatusCreated, pyjson.NewObject().Set("tab", infoObject(opened.Tab)).
		Set("token", opened.Token))
	return nil
}

func openError(err error) error {
	var input manager.InputError
	switch {
	case errors.As(err, &input):
		return apperr.New(err.Error())
	case errors.Is(err, manager.ErrTooManyTab):
		return apperr.Coded(err.Error(), "conflict")
	}
	return apperr.RuntimeError(err.Error())
}

// attach is a new socket token for an open tab (a page reload).
func (a *Area) attach(w http.ResponseWriter, r *http.Request) error {
	token, err := a.tabs.Grant(r.PathValue("tab_id"))
	if err != nil {
		return &httpapi.HTTPError{Code: http.StatusNotFound, Description: err.Error()}
	}
	httpapi.WriteJSON(w, http.StatusOK, pyjson.NewObject().Set("token", token))
	return nil
}

func (a *Area) close(w http.ResponseWriter, r *http.Request) error {
	if err := a.tabs.Close(r.PathValue("tab_id")); err != nil {
		return &httpapi.HTTPError{Code: http.StatusNotFound, Description: err.Error()}
	}
	httpapi.WriteJSON(w, http.StatusOK, pyjson.NewObject().Set("closed", true))
	return nil
}

func infoObject(info session.Info) *pyjson.Object {
	return pyjson.NewObject().Set("id", info.ID).Set("name", info.Name).Set("protocol", info.Protocol).
		Set("address", info.Address).Set("state", info.State).Set("reason", info.Reason).Set("words", info.Words).
		Set("epoch", int64(info.Epoch)).Set("seq", int64(info.Seq)).Set("view_only", info.ViewOnly).Set("attached", info.Attached).
		Set("detail", pyjson.NewObject().Set("text", info.Detail.Text).Set("weak", info.Detail.Weak))
}
