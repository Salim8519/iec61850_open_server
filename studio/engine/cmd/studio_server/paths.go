package main

import (
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"studio-engine/internal/desktop"
	"studio-engine/internal/launcher"
	"studio-engine/internal/store/datafolder"
)

type paths struct {
	data     string
	legacy   []string // older data folders adopted into data at start (ADR-0157)
	frontend string
	native   string // folder of studio_ied.exe and the other native programs
	schemas  string // folder holding SCL2003, SCL2007B and SCL2007B4
	version  string
}

// version is set by the packaged build (-ldflags "-X main.version=0.1.15"); development
// reads studio_app/version.py, the single source of the version.
var version = ""

// resolvePaths: --data-dir wins; otherwise %LOCALAPPDATA%\ScadaBench\data for every launch
// (ADR-0157; Python's Settings.defaults preferred a "data" folder beside the executable, so
// each copy kept its own last project), adopting such a folder and the one the portable exe
// names in SCADABENCH_ADOPT_DATA; without LOCALAPPDATA the folder beside the executable. The frontend is frontend.pak or the
// frontend folder in the resource folder, else the source tree's studio/frontend/dist. The
// native folder is --native-exe's folder, else "native" in the resource folder, else the
// source tree's studio/native/build/Release. The resource folder is "_internal" beside the
// executable in the packaged layout (ADR-0083, as PyInstaller's), else the executable's own.
func resolvePaths(options launcher.Options) paths {
	executable, _ := os.Executable()
	folder := resourceFolder(filepath.Dir(executable))
	result := paths{data: options.DataDir}
	if result.data == "" {
		beside := filepath.Join(filepath.Dir(executable), "data")
		if result.data = datafolder.Default(); result.data == "" {
			result.data = beside
		} else {
			result.legacy = append(result.legacy, beside)
		}
	}
	result.legacy = append(result.legacy, adoptNamed()...)
	result.frontend = first(append([]string{filepath.Join(folder, "frontend.pak"), filepath.Join(folder, "frontend")},
		upward(folder, filepath.Join("frontend", "dist"))...))
	if options.NativeExe != "" {
		result.native = filepath.Dir(options.NativeExe)
	} else if found := first(append([]string{filepath.Join(folder, "native", "studio_ied.exe")},
		upward(folder, filepath.Join("native", "build", "Release", "studio_ied.exe"))...)); found != "" {
		result.native = filepath.Dir(found)
	} else {
		result.native = filepath.Join(folder, "native")
	}
	// A development binary built outside the tree (go build -o <temp>) finds the bundled
	// XSDs from the working directory.
	working, _ := os.Getwd()
	if found := first(append(append([]string{filepath.Join(folder, "schemas", "SCL2007B4")},
		upward(folder, filepath.Join("schemas", "SCL2007B4"))...),
		upward(working, filepath.Join("studio", "schemas", "SCL2007B4"))...)); found != "" {
		result.schemas = filepath.Dir(found)
	}
	result.version = version
	if result.version == "" {
		result.version = sourceVersion(folder)
	}
	return result
}

// resourceFolder is folder/_internal when it holds the packaged resources, else folder.
func resourceFolder(folder string) string {
	internal := filepath.Join(folder, "_internal")
	if info, err := os.Stat(filepath.Join(internal, "native")); err == nil && info.IsDir() {
		return internal
	}
	return folder
}

// upward lists folder/relative for folder and each of its parents.
func upward(folder, relative string) []string {
	var candidates []string
	for dir := folder; ; dir = filepath.Dir(dir) {
		candidates = append(candidates, filepath.Join(dir, relative))
		if filepath.Dir(dir) == dir {
			return candidates
		}
	}
}

// first returns the first existing path, or "".
func first(candidates []string) string {
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return ""
}

var versionLine = regexp.MustCompile(`(?m)^__version__\s*=\s*"([^"]+)"`)

// sourceVersion reads __version__ from backend/studio_app/version.py above folder.
func sourceVersion(folder string) string {
	file := first(upward(folder, filepath.Join("backend", "studio_app", "version.py")))
	if file == "" {
		return "0.0.0+dev"
	}
	data, err := os.ReadFile(file)
	if match := versionLine.FindSubmatch(data); err == nil && match != nil {
		return string(match[1])
	}
	return "0.0.0+dev"
}

// frontendReady is entrypoint.frontend_ready: a TCP connection to the Vite address within
// timeout, retried every 0.25 s.
func frontendReady(address string, timeout time.Duration) bool {
	parsed, err := url.Parse(address)
	if err != nil {
		return false
	}
	port := parsed.Port()
	if port == "" {
		port = "80"
		if parsed.Scheme == "https" {
			port = "443"
		}
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		connection, err := net.DialTimeout("tcp", net.JoinHostPort(parsed.Hostname(), port), time.Second)
		if err == nil {
			_ = connection.Close()
			return true
		}
		time.Sleep(250 * time.Millisecond)
	}
	return false
}

// adoptLegacy copies an older data folder's project and settings into paths.data once, when
// paths.data has no project yet (ADR-0157). The data folder's lease is held; an older folder
// another ScadaBench still runs on is left for a later start. Logged, never fatal: at worst
// the app starts with an empty project and the old folder is untouched.
func adoptLegacy(paths paths, log *desktop.Logger) {
	for _, legacy := range paths.legacy {
		if datafolder.HasWork(paths.data) {
			return
		}
		if !datafolder.HasWork(legacy) {
			continue
		}
		lease, err := launcher.AcquireLease(legacy)
		if err != nil {
			log.Warning("studio_app.launcher.data_folder", "Did not copy the project of the older data folder %s yet: %v", legacy, err)
			continue
		}
		adopted, err := datafolder.Adopt(paths.data, legacy)
		lease.Release()
		if err != nil {
			log.Warning("studio_app.launcher.data_folder", "Could not copy the project of the older data folder %s: %v", legacy, err)
		} else if adopted {
			log.Info("studio_app.launcher.data_folder", "Copied the project and settings of %s into %s; the older folder is unchanged.", legacy, paths.data)
		}
	}
}

// adoptNamed is the older folder SCADABENCH_ADOPT_DATA names (the portable exe's and
// development's former folders), if any.
func adoptNamed() []string {
	if named := os.Getenv(datafolder.AdoptEnv); named != "" {
		return []string{named}
	}
	return nil
}
