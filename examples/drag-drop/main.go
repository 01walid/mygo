// Drag-drop exchanges notes, text, URLs and files between two native UI
// windows and other applications. Hold Option (macOS) or Ctrl (elsewhere)
// to request a copy; Cmd (macOS) or Shift (elsewhere) requests a move.
//
// go run ./examples/drag-drop
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

const noteFormat transfer.Format = "application/vnd.mygo.example-note+json"

type note struct {
	ID    int
	Title string
}

type pane struct {
	name   string
	notes  *ui.Signal[[]*note]
	file   string
	status *ui.Signal[string]
	app    *demo
}

type demo struct{ nextID int }

var (
	page    = ui.Style{Width: s.Fill, Height: s.Fill, Padding: s.Pad(20), Gap: 12}
	title   = ui.Style{FontSize: 24, FontWeight: s.Bold}
	muted   = ui.Style{TextColor: s.Palette.TextMuted}
	small   = ui.Style{FontSize: 12, TextColor: s.Palette.TextMuted}
	card    = ui.Style{Padding: s.Pad(14), Radius: 8, BorderWidth: 1, BorderColor: s.Palette.Border, Background: s.Palette.Surface}
	source  = ui.Style{Padding: s.Pad(12), Radius: 8, BorderWidth: 1, BorderColor: s.Palette.Border}
	zone    = ui.Style{Grow: 1, MinHeight: 100, Padding: s.Pad(16), Radius: 8, BorderWidth: 2, BorderColor: s.Palette.Border}
	zoneHot = zone.With(ui.Style{BorderColor: s.Palette.Accent, Background: s.Palette.Surface})
	bold    = ui.Style{FontWeight: s.Bold}
)

func (p *pane) view(c *ui.Context) {
	ui.Column(c).Style(page).Children(func() {
		ui.Text(c, p.name).Style(title)
		ui.Text(c, "Drag a card to the other window, a text editor, or Finder/Explorer. Drop files, text, and URLs here.").Style(muted)
		ui.For(c, p.notes, func(n *note) int { return n.ID }, func(c *ui.Context, n *note) { p.card(c, n) })
		url, _ := transfer.URLData("https://mygo.egoist.dev")
		ui.Box(c).Style(source).DragData(url, transfer.DragOptions{Done: p.completed}).Children(func() {
			ui.Text(c, "Drag the MyGo website URL")
		})
		files, _ := transfer.FileData(p.file)
		ui.Box(c).Style(source).DragData(files, transfer.DragOptions{Done: p.completed}).Children(func() {
			ui.Text(c, "Drag a sample .txt file")
		})
		over := ui.NewSignal(false)
		opts := transfer.DropOptions{Formats: []transfer.Format{noteFormat, transfer.Text, transfer.FileList, transfer.URIList}, Operations: transfer.Copy | transfer.Move}
		ui.Box(c).
			Style(func() ui.Style {
				if over.Get() {
					return zoneHot
				}
				return zone
			}).
			OnDataDragOver(func(_ transfer.Offer, in bool) { over.Set(in) }).
			OnDataDrop(opts, p.receive).
			Children(func() { ui.Text(c, "Drop here").Style(bold) })
		ui.Text(c, p.status).Style(small)
	})
}

// card shows a note, which drags as its Go value to the windows of this
// app, and as text and JSON to other apps.
func (p *pane) card(c *ui.Context, n *note) {
	dragging := ui.NewSignal(false)
	ui.Box(c).
		Style(func() ui.Style {
			if dragging.Get() {
				return card.With(ui.Style{Opacity: s.Frac(0.5)})
			}
			return card
		}).
		Drag(n).
		DragDataFrom(func() transfer.Data {
			frozen := *n
			return transfer.New(transfer.NewItem(
				transfer.Bytes(transfer.Text, []byte(frozen.Title)),
				transfer.Lazy(noteFormat, func() ([]byte, error) { return json.Marshal(frozen) }),
			))
		}, transfer.DragOptions{Operations: transfer.Copy | transfer.Move, Done: func(r transfer.Result) {
			p.completed(r)
			if r.Operation == transfer.Move && r.Err == nil {
				p.notes.Update(func(ns []*note) []*note {
					return slices.DeleteFunc(slices.Clone(ns), func(v *note) bool { return v == n })
				})
			}
		}}).
		OnDragging(dragging.Set).
		Children(func() { ui.Text(c, n.Title) })
}

func (p *pane) completed(r transfer.Result) {
	switch {
	case r.Err != nil:
		p.status.Set(r.Err.Error())
	case r.Canceled:
		p.status.Set("Drag canceled")
	case r.Operation == transfer.Move:
		p.status.Set("Move completed")
	default:
		p.status.Set("Copy completed")
	}
	log.Printf("%s: %s", p.name, p.status.Peek())
}

func (p *pane) receive(drop transfer.Drop) {
	if b, err := drop.Data.Read(noteFormat); err == nil {
		var n note
		if err := json.Unmarshal(b, &n); err != nil {
			p.status.Set(err.Error())
			return
		}
		p.app.nextID++
		n.ID = p.app.nextID
		p.notes.Update(func(ns []*note) []*note { return append(slices.Clone(ns), &n) })
		p.status.Set("Received note: " + n.Title)
	} else if paths, err := drop.Data.Files(); err == nil && len(paths) > 0 {
		p.status.Set("Received files: " + strings.Join(paths, ", "))
	} else if urls, err := drop.Data.URLs(); err == nil && len(urls) > 0 {
		p.status.Set("Received URLs: " + strings.Join(urls, ", "))
	} else if b, err := drop.Data.Read(transfer.Text); err == nil {
		p.status.Set("Received text: " + string(b))
	}
	log.Printf("%s: %s (effect %d)", p.name, p.status.Peek(), drop.Operation)
}

func main() {
	dir, err := os.MkdirTemp("", "mygo-drag-demo-")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	file := dir + "/MyGo drag sample.txt"
	if err := os.WriteFile(file, []byte("A file dragged from MyGo native UI.\n"), 0600); err != nil {
		log.Fatal(err)
	}
	app := &demo{nextID: 2}
	mygo.App.WhenReady(func() {
		for i, name := range []string{"Left", "Right"} {
			p := &pane{
				name:   name,
				file:   file,
				app:    app,
				status: ui.NewSignal("Escape cancels a drag."),
				notes:  ui.NewSignalFunc([]*note{{ID: i + 1, Title: fmt.Sprintf("A note from %s", name)}}, nil),
			}
			mygo.NewWindow(mygo.WindowOptions{Title: "MyGo Drag — " + name, Width: 440, Height: 580, X: 60 + i*480, Y: 80, Content: ui.View(p.view)})
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
