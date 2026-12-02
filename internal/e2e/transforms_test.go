//go:build !js

package e2e

import (
	"bytes"
	"image/png"
	"math"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/wait"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestContentWindowTransforms exercises the real surface, capture and
// pointer delivery through nested poses: a box scaled from its top-left
// corner, and in it a box turned around its center.
func TestContentWindowTransforms(t *testing.T) {
	var local atomic.Pointer[[2]float32]
	var clicks atomic.Int32
	const zoom, turn = 1.2, 30.0
	view := func(c *ui.Context) {
		ui.Box(c).Style(ui.Style{Width: style.Fill, Height: style.Fill, Background: style.RGB(250, 250, 250)}).Children(func() {
			ui.Box(c).Style(ui.Style{Position: style.Absolute, Left: 60, Top: 50, Width: 150, Height: 100,
				Pose: style.Pose{Scale: zoom, OriginX: style.Frac(0), OriginY: style.Frac(0)}}).Children(func() {
				ui.Box(c).Style(ui.Style{Position: style.Absolute, Left: 15, Top: 20, Width: 80, Height: 40,
					Pose: style.Pose{Rotate: turn}, Background: style.RGB(220, 30, 40)}).
					OnClick(func() { clicks.Add(1) }).
					OnPointer(func(ev ui.PointerEvent) {
						if ev.Kind == ui.PointerPress {
							local.Store(&[2]float32{ev.X, ev.Y})
						}
					})
			})
		})
	}
	// toWindow places a point of the turned box in the window: turned
	// around its center (55, 40 in the scaled box), then scaled from the
	// scaled box's corner, at (60, 50).
	toWindow := func(x, y float64) (float64, float64) {
		sin, cos := math.Sincos(turn * math.Pi / 180)
		dx, dy := x-40, y-20
		rx, ry := 55+dx*cos-dy*sin, 40+dx*sin+dy*cos
		return 60 + rx*zoom, 50 + ry*zoom
	}
	w := newWindow(t, mygo.WindowOptions{Title: "Transforms", Width: 340, Height: 240, Content: ui.View(view)})
	px, py := toWindow(20, 15)
	p := [2]float32{float32(px), float32(py)}
	// The corner of the box bounding the turned one, which it does not
	// cover.
	minX, minY := math.Inf(1), math.Inf(1)
	for _, corner := range [][2]float64{{0, 0}, {80, 0}, {0, 40}, {80, 40}} {
		x, y := toWindow(corner[0], corner[1])
		minX, minY = math.Min(minX, x), math.Min(minY, y)
	}
	r := ui.Rect{X: float32(minX), Y: float32(minY)}
	eventually(t, "the window on screen", w.IsVisible)
	if !click(w, float64(p[0]), float64(p[1])) {
		t.Skip("surface click automation unavailable")
	}
	eventually(t, "transformed click", func() bool { return clicks.Load() == 1 })
	if got := local.Load(); got == nil || math.Abs(float64(got[0]-20)) > 1 || math.Abs(float64(got[1]-15)) > 1 {
		t.Fatalf("local pointer coordinates: %v", got)
	}
	click(w, float64(r.X+1), float64(r.Y+1))
	mygo.RunOnMain(func() {})
	if clicks.Load() != 1 {
		t.Fatal("bounding-box corner outside rotated element took a click")
	}
	scale := deviceScale(w)
	deadline := time.Now().Add(wait.Guard)
	for {
		data, ok := surfaceOnScreen(w)
		if !ok {
			t.Skip("surface capture unavailable")
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		red, green, _, _ := img.At(int(float64(p[0])*scale), int(float64(p[1])*scale)).RGBA()
		if red>>8 > 180 && green>>8 < 70 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("transformed interior was not presented: red=%d green=%d", red>>8, green>>8)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// TestContentWindowPerspective exercises a real surface, its capture and
// pointer delivery through a 3D turn seen in perspective.
func TestContentWindowPerspective(t *testing.T) {
	t.Skip("1.0: needs 3D turns of elements (RotateY, Perspective, BackfaceHidden)")
}

// TestContentWindowTransitionBlur presents an element entering through a
// blur (Motion.Blur), placed by a fraction of its own size
// (TranslatePercent), on the real surface: drawn by the GPU where the
// window has one.
func TestContentWindowTransitionBlur(t *testing.T) {
	t.Skip("1.0: needs Blur in an Enter style")
}

// TestContentWindowGroupOpacity presents two boxes overlapping in a column
// at half opacity on the real surface, drawn by the GPU where the window
// has one: they fade as one group, as CSS's opacity, the same where they
// overlap as where they do not.
func TestContentWindowGroupOpacity(t *testing.T) {
	red := style.RGB(255, 0, 0)
	view := func(c *ui.Context) {
		ui.Box(c).Style(ui.Style{Width: style.Fill, Height: style.Fill, Background: style.RGB(255, 255, 255)}).Children(func() {
			ui.Box(c).Style(ui.Style{Position: style.Absolute, Left: 40, Top: 40, Width: 120, Height: 80, Opacity: style.Frac(0.5)}).Children(func() {
				ui.Box(c).Style(ui.Style{Position: style.Absolute, Left: style.Px(0), Top: style.Px(0), Width: 80, Height: 80, Background: red})
				ui.Box(c).Style(ui.Style{Position: style.Absolute, Left: 40, Top: style.Px(0), Width: 80, Height: 80, Background: red})
			})
		})
	}
	w := newWindow(t, mygo.WindowOptions{Title: "Group opacity", Width: 340, Height: 240, Content: ui.View(view)})
	scale := deviceScale(w)
	deadline := time.Now().Add(wait.Guard)
	for {
		data, ok := surfaceOnScreen(w)
		if !ok {
			t.Skip("surface capture unavailable")
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		at := func(x, y float64) (uint32, uint32) {
			r, g, _, _ := img.At(int(x*scale), int(y*scale)).RGBA()
			return r >> 8, g >> 8
		}
		// Where they overlap, at 100, and where one is alone, at 60.
		r, g := at(100, 80)
		or, og := at(60, 80)
		near := func(a, b uint32) bool { return a+6 >= b && b+6 >= a }
		if r > 240 && near(g, 127) && or > 240 && near(og, 127) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the group was not presented at its opacity: overlapping %d %d, alone %d %d", r, g, or, og)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
