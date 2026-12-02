// Documents is a notes editor of Markdown and text files in native UI,
// built on mygo.NewDocuments: the File menu, a window per note, autosave,
// recovery after a crash, the proxy icon and the edited dot on macOS, and
// notes changed by other apps.
//
//	go run ./examples/documents [file.md…]
package main

import (
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// document is what a note's window does with its document: a
// *mygo.Document[string], or a test's.
type document interface {
	Set(text string)
	Revert() error
	SaveAnyway() error
}

// note is the window of a document: the text its editor shows, and the
// document's state, which the window follows.
type note struct {
	doc   document
	text  *ui.Signal[string]
	state *ui.Signal[mygo.DocumentState]
}

func newNote(doc document, text string, state mygo.DocumentState) *note {
	return &note{doc: doc, text: ui.NewSignal(text), state: ui.NewSignal(state)}
}

var (
	page     = ui.Style{Width: s.Fill, Height: s.Fill}
	conflict = ui.Style{Direction: s.Horizontal, Align: s.Center, Padding: s.Pad(10), Gap: 8, Background: s.Palette.Warning.Alpha(0.15)}
	grow     = ui.Style{Grow: 1}
	editor   = ui.Style{Grow: 1, Height: s.Px(0), Font: "monospace"}
	footer   = ui.Style{Direction: s.Horizontal, Padding: s.Pad(6, 12), Gap: 12}
	small    = ui.Style{FontSize: 12, TextColor: s.Palette.TextMuted}
)

func (n *note) view(c *ui.Context) {
	// What is typed goes to the document, which saves it in place.
	ui.Effect(func() { n.doc.Set(n.text.Get()) })
	ui.Column(c).Style(page).Children(func() {
		ui.Show(c, func() bool { return n.state.Get().Conflict }, func() {
			ui.Row(c).Style(conflict).Children(func() {
				ui.Text(c, "Another app changed this note. Save to keep yours, or revert to theirs.").Style(grow)
				ui.Button(c, "Revert").OnClick(func() { go n.doc.Revert() })
				ui.PrimaryButton(c, "Save").OnClick(func() { go n.doc.SaveAnyway() })
			})
		})
		ui.TextArea(c, n.text).Label("Note").Style(editor).Focus()
		ui.Row(c).Style(footer).Children(func() {
			ui.Text(c, func() string { return fmt.Sprintf("%d words", len(strings.Fields(n.text.Get()))) }).Style(small.With(grow))
			ui.Text(c, func() string {
				switch state := n.state.Get(); {
				case state.Path == "":
					return "Not saved"
				case state.ReadOnly:
					return "Read-only"
				case state.Edited:
					return "Edited"
				}
				return "Saved"
			}).Style(small)
		})
	})
}

func main() {
	mygo.NewDocuments(mygo.DocumentsOptions[string]{
		Types: []mygo.DocumentType{
			{Name: "Markdown Document", Extensions: []string{"md", "markdown"}},
			{Name: "Plain Text", Extensions: []string{"txt"}},
		},
		Read: func(r io.Reader) (string, error) {
			b, err := io.ReadAll(r)
			return string(b), err
		},
		Write: func(w io.Writer, text string) error {
			_, err := io.WriteString(w, text)
			return err
		},
		// Undoing back to what the file has leaves the note unedited.
		Equal: func(a, b string) bool { return a == b },
		Window: func(doc *mygo.Document[string]) *mygo.Window {
			n := newNote(doc, doc.Content(), doc.State())
			win := mygo.NewWindow(mygo.WindowOptions{Width: 640, Height: 480, StateKey: "note", Content: ui.View(n.view)})
			// Reverted, or changed by another app: show the file's text.
			doc.OnReload(func() { win.Update(func() { n.text.Set(doc.Content()) }) })
			doc.OnStateChange(func(s mygo.DocumentState) { win.Update(func() { n.state.Set(s) }) })
			return win
		},
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
