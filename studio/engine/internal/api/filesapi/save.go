package filesapi

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"studio-engine/internal/apperr"
	"studio-engine/internal/filedialog"
	"studio-engine/internal/httpapi"
	"studio-engine/internal/pyjson"
)

// saveRequest is POST /files/save-project's body: the suggested file name.
type saveRequest struct {
	Name string `json:"name"`
}

// saveProject is POST /files/save-project: File › Save as… through the Windows Save window.
// The engine writes the same file GET /project/download gives, beside the chosen name first
// and then renamed onto it, so a failed write never leaves half a project. It answers
// {"saved": false} when the user cancelled, else {"saved": true, "name": file name}. Like the
// download it saves a copy: the open project and its saved state do not change.
func (a *Area) saveProject(w http.ResponseWriter, r *http.Request) error {
	var body saveRequest
	if err := readBody(r, &body); err != nil {
		return err
	}
	if a.dialogs.Save == nil {
		return apperr.New(unavailableText)
	}
	name := filedialog.CleanFileName(body.Name)
	if name == "" {
		name = "substation.scadabench"
	}
	path, err := a.dialogs.Save(filedialog.Options{Title: "Save a copy of the project", Kind: "ScadaBench project",
		Patterns: []string{".scadabench"}, FileName: name, DefaultExt: "scadabench"})
	if err != nil {
		return windowError(err)
	}
	if path == "" {
		httpapi.WriteJSON(w, http.StatusOK, pyjson.NewObject().Set("saved", false))
		return nil
	}
	payload, err := a.projects.Export()
	if err != nil {
		return err
	}
	if err := writeCopy(path, payload); err != nil {
		return apperr.New(fmt.Sprintf("ScadaBench could not save %s there: %s. Choose another folder and try again.",
			filepath.Base(path), reason(err)))
	}
	httpapi.WriteJSON(w, http.StatusOK, pyjson.NewObject().Set("saved", true).Set("name", filepath.Base(path)))
	return nil
}

// writeCopy writes data to a temporary file in path's folder, flushes it to the disk and
// renames it onto path (replacing a file the user agreed to replace). Nothing is left behind
// when a step fails.
func writeCopy(path string, data []byte) error {
	temporary, err := os.CreateTemp(filepath.Dir(path), ".scadabench-*.tmp")
	if err != nil {
		return err
	}
	name := temporary.Name()
	_, err = temporary.Write(data)
	if err == nil {
		err = temporary.Sync()
	}
	if closeErr := temporary.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(name, path)
	}
	if err != nil {
		_ = os.Remove(name)
	}
	return err
}
