package ui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
)

// TestLinkMenu: a link of a RichText opens the menu LinkMenu builds for
// it; the text beside it, and a link whose menu is empty, open the menu
// around the text.
func TestLinkMenu(t *testing.T) {
	var asked []int
	spans := Spans{{Text: "see "}, {Text: "here", Link: "https://a.example"}, {Text: " and "}, {Text: "there", Link: "https://b.example"}}
	var text Element
	tt := NewTester(func() {
		Column().Style(Style{Padding: style.Pad(10)}).ContextMenu(func(m *Menu) {
			m.Item("Around")
		}).Children(func() {
			text = RichText(spans).LinkMenu(func(m *Menu, k int) {
				asked = append(asked, k)
				if spans[k].Link == "https://a.example" {
					m.Item("Copy Link")
				}
			})
		})
	}, 400, 100)
	runAt := func(s string) Point {
		// The middle of the run s, from the layout of the text.
		e := tt.e
		tn := e.textNode(text.node())
		lay, l, top := tn.layout()
		start := 0
		for k, sp := range tn.spans {
			if sp.Text == s {
				r := lay.Selection(start, tn.ends[k])[0]
				box := e.absRect(text.node())
				return Point{box.X + l + r.X + r.W/2, box.Y + top + r.Y + r.H/2}
			}
			start = tn.ends[k]
		}
		t.Fatalf("no run %q", s)
		return Point{}
	}
	tt.RightClickAt(runAt("here"))
	if got := tt.Menu(); !slices.Equal(got, []string{"Copy Link"}) {
		t.Errorf("the first link's menu is %q", got)
	}
	tt.CloseMenu()
	tt.RightClickAt(runAt("there"))
	if got := tt.Menu(); !slices.Equal(got, []string{"Around"}) {
		t.Errorf("a link with an empty menu opens %q, want the menu around it", got)
	}
	tt.CloseMenu()
	tt.RightClickAt(runAt(" and "))
	if got := tt.Menu(); !slices.Equal(got, []string{"Around"}) {
		t.Errorf("the text beside the links opens %q", got)
	}
	if !slices.Equal(asked, []int{1, 1, 3}) { // built again as it shows, when it has items
		t.Errorf("LinkMenu asked for %v", asked)
	}
}

// TestScrollIntoViewWaitsForLayout: an element made and scrolled into
// view before a frame laid it out scrolls once it is.
func TestScrollIntoViewWaitsForLayout(t *testing.T) {
	scroll := NewScrollState()
	more := NewSignal(false)
	var far Element
	tt := NewTester(func() {
		ScrollView().TrackScroll(scroll).Style(Style{Width: style.Fill, Height: style.Fill}).Children(func() {
			for range 20 {
				Box().Style(Style{Height: 40})
			}
			Show(more, func() {
				far = Text("far")
				far.ScrollIntoView(ScrollIntoViewOptions{})
			})
		})
	}, 200, 100)
	more.Set(true)
	tt.Frame()
	if r, ok := tt.Find("far"); !ok || r.Y < 0 || r.Y+r.H > 100 {
		t.Errorf("far at %v (%v), scrolled to %v: not shown", r, ok, scroll.Y())
	}
}
