# onyx

An idiomatic, immediate-mode TUI framework for Go. Zero dependencies, plain
structs, one draw method, one theme, built-in widgets, and a headless test
frame.

Experimental: `onyx.Version` is `0.1.0`. The API may change before 1.0.0.
Requires Go 1.24 or newer.

```sh
go get github.com/tahadx/onyx
```

## Quick start

```go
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
	if err := onyx.Run(context.Background(), &counter{}); err != nil {
		log.Fatal(err)
	}
}
```

Run it with `go run ./examples/counter`. Tab moves focus, Enter, Space, or a
click activates a button, and `q` quits.

## How it works

- **State lives in your struct.** Interactive widgets are fields; keep the same
  pointer and pass it every frame. Display widgets are plain values. Pass the
  app to `onyx.Run(ctx, &counter{})`; an app implements
  `Draw(f *onyx.Frame)`. Pass `context.Background()` to run without a
  cancelable context. `onyx.DrawFunc` adapts a plain function when there is no
  app struct.
- **One draw method owns each frame.** Read input, update state, and call
  `f.Draw` once with a widget tree. There are no widget callbacks or event
  structs.
- **Results are queried after `f.Draw`.** `Activated`, `Changed`, `Submitted`,
  and `Focused` report this frame and reset on the next `Draw`. Setters never
  report `Changed`.
- **Keys are simple values.** `f.Keys()` yields unconsumed keys: `'q'`, `' '`
  for printable runes, or `Key` constants such as `KeyEnter` and `KeyDown`.
  Widgets consume the keys they handle; your handler after `f.Draw` sees the
  rest. Ctrl+C always quits.
- **The terminal is owned and restored for you.** `onyx.Run` restores
  the terminal on every exit path and returns `ctx.Err()` when the context is
  canceled.

## Widgets

- **Text and input:** `Text`, `Markdown`, `Input`, `TextArea`, `Button`,
  `Checkbox`, `Radio`, `Dropdown`, `List`, `Tabs`, `Tree`, `Table`, `Menu`,
  `Form`, `FilePicker`, `Dialog`
- **Display and charts:** `Progress`, `Spinner`, `Sparkline`, `Chart`,
  `BarChart`, `Canvas`, `Image` (`Image` and `Buffer.DrawImage` queue Kitty
  graphics where supported and always paint a truecolor half-block fallback)
- **Structure:** `Block` (surfaces, borders, padding, titles), `Scroll`, `Column`, `Row`, `Space`

Every interactive widget has `Focused()`, `Disabled`, and `Changed`,
`Activated`, or `Submitted` as appropriate. Widgets that edit or select keep
only interaction state; your app owns the data (assign `List.Items`, read
`Input.Text()`).

## Layout

Layout is structural, with natural sizes and no manual math. Text, inputs,
buttons, and progress bars take their content size; lists, tables, text areas,
and scroll regions fill leftover space.

```go
onyx.Block{
	Title:   " editor ",
	Border:  onyx.BorderAll,
	Padding: 1,
	Child: onyx.Column{
		Gap: 1,
		Children: []onyx.Widget{
			onyx.Text{Text: "notes"},
			onyx.Height(6, &notes),
			&input,
		},
	},
}
```

Refine any widget with `Width`, `Height`, `MaxWidth`, `MaxHeight`,
`PercentWidth`, `PercentHeight`, `MinWidth`, `MinHeight`, `Weight`, `Center`,
and `Space`. Custom widgets report natural size by implementing `Measurer`
(`Measure(maxW, maxH int) Size`); a widget without it fills its area.

## Styling

One theme source: the frame. `Theme` is a plain struct with `Title`, `Text`,
`Muted`, `Accent`, `Success`, `Warning`, `Danger`, `Border`, `BorderMuted`,
`Selection`, `Code`, `InlineCode`, `Background`, `Surface`, and `SurfaceAlt`. `Style` is a
plain struct too (`FG`, `BG`, `Bold`, `Dim`, `Italic`, `Underline`, `Reverse`,
`Blink`, `Strike`); a zero `Style` resolves through the frame theme.

```go
theme := onyx.DefaultTheme()
theme.Accent = onyx.Style{FG: onyx.Hex("#00e5a0"), Bold: true}
theme.Surface = onyx.LightDark(onyx.Hex("#ffffff"), onyx.Hex("#161b22"))
theme.SurfaceAlt = onyx.LightDark(onyx.Hex("#f3f5f8"), onyx.Hex("#21262d"))
theme.BorderMuted = onyx.Style{FG: onyx.LightDark(onyx.Hex("#d8dee4"), onyx.Hex("#30363d"))}
theme.Code = onyx.Style{FG: theme.Text.FG, BG: theme.SurfaceAlt}
theme.Background = onyx.LightDark(onyx.Hex("#f6f8fa"), onyx.Hex("#0d1117"))
onyx.Run(context.Background(), app, onyx.WithTheme(theme))
```

