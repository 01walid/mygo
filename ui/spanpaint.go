package ui

import (
	"math"
	"sync/atomic"

	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/internal/text"
	"github.com/egoist/mygo/style"
)

// TextShadow is a shadow that text casts, as CSS's text-shadow, which
// NewTextShadow makes. The zero TextShadow casts none.
type TextShadow struct {
	x, y, blur float32
	color      style.Color
}

// NewTextShadow returns the shadow of the shapes of glyphs, offset by x
// and y DIPs and blurred by blur, in c, for a Span's Shadow:
//
//	ui.Span{Text: "Sale", Shadow: ui.NewTextShadow(0, 2, 3, s.Palette.Accent)}
//
// Texts cast the shadows that are made, so that apps that make none do
// not link their painting.
func NewTextShadow(x, y, blur float32, c style.Color) TextShadow {
	linkTextShadows()
	return TextShadow{x: x, y: y, blur: max(blur, 0), color: c}
}

// TextStroke is a stroke of the outlines of glyphs, as CSS's
// -webkit-text-stroke, which NewTextStroke makes. The zero TextStroke
// strokes none.
type TextStroke struct {
	width float32
	color style.Color
}

// NewTextStroke returns the stroke of the outlines of glyphs width DIPs
// wide in c, under their fill, as CSS's -webkit-text-stroke with
// paint-order: stroke fill, for a Span's Stroke: half of it shows around
// each glyph, a halo that keeps a label readable over what is behind it.
//
//	ui.Span{Text: "Sale", Stroke: ui.NewTextStroke(2, s.Palette.Background)}
//
// Texts stroke only with the strokes that are made, so that apps that
// make none do not link their painting.
func NewTextStroke(width float32, c style.Color) TextStroke {
	linkTextStrokes()
	return TextStroke{width: max(width, 0), color: c}
}

// TextObject is an inline object of a text (Span.ObjectWidth): its rune
// in the text, and its box in the element.
type TextObject struct {
	Index int
	Rect  Rect
}

// glyphPainter paints a text's glyphs otherwise than as they fill:
// their shadows, or their strokes.
type glyphPainter func(p *Painter, l *text.Layout, x, y float32, g *glyphLook)

var shadowPainter, strokePainter atomic.Pointer[glyphPainter]

// glyphLook gives the fill, the shadow and the stroke of the glyphs of a
// text: the text's (ts), or those of its runs (tn, colors) that set them.
type glyphLook struct {
	ts     *textStyle
	tn     *textNode
	colors []style.Color
}

// at returns the fill, shadow and stroke of the glyphs of a cluster.
func (g *glyphLook) at(cluster int) (style.Color, TextShadow, TextStroke) {
	fill, sh, st := g.ts.color, g.ts.shadow, g.ts.stroke
	if g.tn != nil {
		if k := g.tn.spanAt(cluster); k >= 0 {
			sp := &g.tn.spans[k]
			fill = g.colors[k]
			if sp.Shadow != (TextShadow{}) {
				sh = sp.Shadow
			}
			if sp.Stroke != (TextStroke{}) {
				st = sp.Stroke
			}
		}
	}
	return fill, sh, st
}

// linkTextShadows and linkTextStrokes publish the painting of shadows and
// strokes, as NewTextShadow and NewTextStroke are called.
func linkTextShadows() {
	if shadowPainter.Load() == nil {
		fn := glyphPainter((*Painter).textShadows)
		shadowPainter.Store(&fn)
	}
}

func linkTextStrokes() {
	if strokePainter.Load() == nil {
		fn := glyphPainter((*Painter).textStrokes)
		strokePainter.Store(&fn)
	}
}

// textShadows paints the shadows the glyphs of a text cast, under them
// and their strokes.
func (p *Painter) textShadows(l *text.Layout, x, y float32, look *glyphLook) {
	sys := p.e.text
	s := p.scale
	start := int32(len(p.s.Glyphs))
	for li := range l.Lines {
		line := &l.Lines[li]
		for _, g := range line.Glyphs {
			if g.Object {
				continue
			}
			fill, sh, _ := look.at(g.Cluster)
			fill = p.e.theme.Resolve(fill)
			if sh.color.A == 0 || fill.A == 0 {
				continue
			}
			// The blur reaches three sigmas, of half the blur each.
			reach := sh.blur * 1.5
			gx, gy := x+g.X+sh.x, y+line.Y+sh.y
			if gy-reach > p.clip.Y+p.clip.H || gy+line.Height+reach < p.clip.Y {
				continue
			}
			pen := gx * s
			gi := sys.ShadowGlyph(g.Font, g.ID, s, pen, text.ShadeOf(fill.R, fill.G, fill.B), false, true, sh.blur/2*s)
			if !gi.OK {
				continue
			}
			c := p.e.theme.Resolve(sh.color).Alpha(p.opacity)
			p.s.Glyphs = append(p.s.Glyphs, scene.Glyph{
				X: float32(math.Floor(float64(pen))) + gi.Left, Y: sys.Baseline((y+g.Y+sh.y)*s) + gi.Top, W: float32(gi.W), H: float32(gi.H),
				U: gi.X, V: gi.Y, UW: gi.W, VH: gi.H, Color: sceneColor(c),
			})
		}
	}
	if end := int32(len(p.s.Glyphs)); end > start {
		p.s.Ops = append(p.s.Ops, scene.Op{Kind: scene.OpGlyphs, Start: start, End: end, Transform: p.xf})
	}
}

