// Command dialog shows a mailbox list with a modal delete confirmation.
// Up/down picks, d deletes, y confirms, and q quits.
package main

import (
	"context"
	"log"

	"github.com/tahadx/onyx"
)

type dialog struct {
	open bool
	mail []string
	list onyx.List
}

func (d *dialog) Draw(f *onyx.Frame) {
	items := make([]onyx.ListItem, len(d.mail))
	for i, subject := range d.mail {
		items[i] = onyx.ListItem{ID: subject, Text: subject}
	}
	d.list.Items = items

	if d.open {
		body := ""
		if i := d.list.Selected(); i >= 0 && i < len(d.mail) {
			body = d.mail[i]
		}
		f.Modal(&d.list, f.Rect(), func(fr *onyx.Frame, area onyx.Rect) {
			onyx.Dialog{
				Title: " delete email? ",
				Body:  body + "\n\ny confirms · n cancels",
			}.Draw(fr, area)
		})
	}

	f.Draw(onyx.Block{
		Title:       " mailbox ",
		Border:      onyx.BorderAll,
		BorderStyle: onyx.BorderRounded,
		Padding:     1,
		Child: onyx.Column{
			Gap: 1,
			Children: []onyx.Widget{
				&d.list,
				onyx.Text{Text: "d delete · ↑/↓ pick · q quit", Style: f.Theme().Muted},
			},
		},
	})

	for _, k := range f.Keys() {
		if d.open {
			switch k {
			case 'y':
				if i := d.list.Selected(); i >= 0 && i < len(d.mail) {
					d.mail = append(d.mail[:i], d.mail[i+1:]...)
				}
				d.open = false
			case 'n', 'q', onyx.KeyEscape:
				d.open = false
			}
			continue
		}
		switch k {
		case 'q', onyx.KeyEscape:
			f.Quit()
		case 'd':
			d.open = len(d.mail) > 0
		}
	}
}

func main() {
	d := &dialog{mail: []string{
		"team sync moved to 4pm",
		"your deployment is live",
		"weekly review notes",
		"coffee: tomorrow?",
	}}
	if err := onyx.RunContext(context.Background(), d); err != nil {
		log.Fatal(err)
	}
}
