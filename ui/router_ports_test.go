package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// In a router inside another's page, the keys go back in the router the
// focus is in; away from the outer page and back, the inner one is as it
// was, the focus in it again.
func TestRouterNested(t *testing.T) {
	outer, inner := NewRouter("/settings"), NewRouter("/general")
	outer.Transition, inner.Transition = PageNone, PageNone
	tt := NewTester(func() {
		outer.View(func(r *Route) {
			switch {
			case r.Match("/settings"):
				Text("Settings")
				inner.View(func(r *Route) {
					Text("Section " + r.Path())
					Button("Inside " + r.Path())
				})
			default:
				Text("Elsewhere")
			}
		})
	}, 400, 300)
	inner.Push("/fonts")
	tt.Frame()
	tt.Click("Inside /fonts")
	tt.Key(backKey())
	if inner.Path() != "/general" || outer.Path() != "/settings" {
		t.Fatalf("back in the inner router: %q, %q", outer.Path(), inner.Path())
	}
	inner.Forward()
	tt.Frame()
	tt.Click("Inside /fonts")
	focused := tt.e.focused
	outer.Push("/away")
	tt.Frame()
	tt.Key(backKey())
	if !tt.HasText("Section /fonts") || tt.e.focused != focused {
		t.Fatalf("back in the outer router: %q, the focus on %d, not %d", tt.Texts(), tt.e.focused, focused)
	}
}

// Android's back comes as Escape, then the Back key, at once (the phones'
// host): where nothing takes the Escape and a Router takes the Back, the
// page it goes back to has neither, though it takes Escape itself, as a
// bar of tabs leaving its tab.
func TestRouterBackLeavesEscape(t *testing.T) {
	r := NewRouter("/")
	r.Transition = PageNone
	escapes := 0
	tt := NewTester(func() {
		r.View(func(rt *Route) {
			switch {
			case rt.Match("/"):
				Shortcut(0, KeyEscape, func() { escapes++ })
				Text("Home")
			default:
				Text("Detail")
			}
		})
	}, 400, 300)
	r.Push("/detail")
	tt.Frame()
	if !tt.HasText("Detail") {
		t.Fatalf("shows %q", tt.Texts())
	}
	for _, k := range []platform.Key{platform.KeyEscape, platform.KeyBack} {
		tt.send(platform.SurfaceEvent{Kind: platform.KeyPressed, Key: k})
		tt.send(platform.SurfaceEvent{Kind: platform.KeyReleased, Key: k})
	}
	tt.Frame()
	if !tt.HasText("Home") || escapes != 0 {
		t.Fatalf("shows %q, after %d escapes", tt.Texts(), escapes)
	}
	// Escape alone still reaches it.
	tt.Key(0, KeyEscape)
	if escapes != 1 {
		t.Fatalf("Escape: %d escapes", escapes)
	}
}
