//go:build linux || darwin || freebsd || openbsd || netbsd

package onyx

import (
	"os"
	"os/signal"
	"syscall"
)

var stopSelfForJobControl = func() error {
	return syscall.Kill(os.Getpid(), syscall.SIGTSTP)
}

func jobControl() (chan os.Signal, func()) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGTSTP)
	return ch, func() { signal.Stop(ch) }
}

// jobControlSuspend restores the terminal, stops the process with SIGTSTP,
// and resumes the screen when SIGCONT returns control.
func (t *engine) jobControlSuspend(ch chan os.Signal) error {
	if err := t.screen.Suspend(); err != nil {
		return err
	}
	signal.Stop(ch)
	signal.Reset(syscall.SIGTSTP)
	_ = stopSelfForJobControl()
	signal.Notify(ch, syscall.SIGTSTP)
	w, h, err := t.screen.Resume()
	t.resize(w, h)
	t.forceRepaint()
	return err
}
