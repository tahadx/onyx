package onyx

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tahadx/onyx/internal/terminal"
)

func TestProgramPostAndRedraw(t *testing.T) {
	screen := newFakeScreen()
	old := newScreen
	newScreen = func(bool, *os.File, *os.File, MouseMode) (screenBackend, error) { return screen, nil }
	defer func() { newScreen = old }()

	var value int
	rendered := make(chan int, 4)
	p := NewProgram(DrawFunc(func(f *Frame) {
		rendered <- value
	}))
	runErr := make(chan error, 1)
	go func() { runErr <- p.RunContext(context.Background()) }()

	wait := func(want int) {
		t.Helper()
		select {
		case got := <-rendered:
			if got != want {
				t.Fatalf("rendered = %d, want %d", got, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for frame")
		}
	}

	wait(0)
	p.Redraw()
	wait(0)
	p.Post(func() { value = 7 })
	wait(7)
	p.Post(func() { value = 8 })
	select {
	case got := <-rendered:
		if got != 8 {
			t.Fatalf("second post rendered = %d, want 8", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for posted frame")
	}

	screen.events <- terminal.Event{Kind: terminal.KindKey, Key: terminal.KeyCtrlC}
	select {
	case err := <-runErr:
		if err != nil {
			t.Fatalf("RunContext = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for RunContext to exit")
	}
}

func TestProgramQuit(t *testing.T) {
	screen := newFakeScreen()
	old := newScreen
	newScreen = func(bool, *os.File, *os.File, MouseMode) (screenBackend, error) { return screen, nil }
	defer func() { newScreen = old }()

	rendered := make(chan struct{}, 1)
	p := NewProgram(DrawFunc(func(f *Frame) {
		select {
		case rendered <- struct{}{}:
		default:
		}
	}))
	runErr := make(chan error, 1)
	go func() { runErr <- p.RunContext(context.Background()) }()
	select {
	case <-rendered:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for first frame")
	}
	p.Quit()
	p.Quit()
	select {
	case err := <-runErr:
		if err != nil {
			t.Fatalf("RunContext = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Quit")
	}
	if !screen.fini {
		t.Error("terminal was not restored")
	}
}

func TestProgramRunContextCancel(t *testing.T) {
	screen := newFakeScreen()
	old := newScreen
	newScreen = func(bool, *os.File, *os.File, MouseMode) (screenBackend, error) { return screen, nil }
	defer func() { newScreen = old }()

	ctx, cancel := context.WithCancel(context.Background())
	p := NewProgram(DrawFunc(func(f *Frame) {
		f.Copy("clip")
	}))
	runErr := make(chan error, 1)
	go func() { runErr <- p.RunContext(ctx) }()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case err := <-runErr:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("RunContext = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for cancel")
	}
	if !screen.fini {
		t.Error("terminal was not restored")
	}
	if screen.copied != "clip" {
		t.Errorf("copied = %q", screen.copied)
	}
}

func TestProgramFPSThrottlesInsteadOfSpinning(t *testing.T) {
	screen := newFakeScreen()
	old := newScreen
	newScreen = func(bool, *os.File, *os.File, MouseMode) (screenBackend, error) { return screen, nil }
	defer func() { newScreen = old }()

	var draws atomic.Int32
	timerFrame := make(chan struct{}, 1)
	var once sync.Once
	first := make(chan struct{})
	p := NewProgram(DrawFunc(func(f *Frame) {
		n := draws.Add(1)
		if n == 1 {
			close(first)
			f.RedrawIn(10 * time.Millisecond)
			return
		}
		once.Do(func() { timerFrame <- struct{}{} })
	}), WithFPS(30))
	runErr := make(chan error, 1)
	go func() { runErr <- p.RunContext(context.Background()) }()
	select {
	case <-first:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for first frame")
	}
	// Wait for the scheduled RedrawIn frame, then verify the loop goes idle
	// instead of drawing at FPS forever.
	select {
	case <-timerFrame:
	case <-time.After(2 * time.Second):
		t.Fatal("RedrawIn did not schedule a frame with WithFPS")
	}
	time.Sleep(120 * time.Millisecond)
	got := draws.Load()
	if got != 2 {
		t.Fatalf("idle draws = %d, want 2 (initial plus RedrawIn)", got)
	}
	p.Redraw()
	deadline := time.Now().Add(2 * time.Second)
	for draws.Load() < 3 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if draws.Load() < 3 {
		t.Fatal("Redraw did not draw with WithFPS")
	}
	p.Quit()
	select {
	case err := <-runErr:
		if err != nil {
			t.Fatalf("RunContext = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for quit")
	}
}
