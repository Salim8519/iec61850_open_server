//go:build !windows

package dial

import "syscall"

// POSIX codes (Linux test machines; the product runs on Windows, errno_windows.go).
var (
	refused     = []syscall.Errno{syscall.ECONNREFUSED}
	unreachable = []syscall.Errno{syscall.EHOSTUNREACH, syscall.ENETUNREACH, syscall.ENETDOWN, syscall.EHOSTDOWN}
	addressGone = []syscall.Errno{syscall.EADDRNOTAVAIL}
	timedOut    = []syscall.Errno{syscall.ETIMEDOUT}
	reset       = []syscall.Errno{syscall.ECONNRESET, syscall.EPIPE, syscall.ENETRESET}
	aborted     = []syscall.Errno{syscall.ECONNABORTED}
)