// textStrokes paints the strokes of the glyphs of a text, under the
// glyphs.
func (p *Painter) textStrokes(l *text.Layout, x, y float32, look *glyphLook) {
	sys := p.e.text
	s := p.scale
	start := int32(len(p.s.Glyphs))
	for li := range l.Lines {
		line := &l.Lines[li]
		if y+line.Y > p.clip.Y+p.clip.H || y+line.Y+line.Height < p.clip.Y {
			continue
		}
		baseline := sys.Baseline((y + line.Baseline) * s)
		for _, g := range line.Glyphs {
			if g.Object {
				continue
			}
			fill, _, st := look.at(g.Cluster)
			if st.width <= 0 || st.color.A == 0 {
				continue
			}
			fill = p.e.theme.Resolve(fill)
			pen := (x + g.X) * s
			gi := sys.StrokeGlyph(g.Font, g.ID, s, pen, text.ShadeOf(fill.R, fill.G, fill.B), false, true, st.width*s)
			if !gi.OK {
				continue
			}
			gb := baseline
			if g.Y != line.Baseline {
				gb = sys.Baseline((y + g.Y) * s)
			}
			c := p.e.theme.Resolve(st.color).Alpha(p.opacity)
			p.s.Glyphs = append(p.s.Glyphs, scene.Glyph{
				X: float32(math.Floor(float64(pen))) + gi.Left, Y: gb + gi.Top, W: float32(gi.W), H: float32(gi.H),
				U: gi.X, V: gi.Y, UW: gi.W, VH: gi.H, Color: sceneColor(c),
			})
		}
	}
	if end := int32(len(p.s.Glyphs)); end > start {
		p.s.Ops = append(p.s.Ops, scene.Op{Kind: scene.OpGlyphs, Start: start, End: end, Transform: p.xf})
	}
}

// glyphEffects paints the shadows and the strokes of a text's glyphs, of
// a text or runs that have them, as only apps that make them link.
func (p *Painter) glyphEffects(l *text.Layout, x, y float32, look *glyphLook, shadows, strokes bool) {
	if shadows || look.ts.shadow.color.A > 0 {
		if fn := shadowPainter.Load(); fn != nil {
			(*fn)(p, l, x, y, look)
		}
	}
	if strokes || look.ts.stroke.width > 0 && look.ts.stroke.color.A > 0 {
		if fn := strokePainter.Load(); fn != nil {
			(*fn)(p, l, x, y, look)
		}
	}
}

// styledText paints a text without runs of its own in its style: its
// background, the shadows and strokes of its glyphs, the glyphs, and its
// lines.
func (p *Painter) styledText(l *text.Layout, x, y float32, ts *textStyle) {
	if ts.background.IsSet() {
		p.textBackground(l, x, y, ts.background)
	}
	p.glyphEffects(l, x, y, &glyphLook{ts: ts}, false, false)
	p.Text(l, x, y, ts.color)
	p.decorateAs(l, x, y, 0, len(l.Runes), ts.color, ts.underline, ts.strike, &ts.lines)
}

// plain reports whether a text paints its glyphs and plain lines alone.
func (ts *textStyle) plain() bool {
	return !ts.background.IsSet() && ts.shadow == (TextShadow{}) && ts.stroke == (TextStroke{}) && !ts.lines.fancy()
}

// textBackground fills the lines of l behind them in c.
func (p *Painter) textBackground(l *text.Layout, x, y float32, c style.Color) {
	for li := range l.Lines {
		line := &l.Lines[li]
		if line.Width > 0 {
			p.Fill(Rect{x + line.X, y + line.Y, line.Width, line.Height}, c, 0)
		}
	}
}

// selectionColor returns the highlight of the text's selection.
func (ts *textStyle) selectionColor() style.Color {
	if ts.selection.IsSet() {
		return ts.selection
	}
	return style.Palette.Selection
}

