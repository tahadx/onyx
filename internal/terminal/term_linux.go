//go:build linux

package terminal

import "syscall"

const (
	ioctlGetTermios uintptr = syscall.TCGETS
	ioctlSetTermios uintptr = syscall.TCSETS
)
