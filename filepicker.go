package onyx

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// FilePicker lists one directory. Enter opens a directory or activates a
// file. Backspace or Left moves to the parent directory. The app reads Path
// and Activated after Frame.Draw.
type FilePicker struct {
	Dir        string
	ShowHidden bool
	Disabled   bool
	Style      Style

	selected  int
	focused   bool
	activated bool
	changed   bool

	entries      []fileEntry
	loaded       bool
	loadedDir    string
	loadedHidden bool
	errText      string
}

type fileEntry struct {
	name string
	dir  bool
}

// Focused reports whether the picker owns focus this frame.
func (p *FilePicker) Focused() bool { return p.focused }

// Activated reports whether Enter or a click chose a file this frame. It
// resets on the next Draw. Directories do not activate; they become Dir.
func (p *FilePicker) Activated() bool { return p.activated }

// Changed reports whether user input moved the selection or opened a
// directory this frame. It resets on the next Draw.
func (p *FilePicker) Changed() bool { return p.changed }

// Path returns the selected entry, or the current directory when the list is
// empty.
func (p *FilePicker) Path() string {
	dir := p.cleanDir()
	if p.selected >= 0 && p.selected < len(p.entries) {
		return filepath.Join(dir, p.entries[p.selected].name)
	}
	return dir
}

func (p *FilePicker) measure(maxW, maxH int) metrics {
	return metrics{growW: true, growH: true, W: min(24, maxW), H: min(8, maxH)}
}

// Draw lists Dir, handles navigation, and paints the current directory.
func (p *FilePicker) Draw(f *Frame, area Rect) {
	p.activated = false
	p.changed = false
	p.load()
	p.clamp()
	beforeDir, beforeSel := p.Dir, p.selected
	if p.Disabled {
		p.focused = false
	} else {
		p.focused = f.Focus(p, area)
		if p.focused {
			p.handleKeys(f, area)
			p.clamp()
		}
	}
	p.changed = p.Dir != beforeDir || p.selected != beforeSel
	p.paint(f, area)
}

func (p *FilePicker) cleanDir() string {
	dir := p.Dir
	if dir == "" {
		dir = "."
	}
	return filepath.Clean(dir)
}

func (p *FilePicker) load() {
	dir := p.cleanDir()
	if p.loaded && p.loadedDir == dir && p.loadedHidden == p.ShowHidden {
		return
	}
	p.loaded = true
	p.loadedDir = dir
	p.loadedHidden = p.ShowHidden
	p.entries = nil
	p.errText = ""
	dents, err := os.ReadDir(dir)
	if err != nil {
		p.errText = err.Error()
		p.selected = 0
		return
	}
	entries := make([]fileEntry, 0, len(dents))
	for _, dent := range dents {
		name := dent.Name()
		if name == "." || name == ".." {
			continue
		}
		if !p.ShowHidden && strings.HasPrefix(name, ".") {
			continue
		}
		isDir := dent.IsDir()
		if dent.Type()&os.ModeSymlink != 0 {
			info, statErr := os.Stat(filepath.Join(dir, name))
			if statErr == nil {
				isDir = info.IsDir()
			}
		}
		entries = append(entries, fileEntry{name: name, dir: isDir})
	}
	slices.SortFunc(entries, func(a, b fileEntry) int {
		if a.dir != b.dir {
			if a.dir {
				return -1
			}
			return 1
		}
		return strings.Compare(a.name, b.name)
	})
	p.entries = entries
	p.clamp()
}

func (p *FilePicker) invalidate() {
	p.loaded = false
	p.entries = nil
	p.errText = ""
}

func (p *FilePicker) clamp() {
	if len(p.entries) == 0 {
		p.selected = 0
		return
	}
	p.selected = min(max(p.selected, 0), len(p.entries)-1)
}

func (p *FilePicker) handleKeys(f *Frame, area Rect) {
	bodyH := max(area.Height-1, 1)
	for _, k := range f.Keys() {
		switch k {
		case KeyUp, 'k':
			p.selected--
			f.ConsumeKey(k)
		case KeyDown, 'j':
			p.selected++
			f.ConsumeKey(k)
		case KeyPageUp:
			p.selected -= bodyH
			f.ConsumeKey(k)
		case KeyPageDown:
			p.selected += bodyH
			f.ConsumeKey(k)
		case KeyHome:
			p.selected = 0
			f.ConsumeKey(k)
		case KeyEnd:
			p.selected = len(p.entries) - 1
			f.ConsumeKey(k)
		case KeyEnter, ' ':
			p.openSelected()
			f.ConsumeKey(k)
		case KeyBackspace, KeyLeft:
			p.openParent()
			f.ConsumeKey(k)
		}
	}
	m := f.Mouse()
	if m.Clicked && m.Button == ButtonLeft {
		if idx, ok := p.hit(area, m.Y); ok {
			if idx == p.selected {
				p.openSelected()
			} else {
				p.selected = idx
			}
			f.ConsumeMouse()
		}
	}
	if m.Known && area.Contains(m.X, m.Y) {
		p.selected -= f.takeWheel()
	}
	p.clamp()
}

func (p *FilePicker) openSelected() {
	p.clamp()
	if p.selected < 0 || p.selected >= len(p.entries) {
		return
	}
	entry := p.entries[p.selected]
	if entry.dir {
		p.Dir = filepath.Join(p.cleanDir(), entry.name)
		p.selected = 0
		p.invalidate()
		p.load()
		return
	}
	p.activated = true
}

func (p *FilePicker) openParent() {
	dir := p.cleanDir()
	parent := filepath.Dir(dir)
	if parent == dir {
		return
	}
	p.Dir = parent
	p.selected = 0
	p.invalidate()
	p.load()
}

func (p *FilePicker) hit(area Rect, y int) (int, bool) {
	if area.Height <= 1 || y <= area.Y || y >= area.Y+area.Height {
		return 0, false
	}
	bodyH := area.Height - 1
	idx := listOffset(bodyH, len(p.entries), p.selected) + (y - area.Y - 1)
	if idx < 0 || idx >= len(p.entries) {
		return 0, false
	}
	return idx, true
}

func (p *FilePicker) paint(f *Frame, area Rect) {
	if area.Width <= 0 || area.Height <= 0 {
		return
	}
	buf := f.Buffer()
	rest := mergeStyle(f.Theme().Text, p.Style)
	head := f.Theme().Muted
	buf.PutString(area.X, area.Y, TruncateText(p.cleanDir(), area.Width, "…"), head)
	if p.errText != "" {
		if area.Height > 1 {
			buf.PutString(area.X, area.Y+1, TruncateText(p.errText, area.Width, "…"), f.Theme().Danger)
		}
		return
	}
	bodyH := area.Height - 1
	if bodyH <= 0 {
		return
	}
	offset := listOffset(bodyH, len(p.entries), p.selected)
	for row := range bodyH {
		idx := offset + row
		if idx >= len(p.entries) {
			break
		}
		entry := p.entries[idx]
		name := entry.name
		if entry.dir {
			name += "/"
		}
		y := area.Y + 1 + row
		selected := idx == p.selected
		switch {
		case p.Disabled:
			st := resolveWidget(f, rest, false, false, true, false)
			buf.PutString(area.X, y, name, st)
		case selected && p.focused:
			st := resolveWidget(f, rest, false, false, false, true)
			buf.Put(area.X, y, Cell{Sym: "▸", Style: st})
			buf.PutString(area.X+2, y, name, st)
		default:
			buf.PutString(area.X+2, y, name, rest)
		}
	}
}
