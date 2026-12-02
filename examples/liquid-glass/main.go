// Liquid-glass is a gallery of MyGo's Liquid Glass, driven by its sidebar:
// the system's glass over a web page, interactive buttons, scroll edges,
// clarity and blur.
//
//	go run ./examples/liquid-glass
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
)

// The ids of the pages, which are the sidebar's selection.
const (
	pageOverview    = "overview"
	pageNative      = "native"
	pageInteractive = "interactive"
	pageEdges       = "edges"
	pageClarity     = "clarity"
	pageBlur        = "blur"

	titleBarHeight = 52 // the height of an inset title bar
	sidebarWidth   = 220
)

func icon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round">` + shapes + `</svg>`))
}

var (
	overviewIcon    = icon(`<rect x="2" y="2" width="5" height="5" rx="1.3"/><rect x="9" y="2" width="5" height="5" rx="1.3"/><rect x="2" y="9" width="5" height="5" rx="1.3"/><rect x="9" y="9" width="5" height="5" rx="1.3"/>`)
	nativeIcon      = icon(`<rect x="1.5" y="2.5" width="13" height="11" rx="2"/><rect x="3.5" y="4" width="9" height="3" rx="1.5"/>`)
	interactiveIcon = icon(`<path d="M5 2.5v7.5l2-1.5 1.5 3.5 1.5-.7-1.5-3.3H11z"/>`)
	clarityIcon     = icon(`<circle cx="8" cy="8" r="5.5"/><path d="M8 2.5v11"/>`)
	edgesIcon       = icon(`<rect x="2" y="2.5" width="12" height="11" rx="2"/><path d="M2 6h12"/>`)
	blurIcon        = icon(`<path d="M8 1.8C8 1.8 3.5 6.5 3.5 9.5a4.5 4.5 0 0 0 9 0C12.5 6.5 8 1.8 8 1.8z"/>`)
)

// page is a page of the gallery, an item of the sidebar.
type page struct {
	id, label string
	icon      *ui.SVG
}

var sidebarSections = []struct {
	title string
	pages []page
}{
	{"Glass", []page{
		{pageOverview, "Overview", overviewIcon},
		{pageNative, "Over a page", nativeIcon},
		{pageInteractive, "Interactive", interactiveIcon},
		{pageClarity, "Clarity", clarityIcon},
	}},
	{"Effects", []page{
		{pageEdges, "Scroll edges", edgesIcon},
		{pageBlur, "Blur", blurIcon},
	}},
}

func pageLabel(id string) string {
	for _, s := range sidebarSections {
		for _, p := range s.pages {
			if p.id == id {
				return p.label
			}
		}
	}
	return "Overview"
}

type gallery struct {
	page *ui.Signal[string]
	edge *ui.Signal[int]
	// web is the page under the native glass, once the window made it.
	web *ui.Signal[*mygo.WebView]
}

var cards = [][2]ui.Color{
	{ui.Hex("#ef4444"), ui.Hex("#f97316")},
	{ui.Hex("#0ea5e9"), ui.Hex("#6366f1")},
	{ui.Hex("#10b981"), ui.Hex("#14b8a6")},
	{ui.Hex("#a855f7"), ui.Hex("#ec4899")},
}

var sections = [][2]string{
	{"#ff2d55", "#ff9500"},
	{"#5856d6", "#007aff"},
	{"#34c759", "#30d158"},
	{"#bf5af2", "#ff2d55"},
}

var (
	fill     = ui.Style{Width: ui.Fill, Height: ui.Fill}
	muted    = ui.Style{FontSize: 13, TextColor: ui.Palette.TextMuted}
	small    = ui.Style{FontSize: 12, TextColor: ui.Palette.TextMuted}
	bold     = ui.Style{FontWeight: ui.Bold}
	white    = ui.Style{FontWeight: ui.Bold, TextColor: ui.RGB(255, 255, 255)}
	dimWhite = ui.Style{FontSize: 12, TextColor: ui.RGBA(255, 255, 255, 0.6)}
	// panel is a dark box its children are clipped to.
	panel = ui.Style{Radius: 16, Background: ui.Hex("#0b1020"), Overflow: ui.Clip}
	// bar is a pane of glass over the top of a panel.
	bar = ui.Style{Position: ui.Absolute, Top: ui.Px(10), Left: ui.Px(12), Right: ui.Px(12), Height: ui.Px(46),
		Radius: 23, Padding: ui.Pad(0, 14), Direction: ui.Horizontal, Align: ui.Center}
	// over is the top of a panel, its content passing through.
	over = ui.Style{Position: ui.Absolute, Top: ui.Px(0), Left: ui.Px(0), Right: ui.Px(0)}
)

