package filedialog

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestPatternsKeepOnlyExtensions(t *testing.T) {
	got := Patterns(" .CID,.icd, text/csv,.scd,.cid,application/vnd.ms-excel,.scadabench,.,.a-b, *.txt")
	want := []string{".cid", ".icd", ".scd", ".scadabench"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Patterns = %v, want %v", got, want)
	}
	if Patterns("text/csv") != nil {
		t.Fatal("a MIME type alone gives no pattern")
	}
}

func TestFilterTextNamesTheTypesThenEveryFile(t *testing.T) {
	got := filterText(Options{Kind: "CID or project\x07 files", Patterns: []string{".cid", ".scadabench"}})
	want := "CID or project files (*.cid;*.scadabench)\x00*.cid;*.scadabench\x00All files (*.*)\x00*.*\x00"
	if got != want {
		t.Fatalf("filterText = %q", got)
	}
	if filterText(Options{}) != "All files (*.*)\x00*.*\x00" {
		t.Fatal("no patterns lists every file only")
	}
	if !strings.HasPrefix(filterText(Options{Patterns: []string{".csv"}}), "Files (*.csv)") {
		t.Fatal("an unnamed kind is called Files")
	}
}

func TestEncodeUTF16KeepsSeparatorsAndEnds(t *testing.T) {
	got := encodeUTF16("a\x00ب")
	if !reflect.DeepEqual(got, []uint16{'a', 0, 0x0628, 0}) {
		t.Fatalf("encodeUTF16 = %v", got)
	}
}

func buffer(parts ...string) []uint16 {
	units := []uint16{}
	for _, part := range parts {
		units = append(append(units, utf16.Encode([]rune(part))...), 0)
	}
	return append(units, 0, 'x', 'y') // the rest of the buffer is never read
}

func TestSplitSelectionOneOrSeveralFiles(t *testing.T) {
	if got := splitSelection(buffer(`C:\Station\محطة.scd`)); !reflect.DeepEqual(got, []string{`C:\Station\محطة.scd`}) {
		t.Fatalf("one file = %v", got)
	}
	got := splitSelection(buffer(`C:\MIBs`, "A.mib", "B.my"))
	if !reflect.DeepEqual(got, []string{`C:\MIBs\A.mib`, `C:\MIBs\B.my`}) {
		t.Fatalf("several files = %v", got)
	}
	if got := splitSelection(buffer(`C:\`, "A.mib", "B.mib")); got[0] != `C:\A.mib` {
		t.Fatalf("a drive root keeps one backslash: %v", got)
	}
	if got := splitSelection([]uint16{0, 0}); len(got) != 0 {
		t.Fatalf("an empty answer picks nothing: %v", got)
	}
}

func TestCleanTextAndFileName(t *testing.T) {
	if got := CleanText("  Open\r\n a file\x00 ", 120); got != "Open a file" {
		t.Fatalf("CleanText = %q", got)
	}
	if got := CleanText(strings.Repeat("é", 10), 4); got != "éééé" {
		t.Fatalf("CleanText limit = %q", got)
	}
	if got := CleanFileName(`Bay: 1/2 "A"?.scadabench`); got != "Bay 1 2 A .scadabench" {
		t.Fatalf("CleanFileName = %q", got)
	}
	if got := CleanFileName("name. . "); got != "name" {
		t.Fatalf("CleanFileName trailing = %q", got)
	}
}

func TestOneWindowAtATime(t *testing.T) {
	busy.Lock()
	defer busy.Unlock()
	if _, err := Open(Options{}); err != ErrBusy {
		t.Fatalf("Open while a window is open = %v", err)
	}
	if _, err := Save(Options{}); err != ErrBusy {
		t.Fatalf("Save while a window is open = %v", err)
	}
}