**Surfaces and rich rows.** `Block` sets an opaque card surface with
`Style: onyx.Style{BG: th.Surface}`; the background propagates to every child
and border automatically, so text and widgets never need to repeat it. Use
`PaddingX`, `PaddingY`, and `TitleStyle` for breathing room and quiet card
headers. `Dialog` now accepts a `Child` widget tree, explicit `Width`/`Height`,
and `PaddingX`/`PaddingY`, and paints on `Theme.Surface` by default.
`ListItem` adds optional rich fields — `Prefix`/`PrefixStyle`,
`Spans`, right-aligned `Suffix`/`SuffixStyle`, and a muted second line
`Detail`/`DetailSpans` — while simple `ListItem{Text: ...}` rows render as
before. `Markdown` code blocks fill the full width with `Theme.Code`, inline code uses
`Theme.InlineCode` (zero falls back to `Code`), and `Theme.BorderMuted` quiets
quotes and rules. `Buffer.PushBackground` /
`PopBackground` expose the same background inheritance to custom drawing.

Colors are plain values: `Hex`, `RGB`, `Indexed`, `ColorReset`, and adaptive
`LightDark`. `NO_COLOR` drops color while keeping bold and reverse; `TERM=dumb`
emits no styling.

`Style.Render` and `Style.Sprintf` style plain CLI output with the same look:
they follow stdout and stay plain when it is not a terminal. `RenderTo` and
`SprintfTo` take the destination writer. `JoinHorizontal`, `JoinVertical`,
`Pad`, `SetWidth`, `Place`, `Enclose`, `Link`, and `MarkdownText` help format
CLI strings. See `examples/cli`.

## Input, focus, and layers

- **Keys:** printable unmodified runes compare directly (`k == 'q'`). Named
  keys are constants. Modifiers are first class: `onyx.Ctrl('a')`,
  `onyx.Alt('x')`, `onyx.Shift(k)`, `k.Mods()`, `k.Rune()`, `k.String()`.
- **Paste and mouse:** bracketed paste is delivered as events through
  `f.Pastes()` / `f.ConsumePastes()`, never as keys. Pointer input is one
  snapshot from `f.Mouse()` with clicks, releases, drag, wheel, and modifiers.
  `WithMouse` selects `MouseClick` (default), `MouseAll`, or `MouseOff`.
- **Focus:** Tab/Shift+Tab cycle focus; a left click focuses the topmost
  visible interactive widget. `f.SetFocus(w)` moves focus; `f.SetFocus(nil)`
  clears it. Focus is pointer identity, so keep interactive widgets as
  pointers.
- **Layers:** `f.Overlay` paints a non-modal popup above the tree and routes
  pointer input inside it to that layer. `f.Modal` blocks input and focus
  below, traps Tab, and restores focus when it closes.

## Background work and testing

```go
p := onyx.NewProgram(app)
go p.Post(func() { app.add(msg) }) // runs on the draw goroutine, then redraws
err := p.Run(ctx)           // canceling ctx returns ctx.Err()
```

`Program.Quit` stops cleanly from any goroutine; `Program.Redraw` wakes the
loop. `WithFPS` throttles requested frames while staying event-driven.
`Frame.RedrawIn` schedules a frame after a delay. `Frame.Suspend` restores the terminal, runs a
function, then resumes and redraws. Other run options: `WithInline` (main
screen instead of alternate screen), `WithTheme`, `WithColorScheme`,
`WithMouse`, and `WithIO`.

`NewTestFrame` runs the same two-pass pipeline headlessly:

```go
f := onyx.NewTestFrame(40, 3)
var in onyx.Input
f.Type("hello")
f.Draw(func(fr *onyx.Frame) { in.Draw(fr, fr.Rect()) })
f.AssertText(t, "hello")
```

## Examples

Each example is a single small `main.go`:

- [`counter`](examples/counter) — focused buttons and click activation
- [`dialog`](examples/dialog) — list with a modal confirmation
- [`form`](examples/form) — text, masked, and yes/no fields with validation
- [`files`](examples/files) — directory picker
- [`editor`](examples/editor) — multiline `TextArea`
- [`concurrency`](examples/concurrency) — background updates through `Post`
- [`markdown`](examples/markdown) — rendered markdown page
- [`cli`](examples/cli) — styled plain-text output
- [`showcase`](examples/showcase) — premium dashboard with surface cards, rich list rows and a dialog with a widget child

Run one with `go run ./examples/<name>`.

## Docs

- Package docs: <https://pkg.go.dev/github.com/tahadx/onyx>
- [llms.txt](llms.txt) — compact API reference for agents and editors
- [AGENTS.md](AGENTS.md) — contributor contracts and design rules

## Development

```sh
go test ./...
go test -race ./...
golangci-lint run ./...
gofmt -l .
go build ./examples/...
```

All public API lives in package `onyx`; `internal/terminal` and `internal/diff`
are implementation details. MIT licensed.