func main() {
	g := &gallery{page: ui.NewSignal(pageOverview), edge: ui.NewSignal(0), web: ui.NewSignal[*mygo.WebView](nil)}
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     "Liquid Glass",
			Width:     1100,
			Height:    720,
			MinWidth:  760,
			MinHeight: 500,
			Hidden:    true,
			// The traffic lights sit inset over the sidebar (macOS); elsewhere
			// the window controls sit in the view's title bar.
			TitleBarStyle:  mygo.TitleBarHiddenInset,
			TitleBarHeight: titleBarHeight,
			Content:        ui.View(g.view),
		})
		win.OnReadyToShow(func() {
			if g.web.Peek() != nil {
				return
			}
			v, err := win.NewWebView(mygo.WebViewOptions{})
			if err != nil {
				log.Print(err)
				return
			}
			g.web.Set(v)
			v.Page().LoadHTML(pageHTML(), "")
			win.Show()
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (g *gallery) view(c *ui.Context) {
	ui.Row(c).Style(fill.With(ui.Style{Align: ui.Stretch})).Children(func() {
		ui.Column(c).Style(ui.Style{Width: ui.Px(sidebarWidth), NoShrink: true, Background: ui.Palette.Surface}).Children(func() {
			ui.Box(c).Style(ui.Style{Height: ui.Px(titleBarHeight), NoShrink: true}).DragWindow()
			ui.Sidebar(c, g.page, func() {
				for _, s := range sidebarSections {
					ui.SidebarSection(c, s.title, nil, func() {
						for _, p := range s.pages {
							ui.SidebarItem(c, p.id, p.icon, p.label)
						}
					})
				}
			}).Style(ui.Style{Grow: 1}).Label("Pages")
		})
		ui.Box(c).Style(ui.Style{Width: ui.Px(1), Background: ui.Palette.Border})
		ui.Column(c).Style(ui.Style{Grow: 1, MinWidth: ui.Px(0)}).Children(func() {
			ui.Row(c).Style(func() ui.Style {
				return ui.Style{Height: ui.Px(titleBarHeight), NoShrink: true, Align: ui.Center,
					Padding: ui.Pad(0, c.TitleBar().Get().Right+20, 0, 20)}
			}).DragWindow().Children(func() {
				ui.Text(c, func() string { return pageLabel(g.page.Get()) }).Style(ui.Style{FontSize: 15, FontWeight: ui.Bold, NoWrap: true})
			})
			ui.Divider(c)
			ui.Dynamic(c, func() {
				switch g.page.Get() {
				case pageNative:
					g.nativePage(c)
				case pageInteractive:
					g.interactivePage(c)
				case pageEdges:
					g.edgesPage(c)
				case pageClarity:
					g.clarityPage(c)
				case pageBlur:
					g.blurPage(c)
				default:
					g.overview(c)
				}
			})
		})
	})
}

// gradient is a box filled with a gradient from a to b.
func gradient(c *ui.Context, s ui.Style, a, b ui.Color) ui.Element {
	return ui.Box(c).Style(s).Draw(func(p *ui.Painter, r ui.Rect) {
		p.FillGradient(r, ui.LinearGradient{From: a, To: b, Angle: 135}, s.Radius)
	})
}

// body is the scrolling content of a page, under its description.
func body(c *ui.Context, desc string, fn func()) {
	ui.ScrollView(c).Style(ui.Style{Grow: 1, Padding: ui.Pad(20, 24), Gap: 16}).Children(func() {
		ui.Text(c, desc).Style(muted)
		fn()
	})
}

func (g *gallery) overview(c *ui.Context) {
	items := []struct {
		page  string
		title string
		body  string
	}{
		{pageNative, "Over a page", "The system's NSGlassEffectView under the content and above a web page."},
		{pageInteractive, "Interactive", "Glass that grows while pressed and lights its rim on hover."},
		{pageEdges, "Scroll edges", "Content scrolling under a bar, fading or frost with macOS's edge."},
		{pageClarity, "Clarity", "Large panes that let more of what is under them read through."},
		{pageBlur, "Blur", "A backdrop blur, even or fading along a gradient."},
	}
	body(c, "What macOS 26 draws, from a button to a toolbar over a web page. Choose a page in the sidebar. A shader draws the same look everywhere.", func() {
		gradient(c, ui.Style{Radius: 18, Padding: ui.Pad(18), Gap: 12}, ui.Hex("#0ea5e9"), ui.Hex("#a855f7")).Children(func() {
			for _, it := range items {
				ui.Column(c).Style(ui.Style{Padding: ui.Pad(16), Gap: 6, Radius: 16}).Material(glass.Glass{}).Children(func() {
					ui.Text(c, it.title).Style(white)
					ui.Text(c, it.body).Style(dimWhite)
					ui.Button(c, "Open").OnClick(func() { g.page.Set(it.page) })
				})
			}
		})
	})
}

func (g *gallery) nativePage(c *ui.Context) {
	ui.Box(c).Style(ui.Style{Grow: 1}).Children(func() {
		ui.Dynamic(c, func() {
			if v := g.web.Get(); v != nil {
				ui.WebView(c, v).Style(fill)
			} else {
				ui.Text(c, "Opening the page…").Style(ui.Style{Padding: ui.Pad(20, 24)})
			}
		})
		ui.Row(c).Style(bar.With(ui.Style{Top: ui.Px(12), Left: ui.Px(16), Right: ui.Px(16), Height: ui.Px(52), Radius: 26})).
			Material(glass.Glass{Native: true}).Children(func() {
			ui.Text(c, "Native glass over the page").Style(bold)
			ui.Spacer(c)
			ui.Text(c, "Scroll it").Style(ui.Style{FontSize: 12})
		})
	})
}

func (g *gallery) interactivePage(c *ui.Context) {
	body(c, "Hover lights the rim; pressing grows the glass.", func() {
		gradient(c, ui.Style{Height: ui.Px(300), Radius: 18}, ui.Hex("#0ea5e9"), ui.Hex("#a855f7")).Children(func() {
			ui.Row(c).Style(ui.Style{Padding: ui.Pad(28), Gap: 12}).Children(func() {
				for _, item := range []struct {
					label string
					tint  ui.Color
				}{
					{"Default", ui.Color{}},
					{"Blue", ui.RGBA(0, 122, 255, 0.45)},
					{"Purple", ui.RGBA(139, 92, 246, 0.55)},
					{"Pink", ui.RGBA(236, 72, 153, 0.45)},
				} {
					ui.Row(c).Style(ui.Style{Padding: ui.Pad(10, 18), Radius: 22}).Role(ui.RoleButton).Focusable().
						Material(glass.Glass{Tint: item.tint, Interactive: true}).
						OnClick(func() { c.Toast(item.label + " pressed") }).
						Children(func() { ui.Text(c, item.label).Style(white) })
				}
			})
			ui.Box(c).Style(ui.Style{Position: ui.Absolute, Left: ui.Px(28), Top: ui.Px(110), Width: ui.Px(220), Height: ui.Px(120),
				Radius: 28, Padding: ui.Pad(16)}).
				Material(glass.Glass{Interactive: true}).
				OnClick(func() { c.Toast("The pane grew") }).
				Children(func() { ui.Text(c, "A pane of interactive glass").Style(white) })
		})
	})
}

// cardList is the content that scrolls under a panel's bar.
func cardList(c *ui.Context, n int, title string) {
	ui.ScrollView(c).Style(fill.With(ui.Style{Padding: ui.Pad(84, 16, 16, 16), Gap: 10})).Children(func() {
		for i := range n {
			a, b := cards[i%len(cards)][0], cards[i%len(cards)][1]
			ui.Row(c).Style(ui.Style{Gap: 12, Align: ui.Center}).Children(func() {
				gradient(c, ui.Style{Width: ui.Px(64), Height: ui.Px(52), Radius: 10}, a, b)
				ui.Column(c).Style(ui.Style{Grow: 1, Gap: 2}).Children(func() {
					ui.Text(c, fmt.Sprintf("%s %d", title, i+1)).Style(white)
					ui.Text(c, "Scroll it under the bar.").Style(dimWhite)
				})
			})
		}
	})
}

func (g *gallery) edgesPage(c *ui.Context) {
	body(c, "Content scrolling under a bar, faded or frosted by macOS's scroll edge effect.", func() {
		ui.Segmented(c, g.edge, "Soft", "Hard", "Progressive blur").Label("Edge")
		ui.Box(c).Style(panel.With(ui.Style{Height: ui.Px(400)})).Children(func() {
			cardList(c, 14, "Content")
			ui.Box(c).Style(func() ui.Style {
				h := []float32{74, 64, 88}[g.edge.Get()]
				return over.With(ui.Style{Height: ui.Px(h)})
			}).MaterialFunc(func() ui.Material {
				switch g.edge.Get() {
				case 0:
					return glass.ScrollEdge{}
				case 1:
					return glass.ScrollEdge{Hard: true}
				}
				return glass.Blur{Radius: 6, Mask: progressive}
			})
			ui.Row(c).Style(bar).Material(glass.Glass{}).Children(func() {
				ui.Text(c, "Scroll edge").Style(white)
			})
		})
	})
}

// progressive is the mask of a blur fading from the top.
var progressive = &ui.LinearGradient{From: ui.RGB(0, 0, 0), To: ui.Transparent, Angle: 180, Start: 0.3, End: 1}

func (g *gallery) clarityPage(c *ui.Context) {
	body(c, "Clarity makes a pane as large as a sidebar clearer, so what is under it reads through. "+
		"The three panes cover the same text and swatches: 0 is macOS's frosted material, 1 is nearly clear. "+
		"Panes up to 100 DIPs, as buttons, keep their material whatever the clarity; it takes full effect from 200.", func() {
		ui.Row(c).Style(ui.Style{Height: ui.Px(340), Gap: 12, Align: ui.Stretch}).Children(func() {
			for _, k := range []struct {
				value float32
				about string
			}{{0, "macOS's material, frosty"}, {0.5, "half the blur"}, {1, "nearly clear"}} {
				// Each pane covers the same busy content, so their blurs
				// compare.
				ui.Box(c).Style(panel.With(ui.Style{Grow: 1, Width: ui.Px(0)})).Children(func() {
					ui.Column(c).Style(ui.Style{Position: ui.Absolute, Top: ui.Px(0), Left: ui.Px(0), Right: ui.Px(0), Bottom: ui.Px(0),
						Padding: ui.Pad(14), Gap: 8}).Children(func() {
						for i := range 9 {
							ui.Row(c).Style(ui.Style{Gap: 8, Align: ui.Center}).Children(func() {
								for j := range 3 {
									a, b := cards[(i+j)%len(cards)][0], cards[(i+j)%len(cards)][1]
									gradient(c, ui.Style{Width: ui.Px(24), Height: ui.Px(24), Radius: 6}, a, b)
								}
								ui.Text(c, fmt.Sprintf("Line %d under the glass", i+1)).Style(white.With(ui.Style{FontSize: 13, NoWrap: true}))
							})
						}
					})
					ui.Column(c).Style(ui.Style{Position: ui.Absolute, Top: ui.Px(28), Left: ui.Px(16), Right: ui.Px(16), Bottom: ui.Px(16),
						Radius: 20, Padding: ui.Pad(14), Gap: 2}).
						Material(glass.Glass{Clarity: k.value}).Children(func() {
						ui.Text(c, fmt.Sprintf("Clarity %g", k.value)).Style(white)
						ui.Text(c, k.about).Style(dimWhite)
					})
				})
			}
		})
	})
}

func (g *gallery) blurPage(c *ui.Context) {
	body(c, "A backdrop blur, even or fading along a gradient, without the glass's rim.", func() {
		ui.Box(c).Style(panel.With(ui.Style{Height: ui.Px(360)})).Children(func() {
			cardList(c, 14, "Blur")
			ui.Box(c).Style(over.With(ui.Style{Height: ui.Px(90)})).Material(glass.Blur{
				Radius: 8,
				Mask:   &ui.LinearGradient{From: ui.RGB(0, 0, 0), To: ui.Transparent, Angle: 180, Start: 0.2, End: 1},
			})
			ui.Row(c).Style(bar).Material(glass.Glass{}).Children(func() {
				ui.Text(c, "Progressive blur").Style(white)
			})
		})
	})
}

// pageHTML is tall enough to scroll under the native toolbar.
func pageHTML() string {
	var b strings.Builder
	b.WriteString(`<html><body style="margin:0;background:#101014;font-family:-apple-system,BlinkMacSystemFont,sans-serif;color:white">`)
	b.WriteString(`<main style="padding:84px 36px 80px">`)
	b.WriteString(`<h1 style="margin:0 0 8px;font-size:38px;line-height:1.1">A web page under Liquid Glass</h1>`)
	b.WriteString(`<p style="margin:0 0 32px;font-size:17px;opacity:.7">Scroll: the page moves under the toolbar, which samples it.</p>`)
	for i := range 12 {
		from, to := sections[i%len(sections)][0], sections[i%len(sections)][1]
		fmt.Fprintf(&b, `<section style="margin:0 0 20px;padding:28px;border-radius:22px;background:linear-gradient(135deg,%s,%s)"><h2 style="margin:0 0 8px;font-size:26px">Section %d</h2><p style="margin:0;font-size:16px;opacity:.85">The glass bends the light along its rim and frosts what is under its middle. Use the wheel, the trackpad, or the arrow keys.</p></section>`, from, to, i+1)
	}
	b.WriteString(`</main></body></html>`)
	return b.String()
}
