package onyx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFilePickerListsAndActivates(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "note.txt"), []byte("n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".secret"), []byte("s"), 0o644); err != nil {
		t.Fatal(err)
	}

	f := NewTestFrame(48, 8)
	var p FilePicker
	p.Dir = dir
	focused := false
	f.Draw(func(fr *Frame) {
		p.Draw(fr, fr.Rect())
		focused = focused || p.Focused()
	})
	text := f.Text()
	subAt := strings.Index(text, "sub/")
	noteAt := strings.Index(text, "note.txt")
	if !focused || subAt < 0 || noteAt < 0 || subAt > noteAt || strings.Contains(text, ".secret") {
		t.Fatalf("list focused=%v\n%s", focused, text)
	}

	f.Press(KeyDown)
	f.Press(KeyEnter)
	activated := false
	f.Draw(func(fr *Frame) {
		p.Draw(fr, fr.Rect())
		activated = activated || p.Activated()
	})
	if !activated || !strings.HasSuffix(p.Path(), "note.txt") {
		t.Fatalf("activated=%v path=%s", activated, p.Path())
	}

	f.Press(KeyUp)
	f.Press(KeyEnter)
	f.Draw(func(fr *Frame) { p.Draw(fr, fr.Rect()) })
	if !strings.HasSuffix(filepath.Clean(p.Dir), string(filepath.Separator)+"sub") && filepath.Base(p.Dir) != "sub" {
		t.Fatalf("dir = %s", p.Dir)
	}

	p.ShowHidden = true
	p.Dir = dir
	f.Draw(func(fr *Frame) { p.Draw(fr, fr.Rect()) })
	if !strings.Contains(f.Text(), ".secret") {
		t.Fatalf("hidden file missing\n%s", f.Text())
	}

	p.Disabled = true
	f.Press(KeyEnter)
	opened := false
	f.Draw(func(fr *Frame) {
		p.Draw(fr, fr.Rect())
		opened = opened || p.Activated()
		focused = p.Focused()
	})
	if opened || focused {
		t.Fatalf("disabled activated=%v focused=%v", opened, focused)
	}
}

func TestFilePickerChanged(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	f := NewTestFrame(30, 6)
	var p FilePicker
	p.Dir = dir
	changed := false
	draw := func() {
		f.Draw(func(fr *Frame) {
			p.Draw(fr, NewRect(0, 0, 30, 6))
			if !fr.Painting() {
				changed = p.Changed()
			}
		})
	}
	draw()
	draw()
	if changed {
		t.Fatal("Changed on idle draw")
	}
	f.Press(KeyDown)
	draw()
	if !changed {
		t.Fatal("Changed = false after moving selection")
	}
}
