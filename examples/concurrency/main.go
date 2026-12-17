// Command concurrency runs a background job that posts progress onto the UI
// loop. q quits.
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/tahadx/onyx"
)

type worker struct {
	pct  int
	done bool
}

func (w *worker) Draw(f *onyx.Frame) {
	status := "working"
	if w.done {
		status = "done"
	}
	f.Draw(onyx.Block{
		Title:   " upload ",
		Border:  onyx.BorderAll,
		Padding: 1,
		Child: onyx.Column{Gap: 1, Children: []onyx.Widget{
			onyx.Text{Text: fmt.Sprintf("uploading: %d%% · %s", w.pct, status)},
			onyx.Progress{Value: w.pct, Max: 100},
			onyx.Text{Text: "q quits", Style: f.Theme().Muted},
		}},
	})
	for _, k := range f.Keys() {
		if k == 'q' || k == onyx.KeyEscape {
			f.Quit()
		}
	}
}

func main() {
	w := &worker{}
	p := onyx.NewProgram(w)

	stop := make(chan struct{})
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for pct := 0; pct <= 100; pct += 10 {
			select {
			case <-stop:
				return
			case <-ticker.C:
				p.Post(func() {
					w.pct = pct
					w.done = pct == 100
				})
			}
		}
	}()

	err := p.RunContext(context.Background())
	close(stop)
	if err != nil {
		log.Fatal(err)
	}
}
