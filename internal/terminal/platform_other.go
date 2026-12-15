//go:build !linux && !darwin && !freebsd && !openbsd && !netbsd && !windows

package terminal

import (
	"errors"
	"os"
)

type platformState struct{}

func platformInit() (*platformState, error) {
	return nil, errors.New("onyx: terminal is not supported on this platform")
}

func (p *platformState) restore() error { return nil }

func (p *platformState) enter() error { return nil }

func interruptReader(*os.File) {}

// IsTerminal reports whether f is a terminal. This platform has no terminal.
func IsTerminal(*os.File) bool { return false }

func getSize(*os.File) (int, int, error) {
	return 0, 0, errors.New("onyx: terminal is not supported on this platform")
}

func startReader(*os.File, <-chan struct{}) <-chan readChunk {
	ch := make(chan readChunk)
	close(ch)
	return ch
}

func resizeNotify(done <-chan struct{}) <-chan struct{} {
	ch := make(chan struct{})
	return ch
}
