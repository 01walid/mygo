//go:build !mygo_noinspector

package ui

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// devTester is a Tester whose window keeps what it shows across
// restarts, taking back data, what the last run wrote.
func devTester(view func(c *Context), data []byte) *Tester {
	h := &testHost{native: true}
	e := newEngine(h)
	e.width, e.height = 300, 200
	t := &Tester{e: e, h: h, now: time.Unix(1_000_000, 0), from: len(untrackedReads)}
	h.clock = t.now
	e.startDevState(data)
	e.mount(view)
	t.Frame()
	return t
}

// devView is a router showing a page that scrolls.
func devView(r *Router) func(c *Context) {
	return func(c *Context) {
		r.View(c, func(rt *Route) {
			switch {
			case rt.Match("/"):
				Text(c, "Home")
			case rt.Match("/notes"):
				ScrollView(c).Style(Style{Height: style.Px(150)}).Label("Notes").Children(func() {
					for i := range 50 {
						Text(c, fmt.Sprintf("Note %d", i))
					}
				})
			}
		})
	}
}

// TestDevStateRoundTrip brings back what a router showed and how far a
// scroll container was scrolled, as a restart under mygo dev does.
func TestDevStateRoundTrip(t *testing.T) {
	r := NewRouter("/")
	tt := devTester(devView(r), nil)
	r.Push("/notes")
	tt.Frame()
	notes, ok := tt.Find("Notes")
	if !ok {
		t.Fatalf("no notes: %v", tt.Texts())
	}
	tt.Scroll(notes.Center(), 0, 5)
	tt.Frame()
	data := tt.e.keptNow()
	scrolled := tt.e.x(tt.find("Notes")).scrollY
	tt.e.close()

	// The next run: the router starts at /, and comes back to /notes,
	// scrolled as it was.
	r2 := NewRouter("/")
	tt2 := devTester(devView(r2), data)
	tt2.Frame()
	if r2.Location() != "/notes" {
		t.Fatalf("the router came back to %q", r2.Location())
	}
	if !tt2.HasText("Note 0") {
		t.Fatalf("the notes are not shown: %v", tt2.Texts())
	}
	if a, b := scrolled, tt2.e.x(tt2.find("Notes")).scrollY; a == 0 || a != b {
		t.Errorf("scrolled to %v, then brought back to %v", a, b)
	}
	// Taken once: what the window writes now is what it shows.
	if got := tt2.e.keptNow(); string(got) != string(data) {
		t.Errorf("written again: %s, not %s", got, data)
	}
}

// TestDevStateRouteGone takes a router back to where it would have
// started when the page it comes back to shows nothing, as a route the
// change of the code removed.
func TestDevStateRouteGone(t *testing.T) {
	data := []byte(`{"routers":{"0":{"locs":["/","/gone"],"at":1}}}`)
	r := NewRouter("/")
	tt := devTester(devView(r), data)
	tt.Frame()
	if r.Location() != "/" || !tt.HasText("Home") {
		t.Errorf("came back to %q, showing %v", r.Location(), tt.Texts())
	}
}
