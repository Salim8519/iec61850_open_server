// Package filedialog shows the Windows Open and Save windows from the engine itself
// (ADR-0156). A company policy that turns off the browser's file chooser
// (AllowFileSelectionDialogs) silently stops <input type="file">, so ScadaBench asks the
// engine instead: these are the standard Windows windows, which browser policies do not
// reach. One window is open at a time. Other systems have none: Available is false there.
package filedialog

import (
	"errors"
	"regexp"
	"strings"
	"sync"
	"unicode"
	"unicode/utf16"
)

// Options describe one window.
type Options struct {
	Title      string   // the window's title
	Kind       string   // the name of the file types, "CID, SCD or project files"
	Patterns   []string // extensions with their dot (".cid"); empty lists every file
	Multiple   bool     // Open only: several files may be picked
	FileName   string   // Save only: the suggested name
	DefaultExt string   // Save only: added when the typed name has none ("scadabench")
}

// Errors the caller turns into words.
var (
	ErrBusy         = errors.New("a Windows file window is already open")
	ErrUnavailable  = errors.New("this computer has no Windows file window")
	ErrTooManyFiles = errors.New("too many files were picked at once")
)

var busy sync.Mutex

// Available says the engine can show the windows (Windows with comdlg32).
func Available() bool { return available() }

// Open shows the Open window and answers the picked paths; none when the user cancelled.
func Open(options Options) ([]string, error) {
	if !busy.TryLock() {
		return nil, ErrBusy
	}
	defer busy.Unlock()
	return open(options)
}

// Save shows the Save window and answers the chosen path; "" when the user cancelled.
func Save(options Options) (string, error) {
	if !busy.TryLock() {
		return "", ErrBusy
	}
	defer busy.Unlock()
	return save(options)
}

var extension = regexp.MustCompile(`^\.[A-Za-z0-9]{1,16}$`)

// Patterns reads an <input accept> list (".cid,.scd,text/csv") into its extensions, lower
// case and once each; MIME types and anything else are left out.
func Patterns(accept string) []string {
	var patterns []string
	seen := map[string]bool{}
	for _, item := range strings.Split(accept, ",") {
		item = strings.ToLower(strings.TrimSpace(item))
		if extension.MatchString(item) && !seen[item] {
			seen[item] = true
			patterns = append(patterns, item)
		}
	}
	return patterns
}

// filterText is the window's type list: the named types first, then every file. Parts are
// separated by NUL as lpstrFilter wants; encodeUTF16 adds the final NUL.
func filterText(options Options) string {
	all := "All files (*.*)\x00*.*\x00"
	if len(options.Patterns) == 0 {
		return all
	}
	globs := make([]string, len(options.Patterns))
	for index, pattern := range options.Patterns {
		globs[index] = "*" + pattern
	}
	kind := CleanText(options.Kind, 80)
	if kind == "" {
		kind = "Files"
	}
	list := strings.Join(globs, ";")
	return kind + " (" + list + ")\x00" + list + "\x00" + all
}

// CleanText drops control characters and NUL and keeps at most limit runes.
func CleanText(text string, limit int) string {
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, text)
	runes := []rune(strings.TrimSpace(text))
	if len(runes) > limit {
		runes = runes[:limit]
	}
	return strings.TrimSpace(string(runes))
}

// CleanFileName is a suggested name Windows accepts: characters it refuses become spaces.
func CleanFileName(name string) string {
	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) || unicode.IsControl(r) {
			return ' '
		}
		return r
	}, name)
	return strings.TrimRight(CleanText(strings.Join(strings.Fields(name), " "), 200), ". ")
}

// encodeUTF16 is text (NULs kept) as UTF-16 with a closing NUL.
func encodeUTF16(text string) []uint16 {
	return append(utf16.Encode([]rune(text)), 0)
}

// splitSelection reads the Open window's answer: one full path, or (several files) the
// folder followed by the names, each ended by NUL and the list by a second NUL.
func splitSelection(buffer []uint16) []string {
	var parts []string
	start := 0
	for index, unit := range buffer {
		if unit != 0 {
			continue
		}
		if index == start {
			break
		}
		parts = append(parts, string(utf16.Decode(buffer[start:index])))
		start = index + 1
	}
	if len(parts) <= 1 {
		return parts
	}
	folder := strings.TrimRight(parts[0], `\`)
	paths := make([]string, 0, len(parts)-1)
	for _, name := range parts[1:] {
		paths = append(paths, folder+`\`+name)
	}
	return paths
}
