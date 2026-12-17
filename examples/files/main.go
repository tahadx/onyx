// Command files picks a file from the working directory. Enter opens a folder
// or picks a file, backspace goes up, and q quits.
package main

import (
	"context"
	"log"

	"github.com/tahadx/onyx"
)

type app struct {
	pick   onyx.FilePicker
	chosen string
}

func (a *app) Draw(f *onyx.Frame) {
	status := "enter opens · backspace goes up · q quits"
	if a.chosen != "" {
		status = a.chosen
	}
	f.Draw(onyx.Block{
		Title:  " files ",
		Border: onyx.BorderAll,
		Child: onyx.Column{Gap: 1, Children: []onyx.Widget{
			&a.pick,
			onyx.Text{Text: status, Style: f.Theme().Muted},
		}},
	})
	if a.pick.Activated() {
		a.chosen = a.pick.Path()
	}
	for _, k := range f.Keys() {
		if k == 'q' || k == onyx.KeyEscape {
			f.Quit()
		}
	}
}

func main() {
	a := &app{}
	a.pick.Dir = "."
	if err := onyx.RunContext(context.Background(), a); err != nil {
		log.Fatal(err)
	}
}
