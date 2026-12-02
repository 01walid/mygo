// Docs-demo shows the previews of the pages of native UI's docs: the
// website builds it for browsers (website/docs-demo.ts) and shows a demo in
// a frame wherever a page of docs/ui has a comment
//
//	<!-- preview button 120 -->
//
// naming a demo and the frame's height in pixels. It runs on desktops too:
//
//	go run ./website/docs-demo          # every demo, in a sidebar
//	go run ./website/docs-demo button   # the button's
package main

import (
	"log"
	"os"
	"slices"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// demos are the demos by name, the page of docs/ui they preview: "button"
// is docs/ui/button.md's.
var demos = map[string]func(c *ui.Context){}

// demo adds the demo of a page. A demo's function runs once per window,
// as any view, and keeps its state in signals: those it makes are the
// window's, those its init function makes are shared by its windows.
func demo(name string, view func(c *ui.Context)) {
	if _, ok := demos[name]; ok {
		panic("docs-demo: two demos of " + name)
	}
	demos[name] = view
}

func main() {
	name := ""
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	content := index
	if view, ok := demos[name]; ok {
		content = func(c *ui.Context) { preview(c, view) }
	} else if name != "" {
		log.Fatalf("docs-demo: no demo of %q", name)
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "MyGo UI",
			Width:   720,
			Height:  480,
			Content: ui.View(content),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

var (
	previewStyle = ui.Style{Width: s.Fill, Height: s.Fill, Align: s.Center, Justify: s.Center, Gap: 12, Padding: s.Pad(20)}
	indexPage    = ui.Style{Direction: s.Horizontal, Width: s.Fill, Height: s.Fill}
	indexPane    = ui.Style{Grow: 1, MinWidth: s.Px(0)}
	indexTitle   = ui.Style{Padding: s.Pad(12), TextColor: s.Palette.TextMuted}
)

// preview shows a demo in the middle of the window, as a page of the docs
// frames it. A demo taking the width stretches itself (AlignSelf Stretch).
func preview(c *ui.Context, view func(c *ui.Context)) {
	ui.Column(c).Style(previewStyle).Children(func() { view(c) })
}

// index shows every demo, chosen in a sidebar, to try them all at once.
func index(c *ui.Context) {
	names := make([]string, 0, len(demos))
	for name := range demos {
		names = append(names, name)
	}
	slices.Sort(names)
	chosen := ui.NewSignal(names[0])
	ui.Row(c).Style(indexPage).Children(func() {
		ui.Sidebar(c, chosen, func() {
			ui.SidebarSection(c, "Demos", nil, func() {
				for _, name := range names {
					ui.SidebarItem(c, name, nil, name)
				}
			})
		}).Label("Demos").Style(ui.Style{Width: 200})
		ui.Column(c).Style(indexPane).Children(func() {
			ui.Text(c, func() string { return chosen.Get() + " (docs/ui/" + chosen.Get() + ".md)" }).Style(indexTitle)
			ui.Dynamic(c, func() {
				view := demos[chosen.Get()]
				ui.Untrack(func() struct{} { preview(c, view); return struct{}{} })
			})
		})
	})
}
