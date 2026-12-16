package filesapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"studio-engine/internal/filedialog"
)

type project []byte

func (p project) Export() ([]byte, error) { return p, nil }

func serve(t *testing.T, area *Area, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	for _, route := range area.Routes() {
		if route.Method == method && route.Pattern == path {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(method, path, strings.NewReader(body))
			request.Header.Set("Content-Type", "application/json")
			route.Handler.ServeHTTP(recorder, request)
			return recorder
		}
	}
	t.Fatalf("no route %s %s", method, path)
	return nil
}

func errorText(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()
	var answer struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(recorder.Body.Bytes(), &answer)
	return answer.Error
}

func TestPlacesSaysWhetherWindowsAndTheDataFolder(t *testing.T) {
	folder := t.TempDir()
	area := New(Dialogs{Available: func() bool { return true }}, project(nil), folder)
	recorder := serve(t, area, "GET", Prefix, "")
	var answer struct {
		Dialogs    bool   `json:"dialogs"`
		DataFolder string `json:"data_folder"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil || !answer.Dialogs || answer.DataFolder != folder {
		t.Fatalf("places = %s (%v)", recorder.Body.String(), err)
	}
	recorder = serve(t, New(Dialogs{}, project(nil), folder), "GET", Prefix, "")
	if !strings.Contains(recorder.Body.String(), `"dialogs":false`) {
		t.Fatalf("no windows = %s", recorder.Body.String())
	}
}

func TestOpenAnswersThePickedFilesInOrder(t *testing.T) {
	folder := t.TempDir()
	first, second := filepath.Join(folder, "محطة 1.scd"), filepath.Join(folder, `b"q.cid`)
	_ = os.WriteFile(first, []byte("<SCL one/>"), 0o600)
	_ = os.WriteFile(second, []byte("<SCL two/>"), 0o600)
	var asked filedialog.Options
	area := New(Dialogs{Open: func(options filedialog.Options) ([]string, error) {
		asked = options
		return []string{first, second}, nil
	}}, project(nil), folder)
	recorder := serve(t, area, "POST", Prefix+"/open", `{"title":"Open CID\nfile","accept":".scd,text/xml,.CID","multiple":true}`)
	if recorder.Code != http.StatusOK || asked.Title != "Open CIDfile" || !asked.Multiple ||
		strings.Join(asked.Patterns, ",") != ".scd,.cid" {
		t.Fatalf("open = %d, asked %+v", recorder.Code, asked)
	}
	_, params, err := mime.ParseMediaType(recorder.Header().Get("Content-Type"))
	if err != nil {
		t.Fatal(err)
	}
	form, err := multipart.NewReader(bytes.NewReader(recorder.Body.Bytes()), params["boundary"]).ReadForm(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	_ = json.Unmarshal([]byte(form.Value["names"][0]), &names)
	if len(names) != 2 || names[0] != "محطة 1.scd" || names[1] != `b"q.cid` || len(form.File["file"]) != 2 {
		t.Fatalf("names %v, %d files", names, len(form.File["file"]))
	}
	part, _ := form.File["file"][1].Open()
	data, _ := io.ReadAll(part)
	if string(data) != "<SCL two/>" {
		t.Fatalf("second file = %q", data)
	}
}

func TestOpenCancelledIsNoContent(t *testing.T) {
	area := New(Dialogs{Open: func(filedialog.Options) ([]string, error) { return nil, nil }}, project(nil), t.TempDir())
	if recorder := serve(t, area, "POST", Prefix+"/open", ""); recorder.Code != http.StatusNoContent || recorder.Body.Len() != 0 {
		t.Fatalf("cancel = %d %q", recorder.Code, recorder.Body.String())
	}
}

func TestOpenSaysWhyNothingCameBack(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "gone.scd")
	cases := []struct {
		err    error
		paths  []string
		status int
		text   string
	}{
		{filedialog.ErrBusy, nil, http.StatusConflict, "already open"},
		{filedialog.ErrTooManyFiles, nil, http.StatusBadRequest, "Pick fewer files"},
		{errors.New("the Windows file window stopped with error 0x0002"), nil, http.StatusBadRequest, "could not be shown (the Windows"},
		{nil, []string{missing}, http.StatusBadRequest, "could not read gone.scd: "},
		{nil, []string{filepath.Dir(missing)}, http.StatusBadRequest, "is a folder"},
	}
	for _, test := range cases {
		area := New(Dialogs{Open: func(filedialog.Options) ([]string, error) { return test.paths, test.err }}, project(nil), "")
		recorder := serve(t, area, "POST", Prefix+"/open", "{}")
		if recorder.Code != test.status || !strings.Contains(errorText(t, recorder), test.text) {
			t.Fatalf("%v: %d %s", test.err, recorder.Code, recorder.Body.String())
		}
	}
	area := New(Dialogs{}, project(nil), "")
	if recorder := serve(t, area, "POST", Prefix+"/open", "{"); recorder.Code != http.StatusBadRequest {
		t.Fatalf("bad JSON = %d", recorder.Code)
	}
}

func TestSaveProjectWritesTheCopyWhereTheUserChose(t *testing.T) {
	folder := t.TempDir()
	target := filepath.Join(folder, "Bay 1.scadabench")
	_ = os.WriteFile(target, []byte("older copy"), 0o600)
	var asked filedialog.Options
	area := New(Dialogs{Save: func(options filedialog.Options) (string, error) {
		asked = options
		return target, nil
	}}, project("PK project"), folder)
	recorder := serve(t, area, "POST", Prefix+"/save-project", `{"name":"Bay: 1.scadabench"}`)
	data, _ := os.ReadFile(target)
	if recorder.Code != http.StatusOK || string(data) != "PK project" || asked.FileName != "Bay 1.scadabench" ||
		asked.DefaultExt != "scadabench" || !strings.Contains(recorder.Body.String(), `"name":"Bay 1.scadabench"`) {
		t.Fatalf("save = %d %s, file %q, asked %+v", recorder.Code, recorder.Body.String(), data, asked)
	}
	if entries, _ := os.ReadDir(folder); len(entries) != 1 {
		t.Fatalf("a temporary file was left: %v", entries)
	}
}

func TestSaveProjectCancelledOrRefused(t *testing.T) {
	area := New(Dialogs{Save: func(filedialog.Options) (string, error) { return "", nil }}, project("PK"), "")
	if recorder := serve(t, area, "POST", Prefix+"/save-project", "{}"); !strings.Contains(recorder.Body.String(), `"saved":false`) {
		t.Fatalf("cancel = %s", recorder.Body.String())
	}
	nowhere := filepath.Join(t.TempDir(), "missing folder", "x.scadabench")
	area = New(Dialogs{Save: func(filedialog.Options) (string, error) { return nowhere, nil }}, project("PK"), "")
	recorder := serve(t, area, "POST", Prefix+"/save-project", "{}")
	if recorder.Code != http.StatusBadRequest || !strings.Contains(errorText(t, recorder), "could not save x.scadabench there: ") {
		t.Fatalf("refused = %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestGoOnly(t *testing.T) {
	if !GoOnly("GET /api/v1/files") || !GoOnly("POST /api/v1/files/open") || GoOnly("GET /api/v1/filesystem") {
		t.Fatal("GoOnly covers exactly /api/v1/files")
	}
}
