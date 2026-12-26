package onyx

import (
	"strings"
	"testing"
)

func TestFormRendersAllFieldsAndSyncsValues(t *testing.T) {
	f := NewTestFrame(44, 12)
	fm := Form{Fields: []FormField{
		{Label: "Username", Note: "your account name"},
		{Label: "Password", Mask: true},
		{Label: "Role", Options: []string{"admin", "user"}},
		{Label: "Remember me?", Confirm: true, Value: "yes"},
	}}
	var frameText string
	var changed bool
	draw := func() {
		f.Draw(func(fr *Frame) {
			fm.Draw(fr, NewRect(0, 0, 44, 12))
			if !fr.Painting() {
				changed = fm.Changed()
				frameText = f.Text()
			}
		})
	}
	draw()
	for _, want := range []string{"Username", "your account name", "Password", "Role", "admin", "user", "Remember me?"} {
		if !strings.Contains(frameText, want) {
			t.Fatalf("first draw missing %q:\n%s", want, frameText)
		}
	}
	if fm.Fields[2].Value != "admin" || fm.Fields[3].Value != "yes" {
		t.Fatalf("choice=%q confirm=%q", fm.Fields[2].Value, fm.Fields[3].Value)
	}
	if !fm.Focused() {
		t.Fatal("form is not focused on the first field")
	}

	f.Type("ada")
	draw()
	if fm.Fields[0].Value != "ada" || !changed {
		t.Fatalf("username=%q changed=%v", fm.Fields[0].Value, changed)
	}

	f.Press(KeyTab)
	draw()
	f.Type("secret")
	draw()
	if fm.Fields[1].Value != "secret" || !changed {
		t.Fatalf("password=%q changed=%v", fm.Fields[1].Value, changed)
	}
	if strings.Contains(frameText, "secret") || !strings.Contains(frameText, "******") {
		t.Fatalf("masked password not hidden:\n%s", frameText)
	}

	f.Press(KeyTab)
	draw()
	f.Press(KeyDown)
	draw()
	if fm.Fields[2].Value != "user" || !changed {
		t.Fatalf("role=%q changed=%v", fm.Fields[2].Value, changed)
	}

	f.Press(KeyTab)
	draw()
	f.Press(' ')
	draw()
	if fm.Fields[3].Value != "no" || !changed {
		t.Fatalf("remember=%q changed=%v", fm.Fields[3].Value, changed)
	}

	// An external value update reloads the matching control.
	fm.Fields[2].Value = "admin"
	fm.Fields[1].Value = ""
	draw()
	if fm.Fields[2].Value != "admin" || fm.Fields[1].Value != "" {
		t.Fatalf("external sync role=%q password=%q", fm.Fields[2].Value, fm.Fields[1].Value)
	}
	if strings.Contains(frameText, "******") {
		t.Fatalf("cleared password still masked:\n%s", frameText)
	}
}

func TestFormSubmittedErrorBlockAndExternalUpdate(t *testing.T) {
	f := NewTestFrame(32, 8)
	fm := Form{Fields: []FormField{
		{Label: "Username"},
		{Label: "Password", Mask: true},
	}}
	var submitted bool
	var frameText string
	draw := func() {
		f.Draw(func(fr *Frame) {
			fm.Draw(fr, NewRect(0, 0, 32, 8))
			if !fr.Painting() {
				submitted = fm.Submitted()
				frameText = f.Text()
			}
		})
	}
	draw()
	f.Type("ada")
	draw()
	f.Press(KeyEnter)
	draw()
	if !submitted {
		t.Fatalf("Enter did not report Submitted:\n%s", frameText)
	}

	fm.Fields[0].Error = "enter a username"
	draw()
	if !strings.Contains(frameText, "enter a username") {
		t.Fatalf("error not painted:\n%s", frameText)
	}
	f.Press(KeyEnter)
	draw()
	if submitted {
		t.Fatal("Submitted stayed true while a field had an Error")
	}

	fm.Fields[0].Error = ""
	fm.Fields[0].Value = "bob"
	draw()
	if fm.Fields[0].Value != "bob" || !strings.Contains(frameText, "bob") {
		t.Fatalf("external value update not reflected:\n%s", frameText)
	}
	f.Press(KeyEnter)
	draw()
	if !submitted {
		t.Fatal("Submitted did not recover after clearing the error")
	}
}

func TestFormDisabledFields(t *testing.T) {
	f := NewTestFrame(32, 8)
	fm := Form{Fields: []FormField{
		{Label: "Account", Value: "fixed", Disabled: true},
		{Label: "Password", Mask: true},
	}}
	draw := func() {
		f.Draw(func(fr *Frame) {
			fm.Draw(fr, NewRect(0, 0, 32, 8))
		})
	}
	draw()
	f.Type("x")
	draw()
	if fm.Fields[0].Value != "fixed" {
		t.Fatalf("disabled field changed to %q", fm.Fields[0].Value)
	}
	if fm.Fields[1].Value != "x" {
		t.Fatalf("second field got %q after disabled first field", fm.Fields[1].Value)
	}

	fm.Disabled = true
	f.Press(KeyEnter)
	f.Type("y")
	draw()
	if fm.Fields[1].Value != "x" || fm.Focused() {
		t.Fatalf("disabled form value=%q focused=%v", fm.Fields[1].Value, fm.Focused())
	}
}

func TestFormFocusedFieldShowsBackground(t *testing.T) {
	f := NewTestFrame(20, 5)
	fm := Form{Fields: []FormField{
		{Label: "Username"},
		{Label: "Password", Mask: true},
	}}
	area := NewRect(0, 0, 20, 5)
	f.Draw(func(fr *Frame) { fm.Draw(fr, area) })
	fieldBG := f.Theme().SurfaceAlt
	if got := f.Buffer().Get(15, 1).Style.BG; got != fieldBG {
		t.Fatalf("focused input background = %v, want %v", got, fieldBG)
	}
	if got := f.Buffer().Get(15, 4).Style.BG; got != fieldBG {
		t.Fatalf("unfocused input background = %v, want %v", got, fieldBG)
	}
	if got := f.Buffer().Get(0, 1).Sym; got != "▌" {
		t.Fatalf("focused input spine = %q, want ▌", got)
	}
	if got := f.Buffer().Get(0, 4).Sym; got != "▏" {
		t.Fatalf("unfocused input spine = %q, want ▏", got)
	}

	f.Press(KeyTab)
	f.Draw(func(fr *Frame) { fm.Draw(fr, area) })
	if got := f.Buffer().Get(0, 1).Sym; got != "▏" {
		t.Fatalf("old field kept focused spine %q", got)
	}
	if got := f.Buffer().Get(0, 4).Sym; got != "▌" {
		t.Fatalf("new focused input spine = %q, want ▌", got)
	}
	if got := f.Buffer().Get(0, 3).Style; !got.Bold || got.FG != f.Theme().Accent.FG {
		t.Fatalf("focused label style = %+v, want accent bold", got)
	}
}
