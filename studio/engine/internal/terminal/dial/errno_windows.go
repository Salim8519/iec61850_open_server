package dial

import (
	"syscall"

	"golang.org/x/sys/windows"
)

// Winsock codes: Go's syscall.ECONNREFUSED and friends are not the Windows values.
var (
	refused     = []syscall.Errno{windows.WSAECONNREFUSED}
	unreachable = []syscall.Errno{windows.WSAEHOSTUNREACH, windows.WSAENETUNREACH, windows.WSAENETDOWN, windows.WSAEHOSTDOWN}
	addressGone = []syscall.Errno{windows.WSAEADDRNOTAVAIL}
	timedOut    = []syscall.Errno{windows.WSAETIMEDOUT}
	reset       = []syscall.Errno{windows.WSAECONNRESET, windows.WSAENETRESET}
	aborted     = []syscall.Errno{windows.WSAECONNABORTED}
)
