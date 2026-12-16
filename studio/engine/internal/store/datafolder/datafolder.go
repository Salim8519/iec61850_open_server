// Package datafolder is where ScadaBench keeps the open project, its settings and its logs
// (ADR-0157): one folder, %LOCALAPPDATA%\ScadaBench\data, whichever way it was started. The
// installed app, the portable exe and development used to keep separate folders, so each
// reopened its own last project and the app seemed to forget which project was open. A
// folder they used before is adopted once: its work is copied, never moved or deleted.
package datafolder

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// AdoptEnv names an older data folder for the engine to adopt at start; the portable exe
// sets it to the ScadaBench-data folder beside itself.
const AdoptEnv = "SCADABENCH_ADOPT_DATA"

// The user's work and settings in a data folder (store/projectfile, autosave, settings and
// recovery names; datafolder_test.go checks they agree). Logs, caches, the window's browser
// profile and staged programs are not work and are not copied, except runs.jsonl, the run
// history the licence's clock check reads.
var (
	workNames = []string{"autosave.scadabench", "autosave.subsim", "autosave.journal"}
	keptNames = []string{"preferences.json", "tool-settings.json", "recovery", "snmp", "terminal",
		filepath.Join("logs", "runs.jsonl")}
)

// Default is %LOCALAPPDATA%\ScadaBench\data, or "" where LOCALAPPDATA is not set (not
// Windows): the caller then keeps its own folder.
func Default() string {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return ""
	}
	return filepath.Join(local, "ScadaBench", "data")
}

// HasWork says folder holds a working project (or a journal of one).
func HasWork(folder string) bool {
	for _, name := range workNames {
		if _, err := os.Stat(filepath.Join(folder, name)); err == nil {
			return true
		}
	}
	return false
}

// Adopt copies the work and settings of legacy into target when target has no working project
// and legacy has one; it answers whether it copied. Nothing in target is replaced and nothing
// in legacy changes. The caller holds both folders' leases, so no engine writes either one.
func Adopt(target, legacy string) (bool, error) {
	if legacy == "" || sameFolder(target, legacy) || HasWork(target) || !HasWork(legacy) {
		return false, nil
	}
	for _, name := range append(append([]string{}, workNames...), keptNames...) {
		if err := copyTree(filepath.Join(legacy, name), filepath.Join(target, name)); err != nil {
			return false, err
		}
	}
	return true, nil
}

func sameFolder(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	return errA == nil && errB == nil && filepath.Clean(absA) == filepath.Clean(absB)
}

// copyTree copies a file or a folder's files to target, skipping what target already has.
// A missing source is nothing to copy.
func copyTree(source, target string) error {
	info, err := os.Stat(source)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return copyFile(source, target)
	}
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !entry.Type().IsRegular() {
			return err
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		return copyFile(path, filepath.Join(target, relative))
	})
}

// copyFile writes source to target through a temporary file renamed in, unless target exists.
func copyFile(source, target string) error {
	if _, err := os.Lstat(target); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.CreateTemp(filepath.Dir(target), ".adopt-*.tmp")
	if err != nil {
		return err
	}
	temporary := out.Name()
	_, err = io.Copy(out, in)
	if err == nil {
		err = out.Sync()
	}
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(temporary, target)
	}
	if err != nil {
		_ = os.Remove(temporary)
	}
	return err
}
