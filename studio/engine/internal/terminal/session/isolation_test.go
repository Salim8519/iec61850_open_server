package session

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TERM-52: terminal bytes never pass through the event bus, the push stream or a log: the
// session package (and the frame and key packages it uses) cannot even reach them. Nor can it
// reach the IED runtime, so a failing tab cannot stop a run (TERM-21).
func TestBytesStayOffTheEventBus(t *testing.T) {
	forbidden := []string{"studio-engine/internal/events", "studio-engine/internal/push", "log", "log/slog",
		"studio-engine/internal/httpapi", "net/http", "studio-engine/internal/runtime"}
	for _, dir := range []string{".", "../wire", "../keys"} {
		files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, spec := range parsed.Imports {
				path, _ := strconv.Unquote(spec.Path.Value)
				for _, bad := range forbidden {
					if path == bad {
						t.Errorf("%s imports %s", file, path)
					}
				}
			}
		}
	}
	if _, err := os.Stat("session.go"); err != nil {
		t.Fatal("run from the package folder")
	}
}
