// Command editor is a multiline notes editor. Esc quits.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tahadx/onyx"
)

type app struct {
	notes onyx.TextArea
	edits int
}

func (a *app) Draw(f *onyx.Frame) {
	th := f.Theme()
	f.Draw(onyx.Center(onyx.MaxWidth(72, onyx.Block{
		Title:   " notes ",
		Border:  onyx.BorderAll,
		Padding: 1,
		Child: onyx.Column{Gap: 1, Children: []onyx.Widget{
			onyx.Text{Spans: []onyx.Span{
				{Text: "notes", Style: th.Title},
				{Text: fmt.Sprintf(" · %d edits", a.edits), Style: th.Muted},
			}},
			onyx.Height(6, &a.notes),
			onyx.Text{
				Text:  "enter new line · shift+arrows select · ctrl+z undo · esc quit",
				Wrap:  true,
				Style: th.Muted,
			},
		}},
	})))
	if a.notes.Changed() {
		a.edits++
	}
	for _, k := range f.Keys() {
		if k == onyx.KeyEscape {
			f.Quit()
		}
	}
}

func main() {
	a := &app{}
	a.notes.Wrap = true
	a.notes.Placeholder = "write a note…"
	a.notes.SetText("First line\nSecond line")
	if err := onyx.RunContext(context.Background(), a); err != nil {
		log.Fatal(err)
	}
}
