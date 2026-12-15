//go:build windows

package terminal

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
	"unsafe"

	"syscall"
)

const (
	enableProcessedInput        = 0x0001
	enableLineInput             = 0x0002
	enableEchoInput             = 0x0004
	enableWindowInput           = 0x0008
	enableMouseInput            = 0x0010
	enableVirtualTerminalInput  = 0x0200
	enableProcessedOutput       = 0x0001
	enableVirtualTerminalOutput = 0x0004
)

var (
	kernel32                       = syscall.NewLazyDLL("kernel32.dll")
	procSetConsoleMode             = kernel32.NewProc("SetConsoleMode")
	procGetConsoleScreenBufferInfo = kernel32.NewProc("GetConsoleScreenBufferInfo")
	procCancelIoEx                 = kernel32.NewProc("CancelIoEx")
)

type platformState struct {
	inHandle  syscall.Handle
	inMode    uint32
	outHandle syscall.Handle
	outMode   uint32
}

// IsTerminal reports whether f is a console. Nil, pipes, and files report false.
func IsTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	var mode uint32
	return syscall.GetConsoleMode(syscall.Handle(f.Fd()), &mode) == nil
}

func setConsoleMode(handle syscall.Handle, mode uint32) error {
	r1, _, err := procSetConsoleMode.Call(uintptr(handle), uintptr(mode))
	if r1 == 0 {
		if err != nil && !errors.Is(err, syscall.Errno(0)) {
			return err
		}
		return errors.New("SetConsoleMode failed")
	}
	return nil
}

func platformInit(in, out *os.File) (*platformState, error) {
	inHandle := syscall.Handle(in.Fd())
	outHandle := syscall.Handle(out.Fd())
	var inMode, outMode uint32
	if err := syscall.GetConsoleMode(inHandle, &inMode); err != nil {
		return nil, fmt.Errorf("stdin is not a console: %w", err)
	}
	if err := syscall.GetConsoleMode(outHandle, &outMode); err != nil {
		return nil, fmt.Errorf("stdout is not a console: %w", err)
	}
	state := &platformState{inHandle: inHandle, inMode: inMode, outHandle: outHandle, outMode: outMode}
	if err := state.enter(); err != nil {
		return nil, err
	}
	return state, nil
}

// enter switches the console back to the modes applied at init.
func (p *platformState) enter() error {
	newIn := p.inMode &^ (enableEchoInput | enableLineInput | enableProcessedInput | enableWindowInput | enableMouseInput)
	newIn |= enableVirtualTerminalInput
	newOut := p.outMode | enableProcessedOutput | enableVirtualTerminalOutput
	if err := setConsoleMode(p.inHandle, newIn); err != nil {
		return err
	}
	if err := setConsoleMode(p.outHandle, newOut); err != nil {
		_ = setConsoleMode(p.inHandle, p.inMode)
		return err
	}
	return nil
}

// interruptReader unblocks a Read on stdin so the input goroutine can stop
// before a child process takes the console.
func interruptReader(f *os.File) {
	if f == nil {
		return
	}
	_, _, _ = procCancelIoEx.Call(f.Fd(), 0)
}

func (p *platformState) restore() error {
	err1 := setConsoleMode(p.inHandle, p.inMode)
	err2 := setConsoleMode(p.outHandle, p.outMode)
	if err1 != nil {
		return err1
	}
	return err2
}

type consoleCoord struct {
	X, Y int16
}

type consoleRect struct {
	Left, Top, Right, Bottom int16
}

type consoleScreenBufferInfo struct {
	Size              consoleCoord
	CursorPosition    consoleCoord
	Attributes        uint16
	Window            consoleRect
	MaximumWindowSize consoleCoord
}

func getSize(f *os.File) (int, int, error) {
	var info consoleScreenBufferInfo
	r1, _, _ := procGetConsoleScreenBufferInfo.Call(f.Fd(), uintptr(unsafe.Pointer(&info)))
	if r1 != 0 {
		w := int(info.Window.Right-info.Window.Left) + 1
		h := int(info.Window.Bottom-info.Window.Top) + 1
		if w > 0 && h > 0 {
			return w, h, nil
		}
	}
	if cols, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil && cols > 0 {
		if lines, err := strconv.Atoi(os.Getenv("LINES")); err == nil && lines > 0 {
			return cols, lines, nil
		}
	}
	return 80, 24, nil
}

func startReader(f *os.File, done <-chan struct{}) <-chan readChunk {
	ch := make(chan readChunk, 1)
	go func() {
		defer close(ch)
		buf := make([]byte, 4096)
		for {
			n, err := f.Read(buf)
			if n > 0 {
				data := make([]byte, n)
				copy(data, buf[:n])
				if !sendChunk(ch, done, readChunk{data: data}) {
					return
				}
			}
			if err != nil {
				sendChunk(ch, done, readChunk{err: err})
				return
			}
		}
	}()
	return ch
}

func sendChunk(ch chan<- readChunk, done <-chan struct{}, c readChunk) bool {
	select {
	case ch <- c:
		return true
	case <-done:
		return false
	}
}

func resizeNotify(done <-chan struct{}) <-chan struct{} {
	ch := make(chan struct{}, 1)
	go func() {
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				select {
				case ch <- struct{}{}:
				default:
				}
			}
		}
	}()
	return ch
}
