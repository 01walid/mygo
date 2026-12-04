package ui

import (
	"image"
	"testing"

	"github.com/egoist/mygo/style"
)

// runBoxes returns the boxes of the words of run k of the RichText
// labeled para, in the window.
func runBoxes(t *testing.T, tt *Tester, para string, k int) []Rect {
	t.Helper()
	tn := tt.e.ext[tt.find(para)].widget.(*textNode)
	lay, l, top := tn.layout()
	r := box(t, tt, para)
	start := 0
	if k > 0 {
		start = tn.ends[k-1]
	}
	var out []Rect
	for _, b := range lay.Selection(start, tn.ends[k]) {
		out = append(out, Rect{r.X + l + b.X, r.Y + top + b.Y, b.W, b.H})
	}
	return out
}

// A run's Opacity, a transparent TextColor and Invisible fade or hide its
// words in the paragraph, as CSS's opacity, color: transparent and
// visibility: hidden do, and leave the line's layout as it is.
func TestInlineFade(t *testing.T) {
	black := style.RGB(0, 0, 0)
	look := NewSignal(Style{})
	tt := NewTester(func() {
		Column().Style(Style{Background: style.RGB(255, 255, 255), Padding: style.Pad(10), Align: style.Start}).Children(func() {
			RichText(func() {
				Text("█████").Style(look.Get)
				Text(" █")
			}).Label("para").Style(Style{FontSize: 40, TextColor: black})
		})
	}, 400, 100)
	darkest := func(img *image.RGBA, boxes []Rect) uint8 {
		low := uint8(255)
		for _, r := range boxes {
			for y := int(r.Y) + 1; y < int(r.Y+r.H)-1; y++ {
				for x := int(r.X) + 1; x < int(r.X+r.W)-1; x++ {
					low = min(low, img.RGBAAt(x, y).R)
				}
			}
		}
		return low
	}
	boxes := runBoxes(t, tt, "para", 0)
	if got := darkest(tt.Image(), boxes); got != 0 {
		t.Fatalf("the opaque word's darkest red is %d", got)
	}
	width := box(t, tt, "para").W
	for _, tc := range []struct {
		name     string
		look     Style
		min, max uint8
	}{
		{"Opacity 0", Style{Opacity: style.Frac(0)}, 255, 255},
		{"Opacity 0.01", Style{Opacity: style.Frac(0.01)}, 245, 254},
		{"Opacity 0.5", Style{Opacity: style.Frac(0.5)}, 100, 140},
		{"TextColor transparent", Style{TextColor: style.Transparent}, 255, 255},
		{"TextColor half", Style{TextColor: style.RGBA(0, 0, 0, 0.5)}, 100, 140},
		{"Invisible", Style{Invisible: true}, 255, 255},
		{"Invisible with a background", Style{Background: style.RGB(0, 0, 255), Invisible: true}, 255, 255},
		{"Opacity 0 over a color", Style{TextColor: black, Opacity: style.Frac(0)}, 255, 255},
	} {
		look.Set(tc.look)
		tt.Frame()
		if got := darkest(tt.Image(), boxes); got < tc.min || got > tc.max {
			t.Errorf("%s: the word's darkest red is %d, want %d to %d", tc.name, got, tc.min, tc.max)
		}
		if now := runBoxes(t, tt, "para", 0); now[0] != boxes[0] || box(t, tt, "para").W != width {
			t.Errorf("%s: the word moved to %v from %v", tc.name, now, boxes)
		}
	}
}
// A run that runs a function on a click, in a paragraph that can be
// selected, is clicked by its words, and not while disabled; the
// paragraph selects all of its text.
func TestInlineInteraction(t *testing.T) {
	clicks := 0
	disabled := NewSignal(false)
	tt := NewTester(func() {
		RichText(func() {
			Text("Twelve files changed. ")
			Text("Show all").OnClick(func() { clicks++ }).Disabled(disabled)
		}).Label("para").Selectable()
	}, 400, 100)
	more := runBoxes(t, tt, "para", 1)[0]
	at := Point{more.X + more.W/2, more.Y + more.H/2}
	tt.ClickAt(at)
	if clicks != 1 {
		t.Fatalf("%d clicks on a run", clicks)
	}
	tt.Command("selectAll")
	tt.Command("copy")
	if got := tt.Clipboard(); got != "Twelve files changed. Show all" {
		t.Errorf("the paragraph selects %q", got)
	}
	disabled.Set(true)
	tt.Frame()
	tt.ClickAt(at)
	if clicks != 1 {
		t.Error("a disabled run was clicked")
	}
}
