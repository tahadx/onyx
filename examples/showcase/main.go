// Command showcase draws a modern dashboard with layered surface cards, rich
// two-line list rows, styled markdown, and a dialog containing a widget tree.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tahadx/onyx"
)

type app struct {
	list     onyx.List
	close    onyx.Button
	open     bool
	selected int
}

const readme = `# volt

A small, live GitHub client for the terminal.

- **Pinned** repositories and open work
- Review, comment and merge pull requests

> Built with onyx surfaces and rich rows.
`

func (a *app) items() []onyx.ListItem {
	green := onyx.Style{FG: onyx.LightDark(onyx.Hex("#1a7f37"), onyx.Hex("#3fb950"))}
	purple := onyx.Style{FG: onyx.LightDark(onyx.Hex("#8250df"), onyx.Hex("#a371f7"))}
	muted := onyx.Style{FG: onyx.LightDark(onyx.Hex("#5b6573"), onyx.Hex("#8b949e"))}
	return []onyx.ListItem{
		{
			ID: "pr-42", Text: "Add command palette", Prefix: "●", PrefixStyle: green,
			Suffix: "2h", Detail: "acme/volt · ready to merge · 0 conflicts",
			DetailStyle: muted,
		},
		{
			ID: "pr-41", Text: "Polish review composer", Prefix: "◆", PrefixStyle: purple,
			Suffix: "5h", Detail: "acme/volt · review requested from you",
			DetailStyle: muted,
		},
		{
			ID: "issue-39", Text: "Keyboard shortcuts stale on resize", Prefix: "●", PrefixStyle: green,
			Suffix: "1d", Detail: "acme/onyx · bug · alice",
			DetailStyle: muted,
		},
	}
}

func (a *app) Draw(f *onyx.Frame) {
	th := f.Theme()
	a.list.Items = a.items()
	selected := a.list.Selected()
	if a.list.Changed() {
		a.selected = selected
	}

	surface := onyx.Style{FG: th.BorderMuted.FG, BG: th.Surface}
	title := onyx.Style{FG: th.Muted.FG, Bold: true}
	card := func(name string, child onyx.Widget) onyx.Block {
		return onyx.Block{
			Title: " " + name + " ", Border: onyx.BorderAll, BorderStyle: onyx.BorderRounded,
			PaddingX: 2, PaddingY: 1, Style: surface, TitleStyle: title, Child: child,
		}
	}

	header := onyx.Row{Gap: 1, Children: []onyx.Widget{
		onyx.Text{Text: " ◆ volt ", Style: onyx.Style{FG: th.Background, BG: th.Accent.FG, Bold: true}},
		onyx.Text{Text: "Inbox", Style: onyx.Style{FG: th.Text.FG, Bold: true}},
		onyx.Space{},
		onyx.Text{Text: "? help", Style: th.Muted},
	}}
	listCard := card("Pull requests & issues", &a.list)
	sideCard := card("Details", onyx.Column{Gap: 1, Children: []onyx.Widget{
		onyx.Markdown{Text: readme},
		&a.close,
	}})

	a.close.Label = "Open dialog"
	if a.close.Activated() {
		a.open = true
	}
	if a.open {
		f.Modal(&a.list, f.Rect(), func(fr *onyx.Frame, area onyx.Rect) {
			onyx.Dialog{
				Title: " Merge pull request ",
				Width: 46,
				Child: onyx.Column{Gap: 1, Children: []onyx.Widget{
					onyx.Text{Spans: []onyx.Span{
						{Text: "✓ Ready to merge  ", Style: onyx.Style{FG: th.Success.FG, Bold: true}},
						{Text: "#42 · 4 checks passed", Style: th.Muted},
					}},
					onyx.Markdown{Text: "This merges **Add command palette** into `main`."},
					onyx.Text{Text: "Enter confirm · Esc cancel", Style: th.Muted},
				}},
			}.Draw(fr, area)
		})
	}

	f.Draw(onyx.Column{Gap: 1, Children: []onyx.Widget{
		onyx.Height(1, header),
		onyx.Weight(1, onyx.Row{Gap: 1, Children: []onyx.Widget{
			onyx.Weight(58, listCard),
			onyx.Weight(42, sideCard),
		}}),
		onyx.Text{Text: fmt.Sprintf("Selected: %d of %d · q quit", selected+1, len(a.list.Items)), Style: th.Muted},
	}})

	for _, k := range f.Keys() {
		if a.open {
			if k == onyx.KeyEscape || k == 'n' || k == 'q' {
				a.open = false
			}
			continue
		}
		if k == 'q' || k == onyx.KeyEscape {
			f.Quit()
		}
	}
}

func main() {
	th := onyx.DefaultTheme()
	th.Background = onyx.LightDark(onyx.Hex("#f5f7fa"), onyx.Hex("#0a0e13"))
	th.Surface = onyx.LightDark(onyx.Hex("#ffffff"), onyx.Hex("#11161d"))
	th.SurfaceAlt = onyx.LightDark(onyx.Hex("#eef2f7"), onyx.Hex("#171e27"))
	th.Border = onyx.Style{FG: onyx.LightDark(onyx.Hex("#d5dde6"), onyx.Hex("#263140"))}
	th.BorderMuted = onyx.Style{FG: onyx.LightDark(onyx.Hex("#e6ecf2"), onyx.Hex("#19212b"))}
	th.Selection = onyx.Style{BG: onyx.LightDark(onyx.Hex("#dcecff"), onyx.Hex("#1b2f4a"))}
	th.Code = onyx.Style{FG: th.Text.FG, BG: th.SurfaceAlt}
	a := &app{}
	a.list.HighlightSymbol = "▌"
	a.close.Style = onyx.Style{FG: th.Background, BG: th.Accent.FG, Bold: true}
	if err := onyx.Run(context.Background(), a, onyx.WithTheme(th)); err != nil {
		log.Fatal(err)
	}
}