// glyphRuns calls fn with each run of the glyphs of a line in one run of
// the text: the run's index (-1 past the runs), its glyphs [i, j), and
// its left and right, from the left of the text.
func (tn *textNode) glyphRuns(line *text.Line, fn func(k, i, j int, x0, x1 float32)) {
	gs := line.Glyphs
	for i := 0; i < len(gs); {
		k := tn.spanAt(gs[i].Cluster)
		x0, x1 := float32(math.MaxFloat32), float32(-math.MaxFloat32)
		j := i
		for ; j < len(gs) && tn.spanAt(gs[j].Cluster) == k; j++ {
			x0, x1 = min(x0, gs[j].X), max(x1, gs[j].X+gs[j].Advance)
		}
		fn(k, i, j, x0, x1)
		i = j
	}
}

// hugs reports whether run k's background hugs its glyphs, padded and
// rounded, rather than filling its lines.
func (tn *textNode) hugs(k int, st *Style) bool {
	sp := &tn.spans[k]
	return st.Radius > 0 || sp.PaddingX > 0 || sp.PaddingY > 0 || sp.PaddingStart > 0
}

// paintBackgrounds fills behind the runs that have a background: their
// lines, or, padded or rounded, a box around their glyphs, on each line
// they take.
func (tn *textNode) paintBackgrounds(p *Painter, l *text.Layout, x, y float32) {
	start := 0
	hugging := false
	for k := range tn.spans {
		st := tn.spanStyle(k)
		if st.Background.IsSet() {
			if tn.hugs(k, &st) {
				hugging = true
			} else {
				for _, r := range l.Selection(start, tn.ends[k]) {
					p.Fill(Rect{x + r.X, y + r.Y, r.W, r.H}, st.Background, 0)
				}
			}
		}
		start = tn.ends[k]
	}
	if !hugging {
		return
	}
	for li := range l.Lines {
		line := &l.Lines[li]
		tn.glyphRuns(line, func(k, i, j int, x0, x1 float32) {
			if k < 0 {
				return
			}
			st := tn.spanStyle(k)
			if !st.Background.IsSet() || !tn.hugs(k, &st) {
				return
			}
			sp := &tn.spans[k]
			size := line.Glyphs[i].Size
			// Without padding, a little wider than the glyphs.
			px := min(size*0.22, st.Radius)
			if sp.PaddingX > 0 || sp.PaddingY > 0 || sp.PaddingStart > 0 {
				px = max(sp.PaddingX, 0) // the room the layout left
			}
			pl, pr := px, px
			if line.Glyphs[i].RTL {
				pr += max(sp.PaddingStart, 0)
			} else {
				pl += max(sp.PaddingStart, 0)
			}
			py := max(sp.PaddingY, 0)
			base := line.Baseline - sp.BaselineShift
			p.Fill(Rect{x + x0 - pl, y + base - size*0.98 - py, x1 - x0 + pl + pr, size*1.32 + 2*py}, st.Background, st.Radius)
		})
	}
}

// lines returns how run k draws its lines in a text drawing them so.
func (sp *Span) lines(d lineDeco) lineDeco {
	if sp.WavyUnderline || sp.DottedUnderline {
		d.wavy, d.dotted = sp.WavyUnderline, sp.DottedUnderline
	}
	if sp.DecorationColor.IsSet() {
		d.color = sp.DecorationColor
	}
	if sp.DecorationThickness > 0 {
		d.thick = sp.DecorationThickness
	}
	if sp.UnderlineOffset != 0 {
		d.offset = sp.UnderlineOffset
	}
	d.shift = sp.BaselineShift
	return d
}

