// Command counter is a click counter. Tab focuses, enter or space activates,
// and q quits.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tahadx/onyx"
)

type counter struct {
	n     int
	inc   onyx.Button
	reset onyx.Button
}

func (c *counter) Draw(f *onyx.Frame) {
	c.inc.Label = fmt.Sprintf("count: %d", c.n)
	c.reset.Label = "reset"
	f.Draw(onyx.Center(onyx.Block{
		Title:   " counter ",
		Border:  onyx.BorderAll,
		Padding: 1,
		Child: onyx.Column{
			Gap:      1,
			Children: []onyx.Widget{&c.inc, &c.reset},
		},
	}))
	if c.inc.Activated() {
		c.n++
	}
	if c.reset.Activated() {
		c.n = 0
	}
	for _, k := range f.Keys() {
		if k == 'q' || k == onyx.KeyEscape {
			f.Quit()
		}
	}
}

func main() {
	if err := onyx.RunContext(context.Background(), &counter{}); err != nil {
		log.Fatal(err)
	}
}
