# AGENTS.md

Guidance for coding agents working in this repository.

## What this repo is

`onyx` is an explicit, immediate-mode TUI framework for Go with a pure-Go
terminal backend. Optimize for the simplest idiomatic API: plain
values, one draw contract, one public package, one theme source, and docs that
match the code.

The API is experimental. `Version` is `0.1.0` and may break before 1.0.0.
Do not publish a release or tag until asked.

## One package

This repository is **one Go module and one public package**:
`import "github.com/tahadx/onyx"`.

- Do **not** create public subpackages. Only `internal/terminal` and
  `internal/diff` stay as internal packages.
- Do **not** add `go.mod` files in subdirectories or a `go.work`.
- Do **not** add local `replace` directives or cross-module version hacks.
- Examples import only `github.com/tahadx/onyx`.
- Keep the public surface minimal. Every new exported name is a commitment.

## Scope

Onyx is a terminal UI framework, not a collection of side libraries. Do not
add a pixel framebuffer, an animation engine, icon-font tables, a second
markup language, or a command and flag framework. `Markdown` is the one
markup widget. `Canvas` plots into braille cells. `JoinVertical`,
`JoinHorizontal`, `Pad`, `SetWidth`, `Place`, and `Enclose` format strings.
Core widgets are:

`Text`, `Markdown`, `Block`, `Dialog`, `Input`, `TextArea`, `Button`,
`Checkbox`, `List`, `Tabs`, `Tree`, `Table`, `Menu`, `Radio`, `Dropdown`,
`Form`, `FilePicker`, `Sparkline`, `Chart`, `BarChart`, `Canvas`, `Image`,
`Scroll`, `Progress`, `Spinner`, plus layout `Column`, `Row`, `Width`,
`Height`, `MaxWidth`, `MaxHeight`, `PercentWidth`, `PercentHeight`,
`MinWidth`, `MinHeight`, `Weight`, `Center`, `Space`.

A new widget belongs in the package only if the core API cannot express it in
roughly a screen of example code. Prefer recipes in `examples/` first.

## Commands

```sh
go test ./...
go test -race ./...
golangci-lint run ./...
gofmt -l .
go mod tidy
go build ./examples/...
```

CI runs lint, format, race tests, fuzz smoke, and Windows build/tests on both
Go 1.24 and stable. Keep all green.

## Design contracts

### Widgets and events

The single widget interface is:

```go
type Widget interface {
	Draw(f *onyx.Frame, area onyx.Rect)
}
```

`Draw` claims focus if interactive, processes input, updates state, and
renders in one pass. `Draw` does not return a value. Input results are queried
after `f.Draw` through ordinary methods; there are no callbacks, handlers, or
event structs:

- `Input`: `Text`, `SetText`, `Clear`, `Focused`, `Submitted`, `Changed`;
  `Mask` field
- `TextArea`: `Text`, `SetText`, `Clear`, `Focused`, `Changed`, `SelectedText`;
  `Wrap` field, selection, undo/redo, copy/cut via `Frame.Copy`
- `List`: `Items` field (app-owned rows assigned each frame), `Selected`,
  `SetSelected`, `Focused`, `Changed`, `Activated`; `ListItem` supports optional
  rich two-line rows (`Spans`, `Prefix`/`PrefixStyle`, `Suffix`/`SuffixStyle`,
  `Detail`/`DetailStyle`, `DetailSpans`)
- `Tabs`: `Labels` field, `Selected`, `SetSelected`, `Focused`, `Changed`,
  `Activated`
- `Tree`: `Nodes` field, `Selected`, `SelectedID`, `SelectedText`,
  `SelectedNode`, `Focused`, `Changed`, `Activated`, `Expand`, `Collapse`,
  `Toggle`
- `Button`: `Label`, `Focused`, `Activated`
- `Checkbox`: `Checked`, `SetChecked`, `Changed`, `Focused`
- `Scroll`: `Offset`, `SetOffset`, `ContentHeight`, `VisibleHeight`,
  `MaxOffset`, `Child`, `Disabled`; wheel and focus reveal
- `Table`: `Headers`, `Rows`, `Widths`, `Align`, `Footer`, `Selected`,
  `SetSelected`, `Focused`, `Changed`, `Activated`; pointer, same value every
  frame. Selection is widget-owned, like `List`
- `Menu`: `Items`, `Horizontal`, `Selected`, `SetSelected`, `Focused`,
  `Changed`, `Activated`
