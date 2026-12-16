//go:build windows

package filedialog

import (
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	comdlg32                 = windows.NewLazySystemDLL("comdlg32.dll")
	procGetOpenFileNameW     = comdlg32.NewProc("GetOpenFileNameW")
	procGetSaveFileNameW     = comdlg32.NewProc("GetSaveFileNameW")
	procCommDlgExtendedError = comdlg32.NewProc("CommDlgExtendedError")
)

// OPENFILENAMEW flags and the one extended error with its own words.
const (
	ofnOverwritePrompt  = 0x00000002
	ofnHideReadOnly     = 0x00000004
	ofnNoChangeDir      = 0x00000008 // the engine's working folder never moves
	ofnAllowMultiSelect = 0x00000200
	ofnPathMustExist    = 0x00000800
	ofnFileMustExist    = 0x00001000
	ofnExplorer         = 0x00080000
	fnerrBufferTooSmall = 0x3003
	pathBuffer          = 32768 // UTF-16 units: room for many picked names
)

// openFileName is OPENFILENAMEW; Go lays it out as C does (152 bytes on amd64).
type openFileName struct {
	structSize    uint32
	owner         uintptr
	instance      uintptr
	filter        *uint16
	customFilter  *uint16
	maxCustFilter uint32
	filterIndex   uint32
	file          *uint16
	maxFile       uint32
	fileTitle     *uint16
	maxFileTitle  uint32
	initialDir    *uint16
	title         *uint16
	flags         uint32
	fileOffset    uint16
	fileExtension uint16
	defExt        *uint16
	custData      uintptr
	hook          uintptr
	templateName  *uint16
	reserved      uintptr
	reservedWord  uint32
	flagsEx       uint32
}

func available() bool {
	return procGetOpenFileNameW.Find() == nil && procGetSaveFileNameW.Find() == nil
}

func open(options Options) ([]string, error) {
	var picked []string
	err := onDialogThread(func(owner uintptr) error {
		buffer := make([]uint16, pathBuffer)
		flags := uint32(ofnExplorer | ofnFileMustExist | ofnPathMustExist | ofnHideReadOnly | ofnNoChangeDir)
		if options.Multiple {
			flags |= ofnAllowMultiSelect
		}
		if err := show(procGetOpenFileNameW, owner, options, buffer, flags, nil); err != nil || buffer[0] == 0 {
			return err
		}
		picked = splitSelection(buffer)
		return nil
	})
	return picked, err
}

func save(options Options) (string, error) {
	var chosen string
	err := onDialogThread(func(owner uintptr) error {
		buffer := make([]uint16, pathBuffer)
		copy(buffer[:pathBuffer-1], encodeUTF16(CleanFileName(options.FileName)))
		buffer[pathBuffer-1] = 0
		var defExt []uint16
		if ext := CleanText(options.DefaultExt, 16); ext != "" {
			defExt = encodeUTF16(ext)
		}
		flags := uint32(ofnExplorer | ofnOverwritePrompt | ofnPathMustExist | ofnHideReadOnly | ofnNoChangeDir)
		if err := show(procGetSaveFileNameW, owner, options, buffer, flags, defExt); err != nil || buffer[0] == 0 {
			return err
		}
		if paths := splitSelection(buffer); len(paths) == 1 {
			chosen = paths[0]
		}
		return nil
	})
	return chosen, err
}

// show fills OPENFILENAMEW and runs the window. A cancel leaves buffer[0] NUL and answers nil.
func show(proc *windows.LazyProc, owner uintptr, options Options, buffer []uint16, flags uint32, defExt []uint16) error {
	filter := encodeUTF16(filterText(options))
	title := encodeUTF16(CleanText(options.Title, 120))
	dialog := openFileName{owner: owner, filter: &filter[0], filterIndex: 1, file: &buffer[0],
		maxFile: uint32(len(buffer)), title: &title[0], flags: flags}
	if len(defExt) > 0 {
		dialog.defExt = &defExt[0]
	}
	dialog.structSize = uint32(unsafe.Sizeof(dialog))
	ok, _, _ := proc.Call(uintptr(unsafe.Pointer(&dialog)))
	runtime.KeepAlive(filter)
	runtime.KeepAlive(title)
	runtime.KeepAlive(defExt)
	runtime.KeepAlive(buffer)
	if ok != 0 {
		return nil
	}
	buffer[0] = 0
	code, _, _ := procCommDlgExtendedError.Call()
	switch code {
	case 0:
		return nil // the user cancelled
	case fnerrBufferTooSmall:
		return ErrTooManyFiles
	}
	return fmt.Errorf("the Windows file window stopped with error 0x%04X", code)
}
