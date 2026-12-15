package onyx

import "strings"

// TreeNode is one entry in a Tree. ID keeps selection and expand/collapse
// state stable when nodes change; leave it empty to key by tree path. Text is
// the visible label and Children are nested nodes.
type TreeNode struct {
	ID       string
	Text     string
	Style    Style
	Children []TreeNode
}

type treeEntry struct {
	node     TreeNode
	id       string
	depth    int
	expanded bool
	hasChild bool
}

// Tree is a focusable hierarchical list. The app owns Nodes and assigns them
// each frame; Tree owns selection, expanded/collapsed state, and scroll.
type Tree struct {
	Disabled bool
	Nodes    []TreeNode
	Style    Style
	// Indent is the number of cells per depth level; zero uses 2.
	Indent int

	selected   int
	selectedID string
	collapsed  map[string]bool
	focused    bool
	activated  bool
	changed    bool
}

// Focused reports whether the tree owns focus this frame.
func (t *Tree) Focused() bool { return t.focused }

// Activated reports whether Enter, Space, or a click activated a node this
// frame.
func (t *Tree) Activated() bool { return t.activated }

// Changed reports whether user input moved the selection this frame. It
// resets on the next Draw.
func (t *Tree) Changed() bool { return t.changed }

// Selected returns the selected visible row index.
func (t *Tree) Selected() int {
	entries := t.flatten()
	t.sync(entries)
	return t.selected
}

// SelectedID returns the selected node's ID (or path key when ID is empty).
func (t *Tree) SelectedID() string {
	entries := t.flatten()
	t.sync(entries)
	if len(entries) == 0 {
		return ""
	}
	return entries[t.selected].id
}

// SelectedText returns the selected node's label.
func (t *Tree) SelectedText() string {
	entries := t.flatten()
	t.sync(entries)
	if len(entries) == 0 {
		return ""
	}
	return entries[t.selected].node.Text
}

// SelectedNode returns a copy of the selected node.
func (t *Tree) SelectedNode() TreeNode {
	entries := t.flatten()
	t.sync(entries)
	if len(entries) == 0 {
		return TreeNode{}
	}
	return entries[t.selected].node
}

// Expand opens the node with the given ID.
func (t *Tree) Expand(id string) {
	if t.collapsed != nil {
		delete(t.collapsed, id)
	}
}

// Collapse closes the node with the given ID.
func (t *Tree) Collapse(id string) {
	if len(t.Nodes) == 0 {
		return
	}
	if t.collapsed == nil {
		t.collapsed = make(map[string]bool)
	}
	t.collapsed[id] = true
}

// Toggle flips the expanded state of the node with the given ID.
func (t *Tree) Toggle(id string) {
	if t.collapsed[id] {
		t.Expand(id)
		return
	}
	t.Collapse(id)
}