// decoLines draws the underline and strikethrough of a text, or of run k
// of tn, as d says, in c unless d has a color, where the system's text
// stack places them.
func (p *Painter) decoLines(l *text.Layout, x, y float32, tn *textNode, k int, d lineDeco, c style.Color, under, strike bool) {
	under = under || d.wavy || d.dotted
	if !under && !strike {
		return
	}
	if d.color.IsSet() {
		c = d.color
	}
	c = p.e.theme.Resolve(c)
	if c.A == 0 {
		return
	}
	ls := text.LineStyle{Thick: d.thick, Offset: d.offset, HasOffset: d.offset != 0}
	draw := func(li, i, j int) {
		for _, dc := range [2]text.Decoration{text.Underline, text.Strikethrough} {
			if dc == text.Underline && !under || dc == text.Strikethrough && !strike {
				continue
			}
			for _, st := range p.e.text.Decorate(l, li, i, j, x, y, p.scale, dc, ls) {
				if st.X1 <= st.X0 || st.Bottom <= st.Top {
					continue
				}
				switch {
				case dc == text.Underline && d.wavy:
					p.wave(st.X0, st.X1, (st.Top+st.Bottom)/2, max(st.Bottom-st.Top, 1), c)
				case dc == text.Underline && d.dotted:
					p.dots(st.X0, st.X1, st.Bottom, st.Bottom-st.Top, c)
				default:
					p.add(scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: st.X0, Y: st.Top, W: st.X1 - st.X0, H: st.Bottom - st.Top}, Color: sceneColor(c)})
				}
			}
		}
	}
	for li := range l.Lines {
		line := &l.Lines[li]
		if y+line.Y > p.clip.Y+p.clip.H || y+line.Y+line.Height < p.clip.Y || len(line.Glyphs) == 0 {
			continue
		}
		if tn == nil {
			draw(li, 0, len(line.Glyphs))
			continue
		}
		tn.glyphRuns(line, func(r, i, j int, _, _ float32) {
			if r == k {
				draw(li, i, j)
			}
		})
	}
}

// wave strokes a wave from x0 to x1 around y, in device pixels, thick
// pixels wide and one and a half times as high, as spell checkers
// underline words: a column of the stroke for each device pixel, its ends
// antialiased, so that it strokes no path.
func (p *Painter) wave(x0, x1, y, thick float32, c style.Color) {
	amp := thick * 1.5 / 2
	length := thick * 6
	y += amp
	k := 2 * math.Pi / float64(length)
	sc := sceneColor(c)
	for cx := float32(math.Floor(float64(x0))); cx < x1; cx++ {
		a, b := max(cx, x0), min(cx+1, x1)
		if b <= a {
			continue
		}
		m := float64((a+b)/2 - x0)
		mid := y - amp*float32(math.Sin(m*k))
		slope := float64(amp) * k * math.Cos(m*k)
		half := thick / 2 * float32(math.Sqrt(1+slope*slope))
		p.add(scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: a, Y: mid - half, W: b - a, H: 2 * half}, Color: sc})
	}
}

// dots fills square dots as thick as the underline, which ends at bottom,
// in device pixels, every three DIPs or two dots' widths apart when they
// are thicker.
func (p *Painter) dots(x0, x1, bottom, thick float32, c style.Color) {
	size := max(float32(math.Round(float64(thick))), 1)
	for x := x0; x < x1; x += max(3*p.scale, 2*size) {
		p.add(scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: x, Y: bottom - size, W: size, H: size}, Color: sceneColor(c)})
	}
}

// objects returns the inline objects of l, laid out from (x, y).
func (tn *textNode) objects(l *text.Layout, x, y float32) []TextObject {
	var out []TextObject
	for li := range l.Lines {
		line := &l.Lines[li]
		for _, g := range line.Glyphs {
			if !g.Object {
				continue
			}
			// The objects of its spans; those of the elements inside it
			// are theirs (inline.go).
			k := tn.spanAt(g.Cluster)
			if k < 0 || tn.spans[k].ObjectWidth <= 0 {
				continue
			}
			h, d := tn.spans[k].ObjectHeight, tn.spans[k].ObjectDescent
			out = append(out, TextObject{Index: g.Cluster, Rect: Rect{x + g.X, y + g.Y - h, g.Advance, h + d}})
		}
	}
	return out
}

// DrawObjects paints the inline objects of a RichText (Span.ObjectWidth)
// with fn, after its glyphs: fn gets each object's rune in the text and
// its box, in the window, as a formula draws itself in a sentence:
//
//	ui.RichText(ui.Spans{
//		{Text: "The area is "},
//		{Text: "￼", ObjectWidth: w, ObjectHeight: h, ObjectDescent: d},
//		{Text: "."},
//	}).DrawObjects(func(p *ui.Painter, at int, r ui.Rect) { formula.Draw(p, r) })
func (el Element) DrawObjects(fn func(p *Painter, at int, r Rect)) Element {
	if id := el.node(); id != 0 && el.c.e.n(id).kind == kindText {
		tn := el.c.e.textNode(id)
		tn.drawObjects = fn
		el.c.e.mark(id, dirtyPaint)
	}
	return el
}

// TextObjects returns the inline objects of a RichText (Span.ObjectWidth)
// as it last laid out: each one's rune in the text and its box in the
// element, as an app places what shows there or finds what was pressed.
func (el Element) TextObjects() []TextObject {
	id := el.node()
	if id == 0 || el.c.e.n(id).kind != kindText {
		return nil
	}
	tn := el.c.e.textNode(id)
	lay, l, t := tn.layout()
	return tn.objects(lay, l, t)
}