- `Radio`: `Options`, `Selected`, `SetSelected`, `Focused`, `Changed`
- `Dropdown`: `Options`, `Selected`, `SetSelected`, `Open`, `Focused`, `Changed`;
  the open list is an overlay and the layout height stays one row
- `Form`: `Fields []FormField`, `Submitted`, `Changed`, `Focused`;
  `FormField{Label, Note, Value, Options, Confirm, Mask, Disabled, Error}`.
  Renders all fields together; controls are focusable and Tab moves between
  them. Text, choice, or yes/no field: a non-empty `Options` is a choice and
  `Confirm` is ignored. Enter in a focused text input reports `Submitted` when
  no field has a non-empty `Error`. Non-empty `Error` paints under the field
  in the danger style and blocks `Submitted`. App writes `Value` to reload;
  `Mask` hides text; `Disabled` renders read-only. The active field's label
  uses the accent style.
- `FilePicker`: `Dir`, `ShowHidden`, `Path`, `Changed`, `Activated`,
  `Focused`; one directory at a time
- `Markdown`: value widget. `Text`, `Style`. `MarkdownText` renders the same
  subset for stdout. `MarkdownTextTo` follows the writer

Per-frame query methods reset on the next `Draw`. After input, the engine
runs `Draw` a second time with no events before presenting the frame.
`Frame.Painting` is true only on that pass; a modal opening or closing focus
also triggers a paint pass. Side effects belong on the pass where it is false.
`f.Redraw` is for timers. Every interactive widget exposes `Changed` for user
input that moves a value or selection, `Activated` for the primary action, and
`Submitted` for text commit; setters never report `Changed`.

Interactive widgets are pointer receivers with interaction state on the
widget (no registry). Display widgets are value receivers. Zero values must be
usable, and interactive widgets expose `Disabled bool`.

Avoid duplicated app state: apps own data and pass view data in (for example
`List.Items`); widgets own only interaction state such as focus, selection,
and scroll position. Do not add widget-owned item stores or `SetItems`-style
sync methods.

### Input and consumption

- One key API: `for _, k := range f.Keys() { switch k { ... } }`.
- Printable unmodified keys are rune values (`'q'`, `' '`); named keys are
  `Key` constants (`onyx.KeyEnter`, `onyx.KeyDown`). Modifiers are first
  class: `Ctrl(k)`, `Alt(k)`, `Shift(k)`, `Mods()`, `WithMod`, and `String`.
  `IsRune()` is for unmodified printable runes; `Rune()` is the base rune.
- A widget that handles a key calls `f.ConsumeKey(k)`. Application handlers
  normally run after `f.Draw` and see only unconsumed keys.
- Bracketed paste is an event, never rune keys: `f.Pastes()` and
  `f.ConsumePastes()`. Focused `Input`/`TextArea` consume paste (Input maps
  newlines/tabs to spaces; TextArea inserts atomically).
- Pointer input is one snapshot: `m := f.Mouse()` with `X`, `Y`, `Known`,
  `Moved`, `Clicked`, `Released`, `Down`, `Button`, `Wheel`, `WheelX`,
  `Mods`. Do not add separate mouse query methods. A widget that handles
  pointer input calls `f.ConsumeMouse()`; built-in widgets do. `WithMouse`
  selects `MouseClick` (default), `MouseAll`, or `MouseOff`.
- Focus is pointer identity: pass the same widget pointer every frame.
  Tab/Shift+Tab move focus; a left click focuses the topmost visible
  registered widget. Focus clips to the visible viewport. `SetFocus(w)` moves
  focus for this draw; `SetFocus(nil)` clears it so the first widget does not
  take focus. `Focus` and `SetFocus` panic when the widget value is not
  comparable.
- Layers: `Frame.Overlay(owner, area, paint)` registers a non-modal popup;
  pointer input inside its visible area routes only to it. `Frame.Modal(owner,
  area, paint)` requires a comparable pointer owner, blocks key/pointer input
  and focus below it, traps Tab inside it, and restores focus when it closes.
  Layers paint after the tree and before `f.Draw` returns; register them
  during `Draw`.
- `Frame.Quit()` ends the loop cleanly. There is no exported quit error.
  Ctrl+C always quits.

### Programs and background work

