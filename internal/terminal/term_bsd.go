//go:build darwin || freebsd || openbsd || netbsd

package terminal

import "syscall"

const (
	ioctlGetTermios uintptr = syscall.TIOCGETA
	ioctlSetTermios uintptr = syscall.TIOCSETA
)
