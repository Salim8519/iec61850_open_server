//go:build windows

package filedialog

import (
	"fmt"
	"path/filepath"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	ole32                            = windows.NewLazySystemDLL("ole32.dll")
	procCoInitializeEx               = ole32.NewProc("CoInitializeEx")
	procCoUninitialize               = ole32.NewProc("CoUninitialize")
	kernel32                         = windows.NewLazySystemDLL("kernel32.dll")
	procCreateActCtxW                = kernel32.NewProc("CreateActCtxW")
	procActivateActCtx               = kernel32.NewProc("ActivateActCtx")
	procDeactivateActCtx             = kernel32.NewProc("DeactivateActCtx")
	procReleaseActCtx                = kernel32.NewProc("ReleaseActCtx")
	user32                           = windows.NewLazySystemDLL("user32.dll")
	procSetThreadDpiAwarenessContext = user32.NewProc("SetThreadDpiAwarenessContext")
	procCreateWindowExW              = user32.NewProc("CreateWindowExW")
	procDestroyWindow                = user32.NewProc("DestroyWindow")
	procGetForegroundWindow          = user32.NewProc("GetForegroundWindow")
	procGetWindowRect                = user32.NewProc("GetWindowRect")
	procGetSystemMetrics             = user32.NewProc("GetSystemMetrics")
)

const (
	coinitApartmentThreaded = 0x2
	coinitDisableOLE1DDE    = 0x4
	actctxAssemblyDirValid  = 0x004
	actctxResourceNameValid = 0x008
	shell32VisualStyles     = 124         // shell32.dll's Common Controls 6 manifest
	dpiPerMonitorAwareV2    = ^uintptr(3) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)
	wsExTopmost             = 0x00000008
	wsExToolWindow          = 0x00000080
	wsPopup                 = 0x80000000
	smCxScreen, smCyScreen  = 0, 1
	invalidActCtx           = ^uintptr(0)
)

// actCtx is ACTCTXW.
type actCtx struct {
	size                  uint32
	flags                 uint32
	source                *uint16
	processorArchitecture uint16
	langID                uint16
	assemblyDirectory     *uint16
	resourceName          uintptr
	applicationName       *uint16
	module                uintptr
}

type rect struct{ left, top, right, bottom int32 }

// onDialogThread runs show on a fresh OS thread prepared for a shell window: a single-threaded
// COM apartment, sharp text on high-DPI screens, the current Windows look, and an invisible,
// always-on-top owner over the middle of the window the user just clicked in, so the window
// opens above ScadaBench and never hides behind it. The thread is not reused afterwards (the
// goroutine ends locked), so nothing of this setup reaches other engine work.
func onDialogThread(show func(owner uintptr) error) error {
	done := make(chan error, 1)
	go func() {
		runtime.LockOSThread() // never unlocked: Go ends this thread with the goroutine
		defer func() {
			if failure := recover(); failure != nil { // a broken window never stops the engine
				done <- fmt.Errorf("the Windows file window failed: %v", failure)
			}
		}()
		hr, _, _ := procCoInitializeEx.Call(0, coinitApartmentThreaded|coinitDisableOLE1DDE)
		if hr == 0 || hr == 1 { // S_OK or S_FALSE
			defer procCoUninitialize.Call()
		}
		if procSetThreadDpiAwarenessContext.Find() == nil {
			_, _, _ = procSetThreadDpiAwarenessContext.Call(dpiPerMonitorAwareV2)
		}
		defer visualStyles()()
		owner := ownerWindow()
		if owner != 0 {
			defer procDestroyWindow.Call(owner)
		}
		done <- show(owner)
	}()
	return <-done
}

// visualStyles activates Common Controls 6 for this thread (the engine has no manifest), so
// the window has today's buttons; when Windows refuses, the window still works in the old look.
func visualStyles() (deactivate func()) {
	folder, err := windows.GetSystemDirectory()
	if err != nil {
		return func() {}
	}
	source, err1 := windows.UTF16PtrFromString(filepath.Join(folder, "shell32.dll"))
	directory, err2 := windows.UTF16PtrFromString(folder)
	if err1 != nil || err2 != nil {
		return func() {}
	}
	manifest := actCtx{flags: actctxAssemblyDirValid | actctxResourceNameValid, source: source,
		assemblyDirectory: directory, resourceName: shell32VisualStyles}
	manifest.size = uint32(unsafe.Sizeof(manifest))
	handle, _, _ := procCreateActCtxW.Call(uintptr(unsafe.Pointer(&manifest)))
	runtime.KeepAlive(source)
	runtime.KeepAlive(directory)
	if handle == invalidActCtx || handle == 0 {
		return func() {}
	}
	var cookie uintptr
	if ok, _, _ := procActivateActCtx.Call(handle, uintptr(unsafe.Pointer(&cookie))); ok == 0 {
		_, _, _ = procReleaseActCtx.Call(handle)
		return func() {}
	}
	return func() {
		_, _, _ = procDeactivateActCtx.Call(0, cookie)
		_, _, _ = procReleaseActCtx.Call(handle)
	}
}

// ownerWindow is an invisible, always-on-top 1×1 tool window at the middle of the foreground
// window (ScadaBench's, which the user just clicked), else of the main screen. Owned by it, the
// Open or Save window stays above every normal window. 0 when Windows refuses it.
func ownerWindow() uintptr {
	x, y := middle()
	class, err := windows.UTF16PtrFromString("STATIC")
	if err != nil {
		return 0
	}
	window, _, _ := procCreateWindowExW.Call(wsExTopmost|wsExToolWindow, uintptr(unsafe.Pointer(class)), 0,
		wsPopup, uintptr(x), uintptr(y), 1, 1, 0, 0, 0, 0)
	runtime.KeepAlive(class)
	return window
}

func middle() (int, int) {
	if foreground, _, _ := procGetForegroundWindow.Call(); foreground != 0 {
		var area rect
		if ok, _, _ := procGetWindowRect.Call(foreground, uintptr(unsafe.Pointer(&area))); ok != 0 {
			return int(area.left+area.right) / 2, int(area.top+area.bottom) / 2
		}
	}
	width, _, _ := procGetSystemMetrics.Call(smCxScreen)
	height, _, _ := procGetSystemMetrics.Call(smCyScreen)
	return int(width) / 2, int(height) / 2
}
