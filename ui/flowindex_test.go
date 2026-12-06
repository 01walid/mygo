package ui

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
)

// TestFlowIndexMatchesLinear verifies that a large monotonic container
// (and a keyed For group) with a flowIndex hits and paints the exact same
// elements as scrolling, hovering, and restyling move across it.
func TestFlowIndexMatchesLinear(t *testing.T) {
	items := ints(200)
	clicked := -1
	view := func() {
		ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			For(items, self, func(i int) {
				Row().Style(
					style.Height(30), style.Padding(0, 8),
					style.Background(style.RGB(255, 255, 255)),
					style.Hover(style.Background(style.RGB(230, 240, 255))),
				).OnClick(func() { clicked = i }).Children(func() {
					Textf("Item %d", i)
				})
			})
		})
	}
	tt := NewTester(view, 400, 300)
	// Row 3 is at y = 90..120.
	tt.ClickAt(Point{50, 105})
	if clicked != 3 {
		t.Fatalf("clicked row %d, want 3", clicked)
	}
	// Scroll down by 3000 DIPs (row 100 at top).
	tt.Scroll(Point{50, 150}, 0, 3000)
	tt.ClickAt(Point{50, 105})
	if clicked != 103 {
		t.Fatalf("after scroll, clicked row %d, want 103", clicked)
	}
	// Hover row 102 and verify hover highlight paints.
	tt.MoveTo(Point{50, 75})
	c := tt.Image().RGBAAt(200, 75)
	if c.R != 230 || c.G != 240 || c.B != 255 {
		t.Errorf("hovered row 102 color = (%d,%d,%d), want (230,240,255)", c.R, c.G, c.B)
	}
}

// TestDeferredOffscreenLayout verifies that off-screen fixed-height rows
// inside a ScrollView defer arranging and shaping their children until they
// scroll into view or have their bounds queried.
func TestDeferredOffscreenLayout(t *testing.T) {
	var farRow Element
	var farText Element
	view := func() {
		ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			for i := range 200 {
				r := Row().Style(style.Height(40), style.Padding(0, 8)).Children(func() {
					tx := Textf("Deferred Row %d", i)
					if i == 150 {
						farText = tx
					}
				})
				if i == 150 {
					farRow = r
				}
			}
		})
	}
	tt := NewTester(view, 400, 300)
	if shaped := tt.Stats().Shaped; shaped >= 50 {
		t.Fatalf("mount shaped %d texts for 200 off-screen rows, want < 50", shaped)
	}
	if !tt.e.n(farRow.node()).deferred {
		t.Fatal("row 150 at y=6000 was not deferred")
	}
	// Querying Bounds realizes the deferred ancestor on demand.
	b := farText.Bounds()
	if b.W <= 0 || b.H <= 0 || b.Y < 6000 {
		t.Fatalf("queried farText bounds = %+v, want realized box at y >= 6000", b)
	}
	if tt.e.n(farRow.node()).deferred {
		t.Fatal("row 150 still deferred after querying child bounds")
	}
}

// TestFastArrangeSingleDirty verifies that updating one row's text in a
// large ScrollView skips re-laying out all siblings when its height stays
// the same, and falls back to full layout when its height changes.
func TestFastArrangeSingleDirty(t *testing.T) {
	labels := make([]*Signal[string], 200)
	for i := range labels {
		labels[i] = NewSignal(fmt.Sprintf("Row %d", i))
	}
	var row50, row51 Element
	view := func() {
		Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ScrollView().Children(func() {
				for i, l := range labels {
					r := Row().Style(style.Padding(4, 8)).Children(func() {
						Text(l).Style(style.Grow(1))
					})
					if i == 50 {
						row50 = r
					} else if i == 51 {
						row51 = r
					}
				}
			})
		})
	}
	tt := NewTester(view, 300, 200)
	y51Before := row51.Bounds().Y
	h50Before := row50.Bounds().H

	// Same-height text update: row 51 stays put, minimal layout work.
	before := tt.Stats()
	labels[50].Set("Updated 50")
	tt.Frame()
	if d := diff(tt.Stats(), before); d.Measured > 5 || d.Arranged > 3 {
		t.Errorf("same-height update measured %d, arranged %d", d.Measured, d.Arranged)
	}
	if got := row51.Bounds().Y; got != y51Before {
		t.Errorf("row 51 moved from %v to %v on same-height update", y51Before, got)
	}

	// Height-changing multi-line update: row 50 grows and row 51 shifts down.
	labels[50].Set("Line 1\nLine 2\nLine 3")
	tt.Frame()
	h50After := row50.Bounds().H
	if h50After <= h50Before {
		t.Fatalf("row 50 height did not grow: before %v, after %v", h50Before, h50After)
	}
	if got := row51.Bounds().Y; got != y51Before+(h50After-h50Before) {
		t.Errorf("row 51 at y %v, want %v after row 50 grew", got, y51Before+(h50After-h50Before))
	}
}
