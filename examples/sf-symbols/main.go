// SF Symbols shows every SF Symbol the running macOS has, drawn by the
// system through the sfsymbols plugin, in native UI, as SwiftUI's
// Image(systemName:) shows them, with their modifiers: size, color,
// weight, the filled variant, and whether each fills its box or keeps its
// natural size. A search narrows them by name. The grid builds only the
// symbols that show, so thousands scroll as fast as a few. On another OS,
// which has no SF Symbols, it shows a few names with their fallback.
//
//	go run ./examples/sf-symbols
package main

import (
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/sfsymbols"
	"github.com/egoist/mygo/ui"
)

// fewNames are what the window shows where the system lists no symbols,
// the last of them one that no macOS has.
var fewNames = []string{
	"gearshape", "magnifyingglass", "xmark", "checkmark", "plus", "minus",
	"trash", "pencil", "terminal", "globe", "cpu", "keyboard",
	"sidebar.leading", "sidebar.trailing", "rectangle.split.2x1", "rectangle.on.rectangle",
	"arrow.triangle.branch", "doc.text", "note.text", "sparkles",
	"server.rack", "display", "laptopcomputer", "no.such.symbol",
}

// missing is the fallback of a symbol the system has not: a dashed square.
var missing = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-dasharray="3 3"><rect x="3" y="3" width="18" height="18" rx="3"/></svg>`))

// gallery is what the window shows: every name, those the search keeps,
// and the options chosen.
type gallery struct {
	all                 []string
	query               *ui.Signal[string]
	shown               *ui.Memo[[]entry]
	size, color, weight *ui.Signal[int]
	fill, natural       *ui.Signal[bool]
}

// entry is a name the grid shows, at its place among those shown: the
// same name may show twice.
type entry struct {
	name string
	i    int
}

var (
	weights = [...]sfsymbols.Weight{sfsymbols.Light, sfsymbols.Regular, sfsymbols.Semibold, sfsymbols.Black}
	sizes   = [...]float32{16, 24, 32, 48}
	colors  = [...]ui.Color{ui.Palette.Text, ui.Palette.Accent, ui.Palette.TextMuted}

	page    = ui.Style{Width: ui.Fill, Height: ui.Fill}
	toolbar = ui.Style{Direction: ui.Horizontal, Gap: 12, Padding: ui.Pad(16), Align: ui.Center}
	muted   = ui.Style{TextColor: ui.Palette.TextMuted}
	grid    = ui.Style{Grow: 1, Gap: 10, Padding: ui.Pad(0, 16, 16, 16)}
	cell    = ui.Style{Grow: 1, Align: ui.Center, Justify: ui.JustifyCenter, Gap: 10, Padding: ui.Pad(6), Radius: 8,
		Background: ui.Palette.Surface, BorderWidth: 1, BorderColor: ui.Palette.Border}
	stage = ui.Style{Height: ui.Px(48), Align: ui.Center, Justify: ui.JustifyCenter}
	// The cell's width, with long names ending in an ellipsis: the
	// tooltip shows them whole.
	caption = ui.Style{FontSize: 11, TextColor: ui.Palette.TextMuted, AlignSelf: ui.Stretch, TextAlign: ui.AlignCenter, MaxLines: 1}
)

func newGallery(names []string) *gallery {
	if len(names) == 0 {
		names = fewNames
	}
	g := &gallery{all: names, query: ui.NewSignal(""), size: ui.NewSignal(1), color: ui.NewSignal(0), weight: ui.NewSignal(1),
		fill: ui.NewSignal(false), natural: ui.NewSignal(false)}
	g.shown = ui.NewMemoFunc(func() []entry { return g.filter(g.query.Get()) }, slices.Equal[[]entry])
	return g
}

// filter returns the names that hold every word of query.
func (g *gallery) filter(query string) []entry {
	words := strings.Fields(strings.ToLower(query))
	var shown []entry
	for _, n := range g.all {
		keep := true
		for _, w := range words {
			if !strings.Contains(n, w) {
				keep = false
				break
			}
		}
		if keep {
			shown = append(shown, entry{n, len(shown)})
		}
	}
	return shown
}

func (g *gallery) view(c *ui.Context) {
	ui.Column(c).Style(page).Children(func() {
		ui.Row(c).Style(toolbar).Children(func() {
			ui.TextInput(c, g.query).Placeholder("Search").Label("Search symbols").Style(ui.Style{Width: ui.Px(220)})
			ui.Segmented(c, g.size, "16", "24", "32", "48").Label("Size")
			ui.Segmented(c, g.color, "Text", "Accent", "Muted").Label("Color")
			ui.Segmented(c, g.weight, "Light", "Regular", "Semibold", "Black").Label("Weight")
			ui.Checkbox(c, g.fill, "Fill")
			ui.Checkbox(c, g.natural, "Natural size")
			ui.Text(c, func() string { return fmt.Sprintf("%d of %d symbols", len(g.shown.Get()), len(g.all)) }).Style(muted)
			if !sfsymbols.Available() {
				ui.Text(c, "This system has no SF Symbols").Style(muted)
			}
		})
		ui.GridView(c, g.shown, func(e entry) entry { return e }, func(c *ui.Context, e entry, _ ui.ListRow) {
			ui.Column(c).Style(cell).Tooltip(e.name).Children(func() {
				ui.Column(c).Style(stage).Children(func() {
					// The symbol is made again as an option changes.
					ui.Dynamic(c, func() {
						s := sfsymbols.Symbol(c, e.name).Size(sizes[g.size.Get()]).Color(colors[g.color.Get()]).
							Weight(weights[g.weight.Get()]).Fallback(missing)
						if g.fill.Get() {
							s.Fill()
						}
						if g.natural.Get() {
							s.Natural()
						}
					})
				})
				ui.Text(c, e.name).Style(caption)
			})
		}).CellSize(132, 100).Style(grid)
	})
}

func main() {
	g := newGallery(sfsymbols.Names())
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "SF Symbols",
			Width:   1000,
			Height:  720,
			Content: ui.View(g.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
