// Command form is a small sign-in form. Tab moves between fields, enter
// submits, and ctrl+c quits.
package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/tahadx/onyx"
)

type app struct {
	form     onyx.Form
	login    onyx.Button
	tried    bool
	signedIn bool
}

func (a *app) validate() bool {
	ok := true
	username := &a.form.Fields[0]
	password := &a.form.Fields[1]
	username.Error, password.Error = "", ""
	if strings.TrimSpace(username.Value) == "" {
		username.Error = "enter your username"
		ok = false
	}
	if password.Value == "" {
		password.Error = "enter your password"
		ok = false
	}
	return ok
}

func (a *app) Draw(f *onyx.Frame) {
	a.login.Label = "Sign in"
	th := f.Theme()
	f.Draw(onyx.Center(onyx.MaxWidth(44, onyx.Block{
		Title:   " sign in ",
		Border:  onyx.BorderAll,
		Padding: 1,
		Child: onyx.Column{Gap: 1, Children: []onyx.Widget{
			&a.form,
			&a.login,
			onyx.Text{Text: "tab moves · enter submits · ctrl+c quits", Style: th.Muted},
		}},
	})))

	if a.form.Changed() && a.tried {
		a.validate()
	}
	if a.form.Submitted() || a.login.Activated() {
		a.tried = true
		if a.validate() {
			a.signedIn = true
			f.Quit()
		}
	}
}

func main() {
	a := &app{form: onyx.Form{Fields: []onyx.FormField{
		{Label: "Username"},
		{Label: "Password", Mask: true},
		{Label: "Remember me?", Confirm: true, Value: "yes"},
	}}}
	if err := onyx.RunContext(context.Background(), a); err != nil {
		log.Fatal(err)
	}
	if a.signedIn {
		fmt.Printf("signed in as %s (remember=%s)\n",
			a.form.Fields[0].Value, a.form.Fields[2].Value)
	}
}