func (t *Tree) flatten() []treeEntry {
	var out []treeEntry
	var walk func(nodes []TreeNode, depth int, prefix string)
	walk = func(nodes []TreeNode, depth int, prefix string) {
		for i, node := range nodes {
			id := node.ID
			if id == "" {
				id = prefix + "/" + itoa(i)
			}
			hasChildren := len(node.Children) > 0
			expanded := hasChildren && !t.collapsed[id]
			out = append(out, treeEntry{
				node:     node,
				id:       id,
				depth:    depth,
				expanded: expanded,
				hasChild: hasChildren,
			})
			if expanded {
				walk(node.Children, depth+1, id)
			}
		}
	}
	walk(t.Nodes, 0, "")
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func (t *Tree) sync(entries []treeEntry) {
	if len(entries) == 0 {
		t.selected = 0
		t.selectedID = ""
		return
	}
	if t.selectedID != "" {
		for i, e := range entries {
			if e.id == t.selectedID {
				t.selected = i
				return
			}
		}
		t.selectedID = ""
	}
	t.selected = min(max(t.selected, 0), len(entries)-1)
	t.selectedID = entries[t.selected].id
}

func (t *Tree) measure(maxW, maxH int) metrics {
	return metrics{growW: true, growH: true}
}

// Draw claims focus, handles navigation, and renders the visible nodes.
func (t *Tree) Draw(f *Frame, area Rect) {
	t.activated = false
	t.changed = false
	entries := t.flatten()
	t.sync(entries)
	before, beforeID := t.selected, t.selectedID
	if t.Disabled {
		t.focused = false
	} else {
		t.focused = f.Focus(t, area)
		if t.focused && len(entries) > 0 {
			for _, k := range f.Keys() {
				handled := true
				switch k {
				case KeyUp, 'k':
					t.selected--
				case KeyDown, 'j':
					t.selected++
				case KeyPageUp:
					t.selected -= max(area.Height-1, 1)
				case KeyPageDown:
					t.selected += max(area.Height-1, 1)
				case KeyHome:
					t.selected = 0
				case KeyEnd:
					t.selected = len(entries) - 1
				case KeyRight:
					cur := entries[t.selected]
					if cur.hasChild && !cur.expanded {
						t.Expand(cur.id)
						entries = t.flatten()
						t.sync(entries)
					} else if t.selected+1 < len(entries) && entries[t.selected+1].depth > cur.depth {
						t.selected++
					}
				case KeyLeft:
					cur := entries[t.selected]
					if cur.hasChild && cur.expanded {
						t.Collapse(cur.id)
						entries = t.flatten()
						t.sync(entries)
					} else if cur.depth > 0 {
						for i := t.selected - 1; i >= 0; i-- {
							if entries[i].depth < cur.depth {
								t.selected = i
								break
							}
						}
					}
				case KeyEnter, ' ':
					t.activated = true
					cur := entries[t.selected]
					if cur.hasChild {
						t.Toggle(cur.id)
						entries = t.flatten()
						t.sync(entries)
					}
				default:
					handled = false
				}
				if !handled {
					continue
				}
				f.ConsumeKey(k)
				t.selected = min(max(t.selected, 0), len(entries)-1)
				if len(entries) > 0 {
					t.selectedID = entries[t.selected].id
				}
			}
		}
	}
	entries = t.flatten()
	t.sync(entries)
	if !t.Disabled {
		if m := f.Mouse(); m.Clicked && m.Button == ButtonLeft && area.Contains(m.X, m.Y) {
			offset := listOffset(area.Height, len(entries), t.selected)
			row := m.Y - area.Y + offset
			if row >= 0 && row < len(entries) {
				t.selected = row
				t.selectedID = entries[row].id
				t.activated = true
				f.ConsumeMouse()
				if entries[row].hasChild {
					t.Toggle(entries[row].id)
					entries = t.flatten()
					t.sync(entries)
				}
			}
		}
		if t.focused {
			if m := f.Mouse(); m.Known && area.Contains(m.X, m.Y) && m.Wheel != 0 {
				if w := f.takeWheel(); w != 0 {
					t.selected = min(max(t.selected-w, 0), max(0, len(entries)-1))
					if len(entries) > 0 {
						t.selectedID = entries[t.selected].id
					}
				}
			}
		}
	}
	t.changed = t.selected != before || t.selectedID != beforeID
	if area.Width <= 0 || area.Height <= 0 {
		return
	}
	th := f.Theme()
	rest := mergeStyle(th.Text, t.Style)
	indent := t.Indent
	if indent <= 0 {
		indent = 2
	}
	offset := listOffset(area.Height, len(entries), t.selected)
	buf := f.Buffer()
	for row := 0; row < area.Height; row++ {
		idx := offset + row
		if idx >= len(entries) {
			break
		}
		e := entries[idx]
		y := area.Y + row
		base := mergeStyle(rest, e.node.Style)
		st := resolveWidget(f, base, false, false, t.Disabled, t.focused && idx == t.selected)
		prefix := strings.Repeat(" ", e.depth*indent)
		marker := "  "
		if e.hasChild {
			if e.expanded {
				marker = "▾ "
			} else {
				marker = "▸ "
			}
		}
		buf.PutString(area.X, y, prefix+marker+e.node.Text, st)
	}
}