- `Run(ctx, app, opts...)` is the simple entry point; `NewProgram(app,
  opts...)` adds `Post(fn)`, `Redraw()`, `RedrawIn(d)`, `Run(ctx)`,
  `Exit()`, and `Quit()` for background goroutines and lifecycle control. An
  app implements `App` with `Draw(f *Frame)`; `DrawFunc` adapts a plain
  function and also implements `App`.
- `Post` must run closures on the draw goroutine before the next frame; do
  not require locks or concurrent widget access. `Program.Quit` stops cleanly
  from any goroutine. `Frame.Suspend(fn)` restores the terminal, runs `fn`,
  then resumes and redraws. `Run` returns nil for `Quit`, Ctrl+C, and
  SIGINT/SIGTERM/SIGHUP, and returns `ctx.Err()` when ctx is canceled before
  opening the terminal or during the loop. `Program.Exit` distinguishes the
  nil reasons. SIGTSTP restores the terminal and stops the process; SIGCONT
  resumes and redraws.
- Keep the engine event-driven by default (FPS 0) and restore the terminal on
  every exit path, including panics. `WithFPS` throttles requested frames
  without redrawing while idle, and `RedrawIn` works in both modes.
  `WithInline` stays on the main screen; the default still enters the
  alternate screen. `WithMouse` selects pointer reporting (default
  `MouseClick`). `WithIO` selects terminal files instead of stdio.

### Frame

Keep `Frame` minimal and canonical:

- `Draw`, `Rect`, `Theme`, `SetTheme`, `Buffer`
- `Keys`, `ConsumeKey`, `Pastes`, `ConsumePastes`
- `Mouse`, `ConsumeMouse`, `SetCursor`
- `Copy(text)`
- `Time`, `Redraw`, `RedrawIn`, `Quit`, `Painting`
- `SetFocus`, `FocusFallback`, `Suspend`
- `Focus(w, area) bool` for widgets
- `Overlay(owner, area, paint)` and `Modal(owner, area, paint)` layers

Do not add aliases or duplicate input/output systems. Add a separate file
when growing a subsystem rather than bloating `frame.go`.

### Layout and geometry

- `Rect` is the only geometry type.
- Layout is structural: `Column{Gap, Children}`, `Row{Gap, Children}`, and
  `Block{Title, Border, Padding, Child}`. Children size naturally; lists and
  tables fill leftover space. Custom widgets with natural size implement the
  exported `Measurer` (`Measure(maxW, maxH) Size`); widgets without it fill.
  `Width(n, w)` and `Height(n, w)` fix a widget's size; `MaxWidth(n, w)` and
  `MaxHeight(n, w)` cap it; `PercentWidth` and
  `PercentHeight` take a percentage of the parent; `MinWidth` and `MinHeight`
  set a floor; `Weight(n, w)` shares leftover main-axis space proportionally;
  `Center(w)` centers a natural or filling widget; `Space{}` expands across
  leftover space. Containers clip children to their allocated rects.
- Do not reintroduce `VStack`/`HStack`, `Fixed`/`Flex` constraint stacks, or
  another layout/geometry model. Keep layout fields plain (no builder methods
  or chains).
- `Block` handles its own inner calculation; app code must not need
  `Inner(rect)` or manual inset math. `Block` supports `PaddingX`/`PaddingY`
  overrides, `TitleStyle`, and `Style.BG` opaque surfaces (background is
  propagated to children). `Dialog` accepts a `Child` widget tree plus
  `Width`/`Height`/`Padding`/`PaddingX`/`PaddingY` and defaults to one-cell
  padding and the `Surface` background.

### Styling

- One theme source: the frame (`WithTheme` / `TestFrame.SetTheme`, read with
  `f.Theme()`). Do not add package-global theme state or style helpers.
- `Theme` is a plain struct with exported slots: `Title`, `Text`, `Muted`,
  `Accent`, `Success`, `Warning`, `Danger`, `Border`, `BorderMuted`,
  `Selection`, `Code`, `InlineCode`, and `Color` slots `Background`, `Surface`, and
  `SurfaceAlt`. Customize by assigning fields; do not add a builder chain of
  `With*` methods. Zero `BorderMuted` falls back to `Border`; zero surfaces
  stay transparent. `Buffer.Put` inherits the active background (theme
  `Background` or the top `Buffer.PushBackground`) for cells with zero BG.
  `Block.Style.BG` fills a surface and pushes that background for its border
  and child; `Dialog` defaults to `Theme.Surface`.
