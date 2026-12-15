package onyx

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestDetectProfile(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("COLORTERM", "")
	if got := detectProfile(); got != profileANSI256 {
		t.Errorf("256color = %d", got)
	}
	t.Setenv("COLORTERM", "truecolor")
	if got := detectProfile(); got != profileTrueColor {
		t.Errorf("truecolor = %d", got)
	}
	t.Setenv("NO_COLOR", "1")
	if got := detectProfile(); got != profileAscii {
		t.Errorf("NO_COLOR = %d", got)
	}
}

func TestColorEnabledPolicy(t *testing.T) {
	pipeR, pipeW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pipeR.Close()
		pipeW.Close()
	})
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { devNull.Close() })
	file, err := os.CreateTemp(t.TempDir(), "color")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { file.Close() })

	t.Run("plain destinations", func(t *testing.T) {
		t.Setenv("NO_COLOR", "")
		t.Setenv("TERM", "xterm-256color")
		t.Setenv("CLICOLOR", "")
		t.Setenv("FORCE_COLOR", "")
		t.Setenv("CLICOLOR_FORCE", "")
		if colorEnabled(pipeW) {
			t.Error("pipe emitted color")
		}
		if colorEnabled(devNull) {
			t.Error("/dev/null emitted color")
		}
		if colorEnabled(file) {
			t.Error("regular file emitted color")
		}
		if colorEnabled(nil) {
			t.Error("nil file emitted color")
		}
		var buf bytes.Buffer
		if colorEnabled(&buf) {
			t.Error("buffer emitted color")
		}
	})

	t.Run("force", func(t *testing.T) {
		t.Setenv("NO_COLOR", "")
		t.Setenv("TERM", "xterm-256color")
		t.Setenv("CLICOLOR", "0")
		t.Setenv("FORCE_COLOR", "1")
		if !colorEnabled(pipeW) {
			t.Error("FORCE_COLOR did not enable a pipe")
		}
		t.Setenv("FORCE_COLOR", "")
		t.Setenv("CLICOLOR_FORCE", "1")
		if !colorEnabled(pipeW) {
			t.Error("CLICOLOR_FORCE did not enable a pipe")
		}
		t.Setenv("CLICOLOR_FORCE", "0")
		if colorEnabled(pipeW) {
			t.Error("CLICOLOR_FORCE=0 enabled a pipe")
		}
	})

	t.Run("terminal", func(t *testing.T) {
		t.Setenv("NO_COLOR", "")
		t.Setenv("TERM", "xterm-256color")
		t.Setenv("CLICOLOR", "")
		t.Setenv("FORCE_COLOR", "")
		t.Setenv("CLICOLOR_FORCE", "")
		tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
		if err != nil {
			t.Skip(err)
		}
		t.Cleanup(func() { tty.Close() })
		if !colorEnabled(tty) {
			t.Error("terminal did not emit color")
		}
	})

	t.Run("no color wins", func(t *testing.T) {
		t.Setenv("TERM", "xterm-256color")
		t.Setenv("FORCE_COLOR", "1")
		t.Setenv("NO_COLOR", "1")
		if colorEnabled(pipeW) {
			t.Error("NO_COLOR lost to FORCE_COLOR")
		}
		t.Setenv("NO_COLOR", "")
		t.Setenv("FORCE_COLOR", "")
		t.Setenv("TERM", "dumb")
		if colorEnabled(os.Stdout) {
			t.Error("TERM=dumb emitted color")
		}
	})
}

func TestRenderToFollowsWriter(t *testing.T) {
	old := profileOverride
	profileOverride = -1
	t.Cleanup(func() { profileOverride = old })
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("FORCE_COLOR", "")
	t.Setenv("CLICOLOR", "")
	t.Setenv("CLICOLOR_FORCE", "")

	var buf bytes.Buffer
	if got := (Style{Bold: true}).RenderTo(&buf, "x"); got != "x" {
		t.Fatalf("buffer render = %q", got)
	}
	if got := LinkTo(&buf, "https://example.com", "docs"); got != "docs" {
		t.Fatalf("buffer link = %q", got)
	}
	t.Setenv("FORCE_COLOR", "1")
	got := (Style{Bold: true}).RenderTo(&buf, "x")
	if !strings.Contains(got, "\x1b[1m") {
		t.Fatalf("forced buffer render = %q", got)
	}
}
