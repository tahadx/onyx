//go:build linux || darwin || freebsd || openbsd || netbsd

package onyx

import (
	"errors"
	"testing"
)

func TestJobControlSuspendResumes(t *testing.T) {
	oldStop := stopSelfForJobControl
	stopSelfForJobControl = func() error { return nil }
	defer func() { stopSelfForJobControl = oldStop }()

	screen := newFakeScreen()
	eng := &engine{screen: screen, buf: newBuffer(20, 2)}
	ch, stop := jobControl()
	defer stop()
	if err := eng.jobControlSuspend(ch); err != nil {
		t.Fatalf("jobControlSuspend = %v", err)
	}
	if screen.suspends != 1 || screen.resumes != 1 || screen.suspended {
		t.Fatalf("suspends=%d resumes=%d suspended=%v", screen.suspends, screen.resumes, screen.suspended)
	}

	screen = newFakeScreen()
	screen.suspendErr = errors.New("no restore")
	eng = &engine{screen: screen, buf: newBuffer(20, 2)}
	defer stop()
	if err := eng.jobControlSuspend(ch); !errors.Is(err, screen.suspendErr) {
		t.Fatalf("error = %v, want suspend error", err)
	}
	if screen.resumes != 0 {
		t.Fatal("Resume ran after Suspend failed")
	}
}