- `Style` is a plain struct with exported color/modifier fields: `FG`, `BG`,
  `Bold`, `Dim`, `Italic`, `Underline`, `Reverse`, `Blink`, `Strike`. Colors are plain values and
  `LightDark` returns an adaptive `Color` usable in any Style or Theme field.
  Do not add chain methods like `NewStyle().Fg(...).Bold()`.
- Widgets resolve zero `Style` through the frame theme; an explicit `Style`
  merges over the widget default (`mergeStyle`, `resolveWidget`).
- Text and body widgets default to `Theme.Text`, chrome to `Theme.Border`,
  metrics/buttons to `Theme.Accent`, muted text to `Theme.Muted`, selection to
  `Theme.Selection`. Do not hardcode colors in widgets when a theme slot
  exists. Under `NO_COLOR` the TUI keeps text attributes (bold, underline,
  reverse) and drops color; `TERM=dumb` emits no SGR. Focused and selected
  widget styles are bold so they remain visible in monochrome terminals;
  focused `Input` fields paint a `Theme.Selection` background and Form
  labels highlight with the accent style.

### Testing

- Use `onyx.NewTestFrame(width, height)` for headless widget/app tests.
- Drive input with `Press`, `Type`, `Paste`, `Click`, `ClickButton`,
  `ClickMods`, `MouseDown`, `MouseDownMods`, `MouseMove`, `MouseUp`,
  `MouseUpMods`, `Wheel`, `WheelX`, `Resize` (package tests may use internal
  events for edge cases). `Paste` follows the real paste path, not key
  presses. Use `AssertText`/`AssertFrame` for output and `Copied` for
  clipboard assertions.
- `TestFrame.Draw` runs the same two-pass pipeline as the live loop (input
  pass, then a paint pass with `Painting` set, plus a paint pass when a modal
  opens or closes focus); read per-frame query results inside the draw
  callback, not after `Draw` returns. `TestFrame.Err` is the error from
  `Suspend`.
- Assertion helpers accept `onyx.TestingT` (`Helper`, `Fatalf`), not
  `*testing.T`, so the package never imports `testing`.
- `main_test.go` pins truecolor via the internal profile override; keep test
  output independent of the runner's environment.
- Add a regression test with every behavior change.

## Adding a widget

1. Put it in `<name>.go` with `Draw(f *onyx.Frame, area onyx.Rect)`.
2. Use a value receiver for display widgets, pointer receiver for interactive
   ones; expose `Disabled bool` and `Focused()` when interactive.
3. Call `f.Focus(w, area)` inside `Draw` for interactive widgets.
4. Consume handled keys with `f.ConsumeKey(k)` and expose per-frame results
   through a method.
5. Resolve zero styles through the frame theme.
6. Implement `measure(maxW, maxH) metrics` for built-in widgets with a
   natural size; external custom widgets implement the exported `Measurer`
   (`Measure(maxW, maxH) Size`). Widgets without sizing fill their area.
7. Add `<name>_test.go` covering rendering, input, disabled, and focus behavior.
8. Update the widget list in `README.md` and `llms.txt`.

## Docs and agent context

- **API changes update every reference in the same change.** After adding,
  renaming, or removing an exported function, type, method, field, option, or
  widget, search for the old name and update every place it is documented or
  used: `README.md`, `llms.txt`, `doc.go` and package/widget comments,
  `AGENTS.md`, tests, and `examples/`. Leave no stale references behind.
- `README.md`, package docs, and `llms.txt` must show the **real** API. If you
  change an exported function or behavior, update docs in the same change.
- `llms.txt` is the compact entry point for agents; keep it current.
- Keep examples small single-file programs: each directory is one short
  `main.go` that demonstrates one clear thing. Do not add per-example READMEs.
- Prefer examples that compile. Run `go build ./examples/...` and tests after
  doc/API edits.
- Package comments describe the package's job and contracts, not internals.
- Keep committed source free of temporary notes, generated `graphify-out/`,
  and agent scratch files.

## Definition of done

- `go test ./...`, `go test -race ./...`, `golangci-lint run ./...`, and
  `gofmt -l .` (empty output) pass.
- Docs and examples match the implementation and compile.
- No stale references to renamed or removed APIs remain in docs, examples,
  comments, tests, or `llms.txt`.
- No public subpackages, duplicate geometry/layout/styling stacks, dead
  exported types, or unrelated dependencies.
