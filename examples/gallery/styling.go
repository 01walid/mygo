package main

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/internal/text"
	"github.com/egoist/mygo/ui"
)

var (
	header   = ui.Style{Padding: ui.Pad(6, 0), Gap: 1}
	accented = ui.Style{Direction: ui.Horizontal, Padding: ui.Pad(8, 12), Gap: 8, Background: ui.Palette.Surface}
	dashed   = ui.Style{Height: 56, Radius: 8, BorderWidth: 2, BorderColor: ui.Palette.Border, Align: ui.Center, Justify: ui.JustifyCenter}
	fillBar  = ui.Style{Height: 30, Padding: ui.Pad(0, 10), Radius: 6, Justify: ui.JustifyCenter}
	onFill   = ui.Style{FontSize: 12, FontWeight: ui.Bold, TextColor: ui.RGB(255, 255, 255)}
	easeRow  = ui.Style{Direction: ui.Horizontal, Height: 18, Align: ui.Center}
	easeName = ui.Style{FontSize: 12, Width: 70, TextColor: ui.Palette.TextMuted}
	easeLane = ui.Style{Grow: 1, Height: 18}
	ball     = ui.Style{Position: ui.Absolute, Width: 18, Height: 18, Radius: 9, Background: ui.Palette.Accent}
	layoutSq = ui.Style{Width: 28, Height: 28, Radius: 6, Background: ui.Palette.Surface, Align: ui.Center, Justify: ui.JustifyCenter}
	price    = ui.Style{FontSize: 28, FontWeight: ui.Bold}
	scrolls  = ui.Style{Height: 150, Radius: 6, BorderWidth: 1, BorderColor: ui.Palette.Border, Overflow: ui.ScrollBoth}
	cells    = ui.Style{Padding: ui.Pad(6), Gap: 4}
	cellRow  = ui.Style{Direction: ui.Horizontal, Gap: 4}
	cursorEx = ui.Style{Padding: ui.Pad(6, 10), Radius: 6, Background: ui.Palette.Surface}
	wrapped  = ui.Style{Direction: ui.Horizontal, Gap: 6}
)

// gradientBar draws a bar filled with g, with label on it.
func gradientBar(c *ui.Context, label string, g ui.LinearGradient) {
	ui.Row(c).Style(fillBar).Draw(func(p *ui.Painter, r ui.Rect) {
		var path ui.Path
		roundRect(&path, r, 6)
		p.FillPathGradient(&path, g)
	}).Children(func() { ui.Text(c, label).Style(onFill) })
}

// roundRect adds r with its corners rounded by radius to p, as CSS rounds
// them.
func roundRect(p *ui.Path, r ui.Rect, radius float32) {
	const k = 1 - 0.5522847498
	x, y, w, h := r.X, r.Y, r.W, r.H
	p.MoveTo(x+radius, y).LineTo(x+w-radius, y).CubeTo(x+w-radius*k, y, x+w, y+radius*k, x+w, y+radius).
		LineTo(x+w, y+h-radius).CubeTo(x+w, y+h-radius*k, x+w-radius*k, y+h, x+w-radius, y+h).
		LineTo(x+radius, y+h).CubeTo(x+radius*k, y+h, x, y+h-radius*k, x, y+h-radius).
		LineTo(x, y+radius).CubeTo(x, y+radius*k, x+radius*k, y, x+radius, y).Close()
}

