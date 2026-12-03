package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/style"
)

// glyphsIn returns the indexes of the glyphs of the last frame painted in
// c.
func glyphsIn(tt *Tester, c style.Color) []int {
	var out []int
	for i, g := range tt.scene().Glyphs {
		if g.Color == sceneColor(c) {
			out = append(out, i)
		}
	}
	return out
}

// TestSpanShadowAndStroke casts the shadows of a run's glyphs under their
// strokes, and strokes them under the glyphs, offset and blurred as asked;
// the run beside it has neither.
func TestSpanShadowAndStroke(t *testing.T) {
	black, red, white := style.RGB(0, 0, 0), style.RGB(255, 0, 0), style.RGB(255, 255, 254)
	tt := NewTester(func() {
		RichText(Spans{
			{Text: "HH", Shadow: NewTextShadow(5, 7, 4, red), Stroke: NewTextStroke(1, white)},
			{Text: "ii"},
		}).Style(Style{FontSize: 32, TextColor: black})
	}, 300, 100)
	shadows, strokes, fills := glyphsIn(tt, red), glyphsIn(tt, white), glyphsIn(tt, black)
	if len(shadows) != 2 || len(strokes) != 2 || len(fills) != 4 {
		t.Fatalf("%d shadows, %d strokes, %d fills; want 2, 2, 4", len(shadows), len(strokes), len(fills))
	}
	if shadows[1] > strokes[0] || strokes[1] > fills[0] {
		t.Errorf("painted in the order %v, %v, %v", shadows, strokes, fills)
	}
	gs := tt.scene().Glyphs
	for i, si := range shadows {
		s, f := gs[si], gs[fills[i]]
		dx, dy := s.X+s.W/2-(f.X+f.W/2), s.Y+s.H/2-(f.Y+f.H/2)
		// The blur widens it by three sigmas, of half the blur, each side.
		if dx < 4 || dx > 6 || dy < 6 || dy > 8 || s.W < f.W+10 || s.H < f.H+10 {
			t.Errorf("shadow %d at %v,%v %v×%v, its glyph at %v,%v %v×%v", i, s.X, s.Y, s.W, s.H, f.X, f.Y, f.W, f.H)
		}
		if st := gs[strokes[i]]; st.W <= f.W || st.H <= f.H {
			t.Errorf("stroke %d %v×%v, its glyph %v×%v", i, st.W, st.H, f.W, f.H)
		}
	}
}

// laidWidth returns how wide the text el laid out.
func laidWidth(tt *Tester, el Element) float32 {
	lay, _, _ := tt.e.textNode(el.id).layout()
	return lay.Width
}

// fillsIn returns the fills of the last frame painted in c.
func fillsIn(tt *Tester, c style.Color) []scene.Op {
	var out []scene.Op
	for _, op := range tt.scene().Ops {
		if op.Kind == scene.OpFill && op.Color == sceneColor(c) {
			out = append(out, op)
		}
	}
	return out
}

// TestSpanLines underlines runs in a wave, in dots, and in a color and
// thickness of their own.
func TestSpanLines(t *testing.T) {
	red := style.RGB(255, 0, 0)
	for _, c := range []struct {
		name  string
		span  Span
		fills func(n int) bool
	}{
		{"solid", Span{Text: "underlined", Style: Style{Underline: true}, DecorationColor: red, DecorationThickness: 3}, func(n int) bool { return n == 1 }},
		{"dotted", Span{Text: "underlined", DottedUnderline: true, DecorationColor: red}, func(n int) bool { return n > 5 }},
		{"wavy", Span{Text: "underlined", WavyUnderline: true, DecorationColor: red}, func(n int) bool { return n > 20 }},
	} {
		tt := NewTester(func() {
			Box().Style(Style{Background: style.RGB(255, 255, 255), Padding: style.Pad(10)}).Children(func() {
				RichText(Spans{{Text: "a "}, c.span}).Style(Style{FontSize: 20})
			})
		}, 200, 60)
		fills := fillsIn(tt, red)
		if !c.fills(len(fills)) {
			t.Errorf("%s: %d fills", c.name, len(fills))
		}
		if c.name == "solid" && len(fills) == 1 && fills[0].Rect.H < 3 {
			t.Errorf("solid: %v thick, want 3", fills[0].Rect.H)
		}
		// The line shows, under the run and not under "a ".
		img := tt.Image()
		rows := map[int]bool{}
		minX := 1000
		for y := range img.Bounds().Dy() {
			for x := range img.Bounds().Dx() {
				if p := img.RGBAAt(x, y); p.R > 200 && p.G < 120 && p.B < 120 {
					rows[y] = true
					minX = min(minX, x)
				}
			}
		}
		if len(rows) == 0 || minX < 20 {
			t.Errorf("%s: red on rows %v from x %d", c.name, rows, minX)
		}
		// A wave a pixel thick, as fonts' underlines are at this size on
		// Linux, rises and falls over two rows.
		if c.name == "wavy" && len(rows) < 2 {
			t.Errorf("wavy: red on %d rows, want a wave", len(rows))
		}
	}
}

