//go:build linux

package onyx

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

const (
	ptyTIOCSPTLCK = 0x40045431
	ptyTIOCGPTN   = 0x80045430
	ptyTIOCSWINSZ = 0x5414
)

func TestPtyHelper(t *testing.T) {
	if os.Getenv("ONYX_PTY_HELPER") != "1" {
		return
	}
	err := RunContext(context.Background(), DrawFunc(func(f *Frame) {
		th := f.Theme()
		f.Draw(Block{
			Title:       " pty ",
			Border:      BorderAll,
			BorderStyle: BorderRounded,
			TitleAlign:  AlignCenter,
			Child:       Text{Text: "PTY_READY", Style: th.Title},
		})
		for _, k := range f.Keys() {
			if k == KeyEscape {
				f.Quit()
			}
		}
	}))
	if err != nil {
		t.Fatalf("RunContext: %v", err)
	}
}

func ptyIoctl(fd uintptr, req uintptr, arg unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(arg))
	if errno != 0 {
		return errno
	}
	return nil
}

func openPty(t *testing.T) (master, slave *os.File) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Skipf("open /dev/ptmx: %v", err)
	}
	unlock := int32(0)
	if err := ptyIoctl(master.Fd(), ptyTIOCSPTLCK, unsafe.Pointer(&unlock)); err != nil {
		master.Close()
		t.Skipf("unlock pty: %v", err)
	}
	var ptn uint32
	if err := ptyIoctl(master.Fd(), ptyTIOCGPTN, unsafe.Pointer(&ptn)); err != nil {
		master.Close()
		t.Skipf("pty number: %v", err)
	}
	slave, err = os.OpenFile("/dev/pts/"+itoa(int(ptn)), os.O_RDWR, 0)
	if err != nil {
		master.Close()
		t.Skipf("open pts: %v", err)
	}
	return master, slave
}

func TestPtyRunRestoresTerminal(t *testing.T) {
	if os.Getenv("ONYX_PTY_HELPER") == "1" {
		return
	}
	master, slave := openPty(t)
	defer slave.Close()
	defer master.Close()

	// Give the slave a sane window size.
	ws := struct{ Row, Col, X, Y uint16 }{Row: 20, Col: 70}
	if err := ptyIoctl(slave.Fd(), ptyTIOCSWINSZ, unsafe.Pointer(&ws)); err != nil {
		t.Skipf("set winsize: %v", err)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestPtyHelper$")
	cmd.Env = append(os.Environ(), "ONYX_PTY_HELPER=1", "TERM=xterm-256color", "COLORTERM=truecolor")
	cmd.Stdin = slave
	cmd.Stdout = slave
	cmd.Stderr = slave
	if err := cmd.Start(); err != nil {
		t.Fatalf("start helper: %v", err)
	}
	output := make(chan []byte, 64)
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := master.Read(buf)
			if n > 0 {
				chunk := make([]byte, n)
				copy(chunk, buf[:n])
				output <- chunk
			}
			if err != nil {
				close(output)
				return
			}
		}
	}()

	var seen bytes.Buffer
	deadline := time.After(5 * time.Second)
	for !bytes.Contains(seen.Bytes(), []byte("PTY_READY")) {
		select {
		case chunk, ok := <-output:
			if !ok {
				cmd.Wait()
				t.Fatalf("helper output ended before ready: %q", seen.String())
			}
			seen.Write(chunk)
		case <-deadline:
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			t.Fatalf("timed out waiting for PTY_READY: %q", seen.String())
		}
	}
	if _, err := master.Write([]byte{0x1b}); err != nil {
		t.Fatalf("send escape: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("helper exited with %v", err)
		}
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		t.Fatal("helper did not exit on Escape")
	}
	var term syscall.Termios
	if err := ptyIoctl(slave.Fd(), syscall.TCGETS, unsafe.Pointer(&term)); err != nil {
		t.Fatalf("read termios: %v", err)
	}
	if term.Lflag&syscall.ECHO == 0 || term.Lflag&syscall.ICANON == 0 {
		t.Errorf("terminal not restored: lflag=%#x", term.Lflag)
	}
}