func (g *gallery) styling(c *ui.Context) {
	ui.Text(c, "Borders, gradients, text decorations, motion along easings, and layout.").Style(muted)
	columns(c,
		func() {
			card(c, "Borders", func() {
				ui.Column(c).Style(header).Children(func() {
					ui.Text(c, "A header with a line below").Style(bold)
					ui.Divider(c)
				})
				ui.Row(c).Style(accented).Children(func() {
					ui.Box(c).Style(ui.Style{Width: 4, Background: ui.Palette.Accent, AlignSelf: ui.Stretch})
					ui.Text(c, "A note with an accent on its left")
				})
				ui.Column(c).Style(dashed).Draw(func(p *ui.Painter, r ui.Rect) {
					var path ui.Path
					roundRect(&path, ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, 7)
					path.Dash(0, 6, 4).Cap(ui.ButtCap)
					p.StrokePath(&path, 2, p.Theme().TextMuted)
				}).Children(func() { ui.Text(c, "Dashed, as a place to drop files").Style(muted) })
				notYet(c, "borders of each side, and dashed borders of elements (drawn here with a path)")
			})
		},
		func() {
			card(c, "Fills", func() {
				blue, yellow := ui.Hex("#2563eb"), ui.Hex("#facc15")
				gradientBar(c, "sRGB", ui.LinearGradient{From: blue, To: yellow, Angle: 90})
				gradientBar(c, "Oklab", ui.LinearGradient{From: blue, To: yellow, Angle: 90, Oklab: true})
				gradientBar(c, "Stops at 40% and 60%", ui.LinearGradient{From: blue, To: yellow, Angle: 90, Start: 0.4, End: 0.6})
				notYet(c, "gradients, radial gradients and stripes as an element's background (drawn here with paths)")
			})
		},
		func() {
			card(c, "Text decorations", func() {
				ui.RichText(c, ui.Spans{{Text: "Search results "}, {Text: "stand out", Style: ui.Style{Background: ui.RGBA(250, 204, 21, 0.45)}},
					{Text: " with a background."}})
				ui.Text(c, "Underlined").Style(ui.Style{Underline: true})
				ui.Text(c, "Struck through").Style(ui.Style{Strikethrough: true})
				ui.Text(c, strings.Repeat("A line cut with an ellipsis. ", 4)).Style(noWrap)
				notYet(c, "wavy and dotted underlines, their colors, thickness and offset")
			})
		},
		func() { g.easings(c) },
		func() {
			card(c, "Layout", func() {
				ui.Row(c).Style(wrapped).Children(func() {
					for _, s := range []string{"1", "2", "3"} {
						ui.Box(c).Style(layoutSq).Children(func() { ui.Text(c, s) })
					}
					ui.Spacer(c)
					ui.Text(c, "Spacer pushes to the end").Style(small)
				})
				ui.Row(c).Style(wrapped.With(ui.Style{Align: ui.End})).Children(func() {
					ui.Text(c, "$42").Style(price)
					ui.Text(c, "/month").Style(muted)
					ui.Spacer(c)
					ui.Text(c, "Align End lines up the bottoms").Style(small)
				})
				ui.Row(c).Style(wrapped).Children(func() {
					ui.Text(c, "Inbox")
					ui.Text(c, "3").Style(ui.Style{FontSize: 10, FontWeight: ui.Bold, Padding: ui.Pad(1, 5), Radius: 8,
						Background: ui.Palette.Danger, TextColor: ui.RGB(255, 255, 255), Pose: ui.Pose{Y: -6}})
					ui.Text(c, "a pose moves a badge up").Style(small)
				})
			})
		},
		func() {
			card(c, "Scrolling both ways", func() {
				ui.Box(c).Style(scrolls).Children(func() {
					ui.Column(c).Style(cells).Children(func() {
						for y := range 12 {
							ui.Row(c).Style(cellRow).Children(func() {
								for x := range 16 {
									ui.Box(c).Style(ui.Style{Width: 56, Height: 28, NoShrink: true, Radius: 4, Align: ui.Center, Justify: ui.JustifyCenter,
										Background: ui.Palette.Accent.Alpha(0.08 + 0.6*float32(x)/16*float32(y)/12)}).Children(func() {
										ui.Text(c, string(rune('A'+x))+itoa(y+1)).Style(ui.Style{FontSize: 11})
									})
								}
							})
						}
					})
				})
			})
		},
		func() {
			card(c, "Cursors", func() {
				ui.Row(c).Style(wrapped).Children(func() {
					for _, k := range []struct {
						name   string
						cursor ui.Cursor
					}{{"ResizeColumn", ui.CursorResizeColumn}, {"ResizeRow", ui.CursorResizeRow}, {"Copy", ui.CursorCopy},
						{"Alias", ui.CursorAlias}, {"ContextMenu", ui.CursorContextMenu}, {"None", ui.CursorNone}} {
						ui.Box(c).Style(cursorEx.With(ui.Style{Cursor: k.cursor})).Children(func() { ui.Text(c, k.name).Style(ui.Style{FontSize: 12}) })
					}
				})
			})
		},
		func() {
			card(c, "Grid", func() { notYet(c, "grid layouts (Grid, ColumnTracks, Fr, spans)") })
		},
	)
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}

