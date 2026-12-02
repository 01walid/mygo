// Clipboard demonstrates one data model for copying and dragging a note.
// Run: go run ./examples/clipboard
package main

import (
	"encoding/json"
	"html"
	"log"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

const noteFormat transfer.Format = "application/vnd.mygo.clipboard-note+json"

type note struct{ Title, Body string }

// demo is the window's state, in signals: the note's title and body, and
// what the window tells of the clipboard.
type demo struct {
	title, body, path, status    *ui.Signal[string]
	providers, releases, changes *ui.Signal[int]
	// post runs a function on the main thread, from the clipboard's
	// callbacks: the window's Context.Post.
	post func(func())
}

func newDemo() *demo {
	return &demo{
		title: ui.NewSignal("A portable note"), body: ui.NewSignal("Shared clipboard and drag representations."),
		path: ui.NewSignal(""), status: ui.NewSignal(""),
		providers: ui.NewSignal(0), releases: ui.NewSignal(0), changes: ui.NewSignal(0),
		post: func(fn func()) { fn() },
	}
}

func inc(n int) int { return n + 1 }

func (d *demo) data() transfer.Data {
	frozen := note{d.title.Peek(), d.body.Peek()} // all alternatives describe this same frozen value
	return transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.Text, []byte(frozen.Title+"\n"+frozen.Body)),
		transfer.Bytes(transfer.HTML, []byte("<h1>"+html.EscapeString(frozen.Title)+"</h1><p>"+html.EscapeString(frozen.Body)+"</p>")),
		transfer.Lazy(noteFormat, func() ([]byte, error) {
			d.post(func() { d.providers.Update(inc) })
			return json.Marshal(frozen)
		}),
	))
}

func (d *demo) receive(data transfer.Data) {
	if f, ok := data.Preferred(noteFormat, transfer.Text); ok {
		b, err := data.Read(f)
		if err != nil {
			d.status.Set(err.Error())
			return
		}
		if f == noteFormat {
			var n note
			if err := json.Unmarshal(b, &n); err != nil {
				d.status.Set(err.Error())
				return
			}
			d.title.Set(n.Title)
			d.body.Set(n.Body)
		} else {
			d.body.Set(string(b))
		}
		d.status.Set("Received " + string(f))
	} else if files, err := data.Files(); err == nil {
		d.status.Set("Files: " + strings.Join(files, ", "))
	}
}

func (d *demo) copyNote() {
	err := mygo.Clipboard.Write(d.data(), mygo.ClipboardOptions{OnRelease: func() { d.post(func() { d.releases.Update(inc) }) }})
	if err != nil {
		d.status.Set(err.Error())
	} else {
		d.status.Set("Copied; JSON is produced only if requested")
	}
}

func (d *demo) paste() {
	preferred, _ := transfer.PreferredFormat(mygo.Clipboard.Formats(), noteFormat, transfer.Text, transfer.FileList, transfer.URIList)
	if preferred == "" {
		d.status.Set("No supported clipboard format")
	} else if data, err := mygo.Clipboard.Read(preferred); err != nil {
		d.status.Set(err.Error())
	} else {
		d.receive(data)
	}
}

func (d *demo) flush() {
	if err := mygo.Clipboard.Flush(); err != nil {
		d.status.Set(err.Error())
	} else {
		d.status.Set("Clipboard persisted; provider resources released")
	}
}

func (d *demo) copyFile() {
	if err := mygo.Clipboard.WriteFiles(d.path.Peek()); err != nil {
		d.status.Set(err.Error())
	} else {
		d.status.Set("Copied native file list")
	}
}

var (
	page  = ui.Style{Width: s.Fill, Height: s.Fill, Padding: s.Pad(20), Gap: 12}
	title = ui.Style{FontSize: 24, FontWeight: s.Bold}
	muted = ui.Style{TextColor: s.Palette.TextMuted}
	card  = ui.Style{Padding: s.Pad(16), BorderWidth: 1, BorderColor: s.Palette.Border, Radius: 8}
	over  = card.With(ui.Style{BorderWidth: 2, BorderColor: s.Palette.Accent})
	bold  = ui.Style{FontWeight: s.Bold}
	row   = ui.Style{Direction: s.Horizontal, Gap: 8}
)

func (d *demo) view(c *ui.Context) {
	d.post = c.Post
	ui.Column(c).Style(page).Children(func() {
		ui.Text(c, "Clipboard and drag data").Style(title)
		ui.Text(c, "Copy or drag the same note as text, HTML, or lazy JSON. Paste in another app to use its preferred representation.").Style(muted)
		ui.TextInput(c, d.title).Placeholder("Title").Label("Title")
		ui.TextArea(c, d.body).Label("Body").Style(ui.Style{Height: 90})
		ui.Row(c).Style(row).Children(func() {
			ui.Button(c, "Copy note").OnClick(d.copyNote)
			ui.Button(c, "Paste").OnClick(d.paste)
			ui.Button(c, "Flush").OnClick(d.flush)
		})
		ui.Box(c).Style(card).DragDataFrom(d.data).Children(func() { ui.Text(c, "Drag this note").Style(bold) })
		dragging := ui.NewSignal(false)
		opts := transfer.DropOptions{Formats: []transfer.Format{noteFormat, transfer.Text, transfer.FileList, transfer.URIList}}
		ui.Box(c).Style(func() ui.Style {
			if dragging.Get() {
				return over
			}
			return card
		}).OnDataDragOver(func(_ transfer.Offer, on bool) { dragging.Set(on) }).
			OnDataDrop(opts, func(drop transfer.Drop) { d.receive(drop.Data) }).
			Children(func() { ui.Text(c, "Drop notes, text, or files here") })
		ui.Row(c).Style(row).Children(func() {
			ui.TextInput(c, d.path).Placeholder("Absolute file path").Label("File path").Style(ui.Style{Grow: 1})
			ui.Button(c, "Copy file").OnClick(d.copyFile)
		})
		ui.Textf(c, "JSON requests: %d · Clipboard releases: %d", d.providers, d.releases).Style(muted)
		ui.Textf(c, "Clipboard changes observed: %d", d.changes).Style(muted)
		ui.Text(c, d.status)
	})
}

func main() {
	d := newDemo()
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{Title: "MyGo Clipboard", Width: 640, Height: 580, Content: ui.View(d.view)})
		win.OnClosed(mygo.Clipboard.OnChanged(func() {
			// Observing changes does not request the note's JSON.
			win.Update(func() { d.changes.Update(inc) })
		}))
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
