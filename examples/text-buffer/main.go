// Text-buffer edits a document of 100,000 lines, kept in an indexed buffer
// (a rope) of which the editor lays out and paints only the lines in view:
// opening it, typing in it and scrolling through it cost what they do in a
// short one.
//
//	go run ./examples/text-buffer
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func document(lines int) string {
	var source strings.Builder
	for i := range lines {
		fmt.Fprintf(&source, "Line %d: editable text, 😀, العربية, עברית\n", i+1)
	}
	return source.String()
}

var (
	page  = ui.Style{Width: s.Fill, Height: s.Fill, Padding: s.Pad(20), Gap: 10}
	title = ui.Style{FontSize: 22, FontWeight: s.Bold}
	area  = ui.Style{Grow: 1, BorderWidth: 1, BorderColor: s.Palette.Border, Radius: 6, Overflow: s.Clip}
)

// view shows the buffer of st, and what it holds, which follows the edits.
func view(st *editor.State) func(c *ui.Context) {
	return func(c *ui.Context) {
		ui.Column(c).Style(page).Children(func() {
			ui.Text(c, "Indexed text input").Style(title)
			ui.Text(c, func() string {
				v := st.Version()
				return fmt.Sprintf("%d lines · %d bytes · version %d", st.Buffer.LineCount(), st.Buffer.Len(), v)
			})
			editor.View(c, st).Style(area).Label("Document").Focus()
		})
	}
}

func newState(lines int) *editor.State {
	return &editor.State{Buffer: editor.NewBuffer(document(lines)), SoftWrap: true, LineNumbers: editor.LineNumbersOff}
}

func main() {
	st := newState(100000)
	mygo.App.WhenReady(func() {
		mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{{Role: mygo.RoleAppMenu}, {Role: mygo.RoleEditMenu}}))
		mygo.NewWindow(mygo.WindowOptions{Title: "Indexed text buffer", Width: 900, Height: 650, Content: ui.View(view(st))})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
