//go:build windows

package filedialog

import (
	"testing"
	"unsafe"
)

// The structs are passed to Windows as they are: their sizes must be the C sizes.
func TestStructSizesMatchWindows(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("sizes are checked for 64-bit Windows")
	}
	if size := unsafe.Sizeof(openFileName{}); size != 152 {
		t.Fatalf("OPENFILENAMEW is %d bytes, want 152", size)
	}
	if size := unsafe.Sizeof(actCtx{}); size != 56 {
		t.Fatalf("ACTCTXW is %d bytes, want 56", size)
	}
}
