package main

import (
	"fmt"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	formRow   = ui.Style{Direction: s.Horizontal, Gap: 12, Align: s.Start}
	formLabel = ui.Style{Width: 90, Padding: s.Pad(6, 0, 0, 0), TextColor: s.Palette.TextMuted}
	formField = ui.Style{Grow: 1, Gap: 4}
	errorText = ui.Style{FontSize: 12, TextColor: s.Palette.Danger}
	display   = ui.Style{FontSize: 28, FontWeight: s.Bold}
	decorated = ui.Style{Italic: true, Underline: true, Strikethrough: true}
	spaced    = ui.Style{FontSize: 12, FontWeight: s.Bold, LetterSpacing: 2, TextColor: s.Palette.TextMuted}
)

// formField lines a label up beside its control, with what describes the
// control under it.
func formEntry(label string, control func()) {
	ui.Row().Style(formRow).Children(func() {
		ui.Text(label).Style(formLabel)
		ui.Column().Style(formField).Children(control)
	})
}

func (g *gallery) text() {
	card("Form", func() {
		name, email, bio := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
		news := ui.NewSignal(false)
		formEntry("Name", func() { ui.TextInput(name).Placeholder("Ada Lovelace").Label("Name") })
		formEntry("Email", func() {
			ui.TextInput(email).Placeholder("ada@example.com").OnSubmit(func() { g.dialog.Set(true) }).Label("Email address")
			ui.Text("Enter opens a dialog.").Style(small)
			ui.Show(func() bool { e := email.Get(); return e != "" && !strings.Contains(e, "@") }, func() {
				ui.Text("Enter an email address, such as ada@example.com.").Style(errorText)
			})
		})
		formEntry("About you", func() {
			ui.TextArea(bio).Placeholder("Multiple lines, with undo, selection and input methods.").Label("About you").
				Style(ui.Style{Height: 110})
			ui.Text(func() string { return fmt.Sprintf("%d characters", utf8.RuneCountInString(bio.Get())) }).Style(small)
		})
		formEntry("Updates", func() { ui.Checkbox(news, "Send me the newsletter") })
		notYet("Form, Field and Fieldset, and DateInput")
	})
	card("Find", func() {
		ui.Text("The quick brown fox jumps over the lazy dog. The dog sleeps; the fox runs on.")
		notYet("FindBar (the code editor has its own)")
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
		notYet("a selection shared by the texts of a container")
	})
}
