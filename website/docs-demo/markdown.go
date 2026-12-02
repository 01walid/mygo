package main

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

const demoMarkdown = "### A reply, streamed\n\n" +
	"The parser reads **CommonMark** and *GitHub's* extensions as text comes. Only the block being written is parsed again, so `**bol` is already **bold**.\n\n" +
	"- [x] tables, task lists and ~~strikethrough~~\n- [ ] [links](https://github.com/egoist/mygo) and footnotes\n\n" +
	"```go\nmarkdown.Stream(c, reply, &app.md)\n```\n\n" +
	"| Strategy | Per token |\n|---|--:|\n| Re-parse all | O(n) |\n| **MyGo** | O(open block) |\n\n" +
	"Text comes in at an even pace and fades in. Pick how much shows at a time above, and stream it again.\n"

var (
	demoRevealNames = []string{"Word", "Sentence", "Line", "Paragraph"}
	demoRevealUnits = []markdown.RevealUnit{markdown.ByWord, markdown.BySentence, markdown.ByLine, markdown.ByParagraph}
)

var (
	mdPage     = ui.Style{AlignSelf: s.Stretch, Grow: 1, MinHeight: s.Px(0), Gap: 12}
	mdControls = ui.Style{Direction: s.Horizontal, Gap: 12, Align: s.Center, NoShrink: true}
	mdScroll   = ui.Style{Grow: 1, MinHeight: s.Px(0)}
)

func init() {
	demo("markdown", func(c *ui.Context) {
		var opts markdown.Options
		unit := ui.NewSignal(0)
		ui.Effect(func() { opts.Reveal = &markdown.Reveal{Unit: demoRevealUnits[unit.Get()]} })
		// The reply, streamed again with each click: a run of its own,
		// which the view makes anew.
		run := ui.NewSignal(0)
		ui.Column(c).Style(mdPage).Children(func() {
			// The controls stay at the top as the reply grows below them.
			ui.Row(c).Style(mdControls).Children(func() {
				ui.PrimaryButton(c, "Stream it").OnClick(func() { run.Update(inc) })
				ui.Segmented(c, unit, demoRevealNames...).Label("Stream by")
			})
			ui.ScrollView(c).Style(mdScroll).Children(func() {
				ui.Dynamic(c, func() {
					if run.Get() == 0 {
						markdown.View(c, demoMarkdown, &opts)
						return
					}
					// About 200 bytes a second, as a language model
					// streams: a few bytes each step of the window's clock.
					text, done := ui.NewSignal(""), ui.NewSignal(false)
					var step, cancel func()
					ui.OnCleanup(func() {
						if cancel != nil {
							cancel()
						}
					})
					step = func() {
						n := min(len(demoMarkdown), len(text.Peek())+7)
						for n < len(demoMarkdown) && demoMarkdown[n]&0xC0 == 0x80 {
							n++
						}
						text.Set(demoMarkdown[:n])
						if n == len(demoMarkdown) {
							done.Set(true)
							return
						}
						cancel = c.After(35*time.Millisecond, step)
					}
					ui.Untrack(func() struct{} { step(); return struct{}{} })
					markdown.Stream(c, text, done, &opts)
				})
			})
		})
	})
}
