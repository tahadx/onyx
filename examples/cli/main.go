// Command cli styles plain command output with onyx, outside the TUI.
package main

import (
	"flag"
	"fmt"

	"github.com/tahadx/onyx"
)

func main() {
	version := flag.Bool("version", false, "print the onyx version and exit")
	flag.Parse()
	if *version {
		fmt.Println(onyx.Version)
		return
	}

	th := onyx.DefaultTheme()

	fmt.Println(th.Accent.Render("build") + " " + th.Muted.Render("compile the project"))
	fmt.Println(th.Success.Render("✔ build ok") + "  " + th.Muted.Render("12 files in 1.2s"))
	fmt.Println(th.Warning.Render("▲ color mode defaults to auto"))
	fmt.Println(th.Danger.Render("✘ deploy failed"))
	fmt.Println()

	status := onyx.JoinHorizontal(2, th.Accent.Render("build"), th.Success.Render("ok"))
	fmt.Println(onyx.Enclose(status, "status", onyx.BorderRounded))
	fmt.Println(onyx.Link("https://github.com/tahadx/onyx", "docs"))
	fmt.Println()
	fmt.Println(onyx.MarkdownText("## Ship notes\n\n**build** passed."))
}
