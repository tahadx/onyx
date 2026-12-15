//go:build linux || darwin || freebsd || openbsd || netbsd

package terminal

import (
	"os"
	"syscall"
)

// IsTerminal reports whether f is a terminal. Nil and non-terminal files,
// including pipes and /dev/null, report false.
func IsTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	var termios syscall.Termios
	return ioctlTermios(int(f.Fd()), ioctlGetTermios, &termios) == nil
}
