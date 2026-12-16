package filesapi

import (
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	"studio-engine/internal/apperr"
	"studio-engine/internal/filedialog"
	"studio-engine/internal/httpapi"
)

// openRequest is POST /files/open's body: the window's title, the <input accept> list and
// whether several files may be picked.
type openRequest struct {
	Title    string `json:"title"`
	Accept   string `json:"accept"`
	Multiple bool   `json:"multiple"`
}

// picked is one file read from the disk.
type picked struct {
	name string
	data []byte
}

// open is POST /files/open: the Windows Open window. The picked files come back as
// multipart/form-data: a "names" field (JSON list, so any name survives) and one "file" part
// per name in the same order. A cancel answers 204. The page hands the files to the same code
// the browser's chooser feeds, so opening and importing do not change.
func (a *Area) open(w http.ResponseWriter, r *http.Request) error {
	var body openRequest
	if err := readBody(r, &body); err != nil {
		return err
	}
	if a.dialogs.Open == nil {
		return apperr.New(unavailableText)
	}
	title := filedialog.CleanText(body.Title, 120)
	if title == "" {
		title = "Open"
	}
	paths, err := a.dialogs.Open(filedialog.Options{Title: title, Kind: "Supported files",
		Patterns: filedialog.Patterns(body.Accept), Multiple: body.Multiple})
	if err != nil {
		return windowError(err)
	}
	if len(paths) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
	files, err := readPicked(paths)
	if err != nil {
		return err
	}
	return writeFiles(w, files)
}

// readPicked reads every picked file, refusing what the upload limit (1 GiB in all) refuses.
func readPicked(paths []string) ([]picked, error) {
	files := make([]picked, 0, len(paths))
	var total int64
	for _, path := range paths {
		name := filepath.Base(path)
		info, err := os.Stat(path)
		if err == nil && info.IsDir() {
			return nil, apperr.New(name + " is a folder. Pick a file.")
		}
		if err == nil {
			total += info.Size()
			if total > httpapi.MaxContentLength {
				return nil, apperr.New(name + " is too large: ScadaBench opens at most 1 GB at a time.")
			}
		}
		data, readErr := os.ReadFile(path)
		if err == nil {
			err = readErr
		}
		if err != nil {
			return nil, apperr.New(fmt.Sprintf("ScadaBench could not read %s: %s.", name, reason(err)))
		}
		files = append(files, picked{name: name, data: data})
	}
	return files, nil
}

// writeFiles answers the files as multipart/form-data (Response.formData() in the page).
func writeFiles(w http.ResponseWriter, files []picked) error {
	names := make([]string, len(files))
	for index, file := range files {
		names[index] = file.name
	}
	list, err := json.Marshal(names)
	if err != nil {
		return err
	}
	writer := multipart.NewWriter(w)
	w.Header().Set("Content-Type", writer.FormDataContentType())
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if err := writer.WriteField("names", string(list)); err != nil {
		return nil // the page went away; nothing more can be said
	}
	for index, file := range files {
		part, err := writer.CreateFormFile("file", fmt.Sprintf("file%d", index+1))
		if err != nil {
			return nil
		}
		if _, err := part.Write(file.data); err != nil {
			return nil
		}
	}
	_ = writer.Close()
	return nil
}
