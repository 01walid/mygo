package main

import (
	"fmt"
	"math"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// textinputFonts are the combobox's options.
var textinputFonts = []string{"Arial", "Courier New", "Georgia", "Helvetica", "Times New Roman", "Trebuchet MS", "Verdana"}

var (
	field320  = ui.Style{Width: 320}
	notesArea = ui.Style{Width: 320, MinHeight: 48, MaxHeight: 96}
	form      = ui.Style{Gap: 8}
	formRow   = ui.Style{Direction: s.Horizontal, Gap: 12, Align: s.Center}
	formName  = ui.Style{Width: 72, TextColor: s.Palette.TextMuted}
)

// formField lines a label up beside its control, as a form would.
func formField(label string, control func()) {
	ui.Row().Style(formRow).Children(func() {
		ui.Text(label).Style(formName)
		control()
	})
}

func init() {
	demo("text-input", func() {
		name, notes, greeted := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
		ui.TextInput(name).Placeholder("Name").OnSubmit(func() { greeted.Set(name.Peek()) }).Label("Name").Style(field320)
		ui.TextArea(notes).Placeholder("Notes, on as many lines as you like").Label("Notes").Style(notesArea)
		status(func() string {
			n := utf8.RuneCountInString(notes.Get())
			if g := greeted.Get(); g != "" {
				return fmt.Sprintf("Hello, %s! Notes: %d characters", g, n)
			}
			return fmt.Sprintf("Enter in the name submits it. Notes: %d characters", n)
		})
	})

	// The code editor keeps its text and gives it to the system's input
	// methods through TextInputClient.
	demo("text-input-client", func() {
		st := &editor.State{Buffer: editor.NewBuffer("func main() {\n\tfmt.Println(\"Hello, world\")\n}\n"),
			Label: "Document", LineNumbers: editor.LineNumbersOff}
		ui.Box().Style(framed.With(ui.Style{AlignSelf: s.Center, Width: 400, Height: 120})).Children(func() {
			editor.View(st).Style(fill)
		})
		status(func() string {
			v := st.Version()
			return fmt.Sprintf("%d lines, %d bytes, version %d", st.Buffer.LineCount(), st.Buffer.Len(), v)
		})
	})

	demo("number-input", func() {
		copies, opacity := ui.NewSignal(2.0), ui.NewSignal(0.5)
		ui.Column().Style(form).Children(func() {
			formField("Copies", func() { ui.NumberInput(copies, 1, 99, 1).Label("Copies").Style(ui.Style{Width: 140}) })
			formField("Opacity", func() { ui.NumberInput(opacity, 0, 1, 0.05).Label("Opacity").Style(ui.Style{Width: 140}) })
		})
		status(func() string {
			return fmt.Sprintf("%d copies at %d%% opacity", int(copies.Get()), int(math.Round(opacity.Get()*100)))
		})
	})

	demo("decimal-input", func() {
		price, discount := ui.NewSignal("1234.50"), ui.NewSignal("0.00")
		ui.Column().Style(form).Children(func() {
			formField("Price", func() { ui.DecimalInput(price, "0", "", "0.01").Label("Price").Style(ui.Style{Width: 180}) })
			formField("Discount", func() { ui.DecimalInput(discount, "0", "100", "0.25").Label("Discount").Style(ui.Style{Width: 180}) })
		})
		status(func() string { return "Price " + price.Get() + ", " + discount.Get() + "% off" })
	})

	notYet("search-field", "SearchField")

	demo("combobox", func() {
		font := ui.NewSignal("Georgia")
		ui.Combobox(font, textinputFonts).Label("Font").Style(ui.Style{Width: 240})
		ui.Text("The quick brown fox").Style(func() ui.Style { return ui.Style{Font: font.Get(), FontSize: 20} })
		ui.Spacer() // room below for the options
	})

	notYet("autocomplete", "Autocomplete")
	notYet("token-field", "TokenField")
	notYet("editable-text", "EditableText")
	notYet("find-bar", "FindBar (the code editor has its own)")
}
