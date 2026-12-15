//go:build linux || darwin || freebsd || openbsd || netbsd

package terminal

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"
	"unsafe"
)

type platformState struct {
	inFd int
	orig syscall.Termios
}

// platformInit switches in to raw mode. The per-OS termios request constants
// live in term_linux.go and term_bsd.go.
func platformInit(in, _ *os.File) (*platformState, error) {
	fd := int(in.Fd())
	var orig syscall.Termios
	if err := ioctlTermios(fd, ioctlGetTermios, &orig); err != nil {
		return nil, fmt.Errorf("stdin is not a terminal: %w", err)
	}
	state := &platformState{inFd: fd, orig: orig}
	if err := state.enter(); err != nil {
		return nil, err
	}
	return state, nil
}

// enter switches stdin back to raw mode using the attributes saved at init.
func (p *platformState) enter() error {
	raw := p.orig
	raw.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP |
		syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON | syscall.INPCK
	raw.Oflag &^= syscall.OPOST
	raw.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Cflag &^= syscall.CSIZE | syscall.PARENB
	raw.Cflag |= syscall.CS8
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0
	return ioctlTermios(p.inFd, ioctlSetTermios, &raw)
}

// interruptReader is a no-op on Unix. The reader polls and notices a closed
// stop channel within one poll interval.
func interruptReader(*os.File) {}

func (p *platformState) restore() error {
	return ioctlTermios(p.inFd, ioctlSetTermios, &p.orig)
}

func ioctlTermios(fd int, req uintptr, t *syscall.Termios) error {
	//nolint:gosec // ioctl requires passing a pointer to the termios struct.
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), req, uintptr(unsafe.Pointer(t)))
	if errno != 0 {
		return errno
	}
	return nil
}

type winsize struct {
	Row, Col, Xpixel, Ypixel uint16
}

func getSize(f *os.File) (int, int, error) {
	var ws winsize
	//nolint:gosec // ioctl requires passing a pointer to the winsize struct.
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&ws)))
	if errno != 0 {
		return 0, 0, errno
	}
	w := int(ws.Col)
	h := int(ws.Row)
	if w <= 0 || h <= 0 {
		return 80, 24, nil
	}
	return w, h, nil
}

type pollFD struct {
	fd      int32
	events  int16
	revents int16
}

const (
	pollIn   = 0x0001
	pollErr  = 0x0008
	pollHup  = 0x0010
	pollNval = 0x0020
)

func waitReadable(fd int, timeout time.Duration) (bool, error) {
	//nolint:gosec // pollfd file descriptors are 32-bit integers.
	pfd := pollFD{fd: int32(fd), events: pollIn}
	ms := int(timeout / time.Millisecond)
	if ms < 0 {
		ms = -1
	}
	//nolint:gosec // poll takes a pointer to the pollfd struct.
	_, _, errno := syscall.Syscall(syscall.SYS_POLL, uintptr(unsafe.Pointer(&pfd)), 1, uintptr(ms))
	if errno != 0 {
		if errno == syscall.EINTR {
			return false, nil
		}
		return false, errno
	}
	return pfd.revents&(pollIn|pollErr|pollHup|pollNval) != 0, nil
}

func sendChunk(ch chan<- readChunk, done <-chan struct{}, c readChunk) bool {
	select {
	case ch <- c:
		return true
	case <-done:
		return false
	}
}

func startReader(f *os.File, done <-chan struct{}) <-chan readChunk {
	ch := make(chan readChunk, 1)
	fd := int(f.Fd())
	go func() {
		defer close(ch)
		buf := make([]byte, 4096)
		for {
			if isDone(done) {
				return
			}
			ready, err := waitReadable(fd, 50*time.Millisecond)
			if err != nil {
				sendChunk(ch, done, readChunk{err: err})
				return
			}
			if !ready || isDone(done) {
				continue
			}
			n, err := syscall.Read(fd, buf)
			if err != nil {
				if err == syscall.EINTR || err == syscall.EAGAIN {
					continue
				}
				sendChunk(ch, done, readChunk{err: err})
				return
			}
			if n == 0 {
				sendChunk(ch, done, readChunk{err: io.EOF})
				return
			}
			data := make([]byte, n)
			copy(data, buf[:n])
			if !sendChunk(ch, done, readChunk{data: data}) {
				return
			}
		}
	}()
	return ch
}

func resizeNotify(done <-chan struct{}) <-chan struct{} {
	ch := make(chan struct{}, 1)
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGWINCH)
	go func() {
		defer signal.Stop(sig)
		for {
			select {
			case <-done:
				return
			case <-sig:
				select {
				case ch <- struct{}{}:
				default:
				}
			}
		}
	}()
	return ch
}
