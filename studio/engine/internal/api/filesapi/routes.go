// Package filesapi serves the Go-only file routes (ADR-0156, ADR-0157): whether the engine can
// show the Windows Open and Save windows itself, the app's data folder, picking files through
// the Open window, and saving a copy of the project through the Save window. A company policy
// can switch the browser's file chooser off; these windows belong to the engine, so Open and
// Save as… keep working there. The frozen Python engine answers 404 and the page keeps the
// browser's chooser.
package filesapi

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"studio-engine/internal/api"
	"studio-engine/internal/apperr"
	"studio-engine/internal/filedialog"
	"studio-engine/internal/httpapi"
	"studio-engine/internal/pyjson"
)

// Prefix starts every route of this area.
const Prefix = "/api/v1/files"

// Dialogs shows the windows (filedialog's functions; tests give fakes).
type Dialogs struct {
	Available func() bool
	Open      func(filedialog.Options) ([]string, error)
	Save      func(filedialog.Options) (string, error)
}

// System is this computer's windows.
func System() Dialogs {
	return Dialogs{Available: filedialog.Available, Open: filedialog.Open, Save: filedialog.Save}
}

// Projects gives the project file Save as… writes (the same bytes as GET /project/download).
type Projects interface {
	Export() ([]byte, error)
}

// Area is the file routes.
type Area struct {
	dialogs  Dialogs
	projects Projects
	data     string
}

// New returns the area; dataDir is the app's data folder, shown in Settings.
func New(dialogs Dialogs, projects Projects, dataDir string) *Area {
	if absolute, err := filepath.Abs(dataDir); err == nil {
		dataDir = absolute
	}
	return &Area{dialogs: dialogs, projects: projects, data: dataDir}
}

// GoOnly reports whether a route key ("GET /api/v1/...") belongs to this area.
func GoOnly(key string) bool {
	_, pattern, _ := strings.Cut(key, " ")
	return pattern == Prefix || strings.HasPrefix(pattern, Prefix+"/")
}

// Routes lists the area's routes.
func (a *Area) Routes() []api.Route {
	return []api.Route{
		{Method: http.MethodGet, Pattern: Prefix, Handler: httpapi.Handle(a.places)},
		{Method: http.MethodPost, Pattern: Prefix + "/open", Handler: httpapi.Handle(a.open)},
		{Method: http.MethodPost, Pattern: Prefix + "/save-project", Handler: httpapi.Handle(a.saveProject)},
	}
}

// places is GET /files: {"dialogs": the engine shows the windows, "data_folder": path}.
func (a *Area) places(w http.ResponseWriter, _ *http.Request) error {
	available := a.dialogs.Available != nil && a.dialogs.Available()
	httpapi.WriteJSON(w, http.StatusOK, pyjson.NewObject().Set("dialogs", available).Set("data_folder", a.data))
	return nil
}

// readBody decodes a small JSON body into into; an empty body leaves it as it is.
func readBody(r *http.Request, into any) error {
	raw, err := httpapi.ReadBody(r)
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return nil
	}
	if json.Unmarshal(raw, into) != nil {
		return httpapi.ErrBadRequest
	}
	return nil
}

// Words for what went wrong with a window.
const (
	busyText        = "A Windows file window is already open. Pick the file there or close it, then try again."
	unavailableText = "This computer cannot show the Windows file window."
	tooManyText     = "Too many files were picked at once. Pick fewer files and try again."
)

// windowError turns a filedialog error into words the page shows.
func windowError(err error) error {
	switch {
	case errors.Is(err, filedialog.ErrBusy):
		return apperr.Coded(busyText, "conflict")
	case errors.Is(err, filedialog.ErrUnavailable):
		return apperr.New(unavailableText)
	case errors.Is(err, filedialog.ErrTooManyFiles):
		return apperr.New(tooManyText)
	}
	return apperr.New("The Windows file window could not be shown (" + err.Error() + "). Try again.")
}

// reason is the system's words for a file error without the path, as a sentence.
func reason(err error) string {
	var path *fs.PathError
	var link *os.LinkError
	switch {
	case errors.As(err, &path):
		err = path.Err
	case errors.As(err, &link):
		err = link.Err
	}
	text := strings.TrimRight(strings.TrimSpace(err.Error()), ".")
	if text == "" {
		return "unknown error"
	}
	runes := []rune(text)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}
