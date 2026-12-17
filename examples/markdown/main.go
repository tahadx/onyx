// Command markdown draws a markdown page. q quits.
package main

import (
	"context"
	"log"

	"github.com/tahadx/onyx"
)

const notes = `# Release notes

Ship the **form** and the file picker.

- a text step, a choice, and yes or no
- one directory at a time

See the [docs](https://github.com/tahadx/onyx).
`

func draw(f *onyx.Frame) {
	f.Draw(onyx.Block{
		Title:  " notes ",
		Border: onyx.BorderAll,
		Child:  onyx.Markdown{Text: notes},
	})
	for _, k := range f.Keys() {
		if k == 'q' || k == onyx.KeyEscape {
			f.Quit()
		}
	}
}

func main() {
	if err := onyx.RunContext(context.Background(), onyx.DrawFunc(draw)); err != nil {
		log.Fatal(err)
	}
}
