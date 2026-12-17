package onyx

import "testing"

type testRoot func(*Frame, Rect)

func (r testRoot) Draw(f *Frame, area Rect) { r(f, area) }

func TestOverlayBlocksClickThroughAndFocusesChild(t *testing.T) {
	f := NewTestFrame(12, 4)
	var base, option Button
	var owner Button
	base.Label = "base"
	option.Label = "option"
	owner.Label = "owner"
	open := true
	baseClicked := false
	optionClicked := false
	optionFocused := false
	f.Draw(func(fr *Frame) {
		fr.Draw(testRoot(func(fr *Frame, area Rect) {
			base.Draw(fr, Rect{X: 0, Y: 0, Width: 12, Height: 1})
			if open {
				fr.Overlay(&owner, Rect{X: 0, Y: 1, Width: 12, Height: 2}, func(fr *Frame, r Rect) {
					option.Draw(fr, Rect{X: r.X, Y: r.Y, Width: r.Width, Height: 1})
				})
			}
		}))
		baseClicked = baseClicked || base.Activated()
		optionClicked = optionClicked || option.Activated()
		optionFocused = optionFocused || option.Focused()
	})
	if !base.Focused() && !option.Focused() {
		t.Fatal("no widget focused after first draw")
	}

	f.Click(1, 1)
	f.Draw(func(fr *Frame) {
		fr.Draw(testRoot(func(fr *Frame, area Rect) {
			base.Draw(fr, Rect{X: 0, Y: 0, Width: 12, Height: 4})
			if open {
				fr.Overlay(&owner, Rect{X: 0, Y: 1, Width: 12, Height: 2}, func(fr *Frame, r Rect) {
					option.Draw(fr, Rect{X: r.X, Y: r.Y, Width: r.Width, Height: 1})
				})
			}
		}))
		baseClicked = baseClicked || base.Activated()
		optionClicked = optionClicked || option.Activated()
		optionFocused = optionFocused || option.Focused()
	})
	if baseClicked {
		t.Fatal("click passed through the overlay to the base button")
	}
	if !optionClicked {
		t.Fatal("click on overlay option did not activate it")
	}
	if !optionFocused {
		t.Fatal("click on overlay option did not focus it")
	}
}

func TestOverlayBlankAreaBlocksBaseFocus(t *testing.T) {
	f := NewTestFrame(10, 3)
	var base, owner Button
	base.Label = "base"
	owner.Label = "owner"
	baseClicked := false
	f.Draw(func(fr *Frame) {
		fr.Draw(testRoot(func(fr *Frame, area Rect) {
			base.Draw(fr, Rect{X: 0, Y: 0, Width: 10, Height: 3})
			fr.Overlay(&owner, Rect{X: 0, Y: 1, Width: 10, Height: 2}, func(fr *Frame, r Rect) {
				fr.Buffer().PutString(r.X, r.Y, "popup", Style{})
			})
		}))
		baseClicked = baseClicked || base.Activated()
	})
	f.Click(2, 2)
	f.Draw(func(fr *Frame) {
		fr.Draw(testRoot(func(fr *Frame, area Rect) {
			base.Draw(fr, Rect{X: 0, Y: 0, Width: 10, Height: 3})
			fr.Overlay(&owner, Rect{X: 0, Y: 1, Width: 10, Height: 2}, func(fr *Frame, r Rect) {
				fr.Buffer().PutString(r.X, r.Y, "popup", Style{})
			})
		}))
		baseClicked = baseClicked || base.Activated()
	})
	if baseClicked {
		t.Fatal("click in overlay blank area activated the base button")
	}
	if f.focusID != &owner {
		t.Fatalf("click in overlay blank area focused %T, want overlay owner", f.focusID)
	}
}

func TestModalIsolatesInputFocusAndRestoresFocus(t *testing.T) {
	f := NewTestFrame(20, 5)
	var baseText, modalInput Input
	var baseButton, modalButton, modalOwner Button
	baseText.Placeholder = "base"
	baseButton.Label = "base button"
	modalButton.Label = "modal button"
	modalOwner.Label = "owner"
	open := true
	baseActivated := false
	modalActivated := false
	appSawEsc := false

	draw := func() {
		f.Draw(func(fr *Frame) {
			fr.Draw(testRoot(func(fr *Frame, area Rect) {
				baseText.Draw(fr, Rect{X: 0, Y: 0, Width: 20, Height: 2})
				baseButton.Draw(fr, Rect{X: 0, Y: 2, Width: 20, Height: 1})
				if open {
					fr.Modal(&modalOwner, Rect{X: 0, Y: 0, Width: 20, Height: 5}, func(fr *Frame, r Rect) {
						modalInput.Draw(fr, Rect{X: 0, Y: 0, Width: 20, Height: 1})
						modalButton.Draw(fr, Rect{X: 0, Y: 1, Width: 20, Height: 1})
					})
				}
			}))
			baseActivated = baseActivated || baseButton.Activated()
			modalActivated = modalActivated || modalButton.Activated()
			for _, k := range fr.Keys() {
				if k == KeyEscape {
					appSawEsc = true
				}
			}
		})
	}
	// First draw opens the modal and focuses its first child.
	draw()
	if !modalInput.Focused() || baseText.Focused() {
		t.Fatalf("modal focus: modal=%v base=%v", modalInput.Focused(), baseText.Focused())
	}

	// Typing goes to the modal, never the base input.
	f.Type("a")
	draw()
	if got := modalInput.Text(); got != "a" {
		t.Fatalf("modal input = %q, want a", got)
	}
	if got := baseText.Text(); got != "" {
		t.Fatalf("base input received %q while modal open", got)
	}
	if modalActivated {
		t.Fatal("modal button activated unexpectedly")
	}

	// Tab stays inside the modal.
	f.Press(KeyTab)
	draw()
	if !modalButton.Focused() || baseText.Focused() || baseButton.Focused() {
		t.Fatalf("modal tab focus: modal=%v baseInput=%v baseButton=%v", modalButton.Focused(), baseText.Focused(), baseButton.Focused())
	}

	// A click inside the modal focuses its child.
	f.Click(1, 0)
	draw()
	if !modalInput.Focused() {
		t.Fatal("click on modal child did not focus it")
	}

	// A click on the base button is blocked by the modal.
	f.Click(1, 2)
	draw()
	if baseActivated {
		t.Fatal("click reached base button under modal")
	}

	// An unconsumed key reaches the app handler after Frame.Draw.
	f.Press(KeyEscape)
	draw()
	if !appSawEsc {
		t.Fatal("app handler did not see unconsumed key while modal open")
	}

	// Closing the modal restores base focus, so the next key edits the base input.
	open = false
	draw()
	f.Type("z")
	draw()
	if got := baseText.Text(); got != "z" {
		t.Fatalf("base input after modal close = %q, want z", got)
	}
}