// easings moves a ball along each easing, by its pose: a Transition
// animates it, painting each frame.
func (g *gallery) easings(c *ui.Context) {
	card(c, "Motion", func() {
		eased := ui.NewSignal(false)
		ui.Button(c, "Move along each easing").OnClick(func() { eased.Set(!eased.Peek()) })
		for _, e := range []struct {
			name string
			ease ui.Easing
		}{{"Linear", ui.Linear}, {"EaseIn", ui.EaseIn}, {"EaseOut", ui.EaseOut}, {"EaseInOut", ui.EaseInOut}} {
			move := &ui.Transition{Animation: ui.Animation{Duration: 900 * time.Millisecond, Ease: e.ease}, Pose: true}
			ui.Row(c).Style(easeRow).Children(func() {
				ui.Text(c, e.name).Style(easeName)
				ui.Box(c).Style(easeLane).Children(func() {
					ui.Box(c).Style(func() ui.Style {
						s := ball.With(ui.Style{Transition: move})
						if eased.Get() {
							// Across the lane, less the ball.
							s.Pose = ui.Pose{XPercent: 900}
						}
						return s
					})
				})
			})
		}
		notYet(c, "values that loop (Loop), as a spinner turning")
	})
}

var (
	canvas   = ui.Style{Height: 320, Radius: 10, Background: ui.Palette.Surface}
	iconRow  = ui.Style{Direction: ui.Horizontal, Gap: 14, Align: ui.Center}
	gold     = ui.RGB(245, 180, 0)
	drawnFor = ui.Style{FontSize: 14}
)

func (g *gallery) drawing(c *ui.Context) {
	ui.Text(c, "Element.Draw paints with rectangles, shadows, paths and text. This drawing moves with the time of each frame, which paints it again and makes nothing.").Style(muted)
	var caption *text.Layout
	ui.Box(c).Style(canvas).Label("Drawing").Draw(func(p *ui.Painter, r ui.Rect) {
		t := p.Theme()
		p.AnimationFrame()
		phase := float64(p.Now().UnixMilli()%4000) / 4000 * 2 * math.Pi
		// Bars.
		for i := range 12 {
			h := float32(60 + 50*math.Sin(phase+float64(i)*0.6))
			x := r.X + 24 + float32(i)*28
			p.Fill(ui.Rect{X: x, Y: r.Y + r.H - 24 - h, W: 18, H: h}, t.Accent.Alpha(0.35+0.05*float32(i)), 4)
		}
		// A sine wave.
		var wave ui.Path
		for i := 0; i <= 100; i++ {
			x := r.X + 380 + float32(i)*3
			y := r.Y + r.H/2 + float32(60*math.Sin(phase*2+float64(i)/12))
			if i == 0 {
				wave.MoveTo(x, y)
			} else {
				wave.LineTo(x, y)
			}
		}
		p.StrokePath(&wave, 3, t.Danger)
		var dot ui.Path
		dot.Circle(r.X+r.W-70, r.Y+70, 36)
		p.FillPath(&dot, t.Accent)
		if caption == nil {
			caption = ui.ShapeText("Animated at the display's rate", drawnFor, 0)
		}
		p.Text(caption, r.X+24, r.Y+20, t.Text)
	})
	card(c, "Vector images", func() {
		ui.Text(c, "SVGs stay sharp at any size: icons in the color of the text, pictures in their own colors.").Style(muted)
		ui.Row(c).Style(iconRow).Children(func() {
			for _, size := range []float32{16, 24, 40} {
				ui.Icon(c, starIcon).Style(ui.Style{FontSize: size, TextColor: gold})
			}
			// A button lays out its children in a row.
			ui.PrimaryButton(c, "").Label("Done").OnClick(func() { c.Toast("Done") }).Children(func() {
				ui.Icon(c, checkIcon)
				ui.Text(c, "Done").Style(noWrap)
			})
			ui.Image(c, badge).Style(ui.Style{Width: 64, Height: 64, TextColor: gold})
			ui.Image(c, badge).Style(ui.Style{Width: 32, Height: 32, TextColor: gold})
		})
	})
}
