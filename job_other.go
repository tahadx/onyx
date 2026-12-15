//go:build !(linux || darwin || freebsd || openbsd || netbsd)

package onyx

import "os"

func jobControl() (chan os.Signal, func()) {
	return nil, func() {}
}

func (t *engine) jobControlSuspend(chan os.Signal) error { return nil }
