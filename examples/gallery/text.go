package main

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	display   = ui.Style{FontSize: 28, FontWeight: s.Bold}
	decorated = ui.Style{Italic: true, Underline: true, Strikethrough: true}
	spaced    = ui.Style{FontSize: 12, FontWeight: s.Bold, LetterSpacing: 2, TextColor: s.Palette.TextMuted}
)

func (g *gallery) text() {
	card("Form", func() {
		name, email, bio := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
		news := ui.NewSignal(false)
		birthday := ui.NewSignal(time.Date(1990, 4, 12, 0, 0, 0, 0, time.Local))
		ui.Form(func() {
			ui.Field("Name", func() { ui.TextInput(name).Placeholder("Ada Lovelace") })
			ui.Field("Email", func() {
				ui.TextInput(email).Placeholder("ada@example.com").OnSubmit(func() { g.dialog.Set(true) })
			}).Description("Enter opens a dialog.").Error(func() string {
				if e := email.Get(); e != "" && !strings.Contains(e, "@") {
					return "Enter an email address, such as ada@example.com."
				}
				return ""
			})
			ui.Field("About you", func() {
				ui.TextArea(bio).Placeholder("Multiple lines, with undo, selection and input methods.").Style(ui.Style{Height: 110})
			}).Description(func() string { return fmt.Sprintf("%d characters", utf8.RuneCountInString(bio.Get())) })
			ui.Fieldset("Optional", func() {
				ui.Field("Birthday", func() { ui.DateInput(birthday) })
				ui.Field("Updates", func() { ui.Checkbox(news, "Send me the newsletter") })
			})
		})
	})
	card("Find", func() {
		const text = "The quick brown fox jumps over the lazy dog. The dog sleeps; the fox runs on."
		finding, query, at := ui.NewSignal(false), ui.NewSignal(""), ui.NewSignal(0)
		ui.Shortcut(ui.Cmd, ui.KeyF, func() { finding.Set(true) })
		ui.Show(func() bool { return !finding.Get() }, func() {
			ui.Button("Find…").Style(ui.Style{AlignSelf: s.Start}).OnClick(func() { finding.Set(true) })
		})
		ui.FindBar(finding, query, func() int {
			if q := query.Get(); q != "" {
				return strings.Count(strings.ToLower(text), strings.ToLower(q))
			}
			return 0
		}, at)
		ui.Text(text)
	})
	card("Typography", func() {
		ui.Text("Display 28").Style(display)
		ui.Text("Italic, underlined and struck through").Style(decorated)
		ui.RichText(ui.Spans{
			{Text: "Rich text mixes "}, {Text: "bold", Style: ui.Style{FontWeight: s.Bold}}, {Text: ", "},
			{Text: "colored", Style: ui.Style{TextColor: s.Palette.Accent}}, {Text: ", "}, {Text: "large", Style: ui.Style{FontSize: 20}},
			{Text: " and "}, {Text: "underlined", Style: ui.Style{Underline: true}}, {Text: " runs in one paragraph."},
		})
		ui.Text("Monospace: func main() {}").Style(mono)
		ui.Text("SPACED CAPITALS").Style(spaced)
		ui.Text("Mixed scripts: English, Ελληνικά, Русский, 日本語, 한국어, العربية, עברית, हिन्दी 🎉").Selectable()
		ui.Text(strings.Repeat("Long text wraps to the width it gets. ", 6)).Style(muted)
		ui.Text(strings.Repeat("A single line that ends with an ellipsis when it does not fit. ", 4)).Style(noWrap)
	})
	card("Text selection", func() {
		ui.Text("Drag across this paragraph, double-click a word or triple-click the paragraph, then copy it.").Selectable()
		ui.RichText(ui.Spans{{Text: "Each text keeps its own selection. "}, {Text: "Bold runs are selected with it.", Style: ui.Style{FontWeight: s.Bold}}}).Selectable()
		// A selection shared by the texts of a container, from a heading
		// to the end of a list, as a web page's.
		ui.Column().Style(ui.Style{Gap: 4, Padding: s.Pad(10), Radius: 8, Background: s.Palette.Surface}).Selectable().Children(func() {
			ui.Text("One selection across texts").Style(ui.Style{FontWeight: s.Bold})
			ui.Text("Drag from this heading down to the last line: the texts of the box are selected as one, and copy as one.")
			ui.Text("— the last line")
		})
	})
}