// TestSpanPaddingAndRadius pads a run's background, which takes room in
// the line, and rounds it.
func TestSpanPaddingAndRadius(t *testing.T) {
	blue := style.RGB(0, 0, 255)
	width := func(sp Span) (float32, []scene.Op, *Tester) {
		var el Element
		tt := NewTester(func() {
			el = RichText(Spans{{Text: "Press "}, sp, {Text: " to save"}})
		}, 400, 80)
		return laidWidth(tt, el), fillsIn(tt, blue), tt
	}
	plain, _, _ := width(Span{Text: "⌘S", Style: Style{Background: blue}})
	padded, fills, _ := width(Span{Text: "⌘S", Style: Style{Background: blue, Radius: 4}, PaddingX: 6, PaddingY: 2})
	if padded < plain+11 || padded > plain+13 {
		t.Fatalf("padded %v wide, plain %v: want 12 more", padded, plain)
	}
	if len(fills) != 1 || fills[0].Radii[0] < 3.5 {
		t.Fatalf("background %+v", fills)
	}
	started, _, _ := width(Span{Text: "site", PaddingStart: 16})
	bare, _, _ := width(Span{Text: "site"})
	if started < bare+15 || started > bare+17 {
		t.Fatalf("PaddingStart: %v wide, %v without", started, bare)
	}
}

// TestSpanBaselineShift raises a superscript above its line's baseline,
// and the line makes room for it.
func TestSpanBaselineShift(t *testing.T) {
	var el Element
	tt := NewTester(func() {
		el = RichText(Spans{{Text: "x"}, {Text: "2", Style: Style{FontSize: 9}, BaselineShift: 6}})
	}, 200, 60)
	_ = tt
	tn := tt.e.ext[el.id].widget.(*textNode)
	lay, _, _ := tn.layout()
	gs := lay.Lines[0].Glyphs
	if len(gs) != 2 || gs[1].Y > gs[0].Y-5 {
		t.Fatalf("glyphs at %v and %v", gs[0].Y, gs[1].Y)
	}
	var flat Element
	NewTester(func() { flat = RichText(Spans{{Text: "x"}, {Text: "2", Style: Style{FontSize: 9}}}) }, 200, 60)
	if el.Bounds().H <= flat.Bounds().H {
		t.Errorf("shifted %v high, flat %v", el.Bounds().H, flat.Bounds().H)
	}
}

// TestTextObjects lays out an inline object between words: it takes its
// width in the line, stands its height on the baseline, lines break
// around it, and DrawObjects draws it.
func TestTextObjects(t *testing.T) {
	var drawn []TextObject
	var el, plain Element
	tt := NewTester(func() {
		Column().Children(func() {
			plain = RichText(Spans{{Text: "ab"}})
			el = RichText(Spans{{Text: "a"}, {Text: "￼", ObjectWidth: 40, ObjectHeight: 50, ObjectDescent: 4}, {Text: "b"}}).
				DrawObjects(func(p *Painter, at int, r Rect) {
					drawn = append(drawn, TextObject{at, r})
					p.Fill(r, style.RGB(0, 200, 0), 0)
				})
		})
	}, 300, 200)
	pw, w := laidWidth(tt, plain), laidWidth(tt, el)
	if w < pw+39 || w > pw+41 || el.Bounds().H < 54 {
		t.Errorf("%v×%v, want %v and the object's 40 wide, 54 high", w, el.Bounds().H, pw)
	}
	objects := el.TextObjects()
	if len(objects) != 1 || objects[0].Index != 1 {
		t.Fatalf("objects %+v", objects)
	}
	r := objects[0].Rect
	if r.W < 39 || r.W > 41 || r.H != 54 || r.X <= 0 || r.Y < 0 {
		t.Errorf("object box %+v", r)
	}
	b := el.Bounds()
	if len(drawn) != 1 || drawn[0].Index != 1 || drawn[0].Rect != (Rect{b.X + r.X, b.Y + r.Y, r.W, r.H}) {
		t.Errorf("drew %+v, box %+v in %+v", drawn, r, b)
	}
	// Narrow, the line breaks around it rather than overflowing.
	var narrow Element
	NewTester(func() {
		narrow = RichText(Spans{{Text: "words words "}, {Text: "￼", ObjectWidth: 60, ObjectHeight: 20}, {Text: " more"}}).
			Style(Style{Width: 90})
	}, 300, 200)
	if h := narrow.Bounds().H; h < 2*20 {
		t.Errorf("narrow height %v: no line broke at the object", h)
	}
	_ = tt
}

// TestSelectionShowsOverSpanBackground paints the selection over a run's
// background, under its glyphs.
func TestSelectionShowsOverSpanBackground(t *testing.T) {
	yellow := style.RGB(255, 230, 0)
	tt := NewTester(func() {
		RichText(Spans{{Text: "marked", Style: Style{Background: yellow}}}).Selectable().Label("text")
	}, 200, 60)
	tt.Click("text")
	tt.Key(Cmd, KeyA)
	bg, sel := -1, -1
	selection := sceneColor(tt.e.theme.Resolve(style.Palette.Selection))
	for i, op := range tt.scene().Ops {
		switch {
		case op.Kind == scene.OpFill && op.Color == sceneColor(yellow):
			bg = i
		case op.Kind == scene.OpFill && op.Color == selection:
			sel = i
		}
	}
	if bg < 0 || sel < bg {
		t.Fatalf("background at %d, selection at %d", bg, sel)
	}
}
