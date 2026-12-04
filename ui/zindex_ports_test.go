package ui

import (
	"testing"

	sty "github.com/egoist/mygo/style"
)

// What is raised over a web view takes the pointer from it there, and a
// web view raised over its siblings takes it everywhere it shows.
func TestZIndexWebView(t *testing.T) {
	page := newTestWebView()
	raiseView := NewSignal(false)
	tt := NewTester(func() {
		Column().Style(Style{Width: sty.Fill, Height: sty.Fill, Align: sty.Start}).Children(func() {
			Box().Style(Style{Width: 100, Height: 100}).Children(func() {
				ButtonBase().Label("badge").Style(func() Style {
					s := Style{Width: 40, Height: 40, Margin: sty.Pad(0, 0, -40, 0)}
					if !raiseView.Get() {
						s.ZIndex = 1
					}
					return s
				})
				WebView(page).Style(func() Style {
					s := Style{Width: 100, Height: 100}
					if raiseView.Get() {
						s.ZIndex = 1
					}
					return s
				})
				ButtonBase().Label("corner").Style(Style{Width: 30, Height: 30, Position: sty.Absolute, Top: sty.Px(60), Left: sty.Px(60)})
			})
		})
	}, 100, 100)
	for _, c := range []struct {
		at   Point
		page bool
	}{{Point{20, 20}, false}, {Point{70, 70}, false}, {Point{50, 50}, true}} {
		if got := webViewAt(tt, c.at) != nil; got != c.page {
			t.Errorf("at %v the pointer goes to the web view: %v, want %v", c.at, got, c.page)
		}
	}
	raiseView.Set(true)
	tt.Frame()
	if webViewAt(tt, Point{20, 20}) != page.n || webViewAt(tt, Point{70, 70}) != page.n {
		t.Error("the pointer misses the web view raised over the badge and the corner")
	}
}
