//go:build !mygo_noinspector

package ui

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// devTester is a Tester whose window keeps what it shows across
// restarts, taking back data, what the last run wrote.
func devTester(view func(), data []byte) *Tester {
	h := &testHost{native: true}
	e := newEngine(h)
	e.width, e.height = 300, 200
	t := &Tester{e: e, h: h, now: time.Unix(1_000_000, 0), from: len(untrackedReads), writesFrom: len(ownedWrites)}
	h.clock = t.now
	e.startDevState(data)
	e.mount(view)
	t.Frame()
	return t
}

// devView is a router showing a page that scrolls.
func devView(r *Router) func() {
	return func() {
		r.View(func(rt *Route) {
			switch {
			case rt.Match("/"):
				Text("Home")
			case rt.Match("/notes"):
				ScrollView().Style(Style{Height: style.Px(150)}).Label("Notes").Children(func() {
					for i := range 50 {
						Text(fmt.Sprintf("Note %d", i))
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
	tt.Advance(slideTime) // the page slides in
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

// settingsView is a router whose settings page is a layout: a list of
// sections that scrolls, around the section shown, which scrolls too.
func settingsView(r *Router) func() {
	return func() {
		r.View(func(rt *Route) {
			switch {
			case rt.Match("/"):
				Text("Home")
			case rt.Match("/settings/{section...}"):
				ScrollView().Style(Style{Height: style.Px(60)}).Label("Sections").Children(func() {
					for i := range 20 {
						Text(fmt.Sprintf("Section %d", i))
					}
				})
				rt.View(func(rt *Route) {
					switch {
					case rt.Match("/general"):
						Text("General page")
					case rt.Match("/fonts"):
						ScrollView().Style(Style{Height: style.Px(80)}).Label("Fonts").Children(func() {
							for i := range 50 {
								Text(fmt.Sprintf("Font %d", i))
							}
						})
					}
				})
			}
		})
	}
}

// TestDevStateNestedViews brings back the pages of a layout's Route.View,
// scrolled as they were, and the history's entries sharing the layout as
// they did: going back to another section keeps the layout, as it would
// have without the restart.
func TestDevStateNestedViews(t *testing.T) {
	r := NewRouter("/")
	tt := devTester(settingsView(r), nil)
	r.Push("/settings/general")
	tt.Advance(slideTime)
	r.Push("/settings/fonts")
	tt.Advance(slideTime)
	fonts, ok := tt.Find("Fonts")
	if !ok {
		t.Fatalf("no fonts: %v", tt.Texts())
	}
	tt.Scroll(fonts.Center(), 0, 5)
	sections, _ := tt.Find("Sections")
	tt.Scroll(sections.Center(), 0, 3)
	tt.Frame()
	data := tt.e.keptNow()
	fontsY, sectionsY := tt.e.x(tt.find("Fonts")).scrollY, tt.e.x(tt.find("Sections")).scrollY
	tt.e.close()

	r2 := NewRouter("/")
	tt2 := devTester(settingsView(r2), data)
	tt2.Frame()
	if r2.Location() != "/settings/fonts" || tt2.find("Fonts") == 0 {
		t.Fatalf("came back to %q, showing %v", r2.Location(), tt2.Texts())
	}
	if a, b := tt2.e.x(tt2.find("Fonts")).scrollY, tt2.e.x(tt2.find("Sections")).scrollY; fontsY == 0 || a != fontsY || b != sectionsY {
		t.Errorf("scrolled to %v and %v, brought back to %v and %v", fontsY, sectionsY, a, b)
	}
	layout := tt2.find("Sections")
	r2.Back()
	tt2.Advance(slideTime)
	if !tt2.HasText("General page") || tt2.find("Sections") != layout || tt2.e.x(layout).scrollY != sectionsY {
		t.Errorf("going back made the layout again, or lost its scroll: %v", tt2.Texts())
	}
}

// devCounter is a view of the app's: two signals of its own, and one in a
// row it shows.
func devCounter(count **Signal[int], names **Signal[[]string], note **Signal[string]) func() {
	return func() {
		*count = NewSignal(0)
		*names = NewSignalFunc[[]string](nil, nil)
		Column().Children(func() {
			*note = NewSignal("")
			Text(func() string { return fmt.Sprint((*count).Get()) })
		})
	}
}

// TestDevStateSignals brings back the values of the signals the views
// made, as the change of the code restarts the app, and leaves those
// whose type changed as they were made.
func TestDevStateSignals(t *testing.T) {
	defer func(a struct{ framework, examples string }) { devApp = a }(devApp)
	devApp.framework = "framework/" // the tests' functions are the app's
	var count *Signal[int]
	var names *Signal[[]string]
	var note *Signal[string]
	tt := devTester(devCounter(&count, &names, &note), nil)
	count.Set(7)
	names.Set([]string{"a", "b"})
	note.Set("hi")
	tt.Frame()
	data := tt.e.keptNow()
	tt.e.close()

	tt2 := devTester(devCounter(&count, &names, &note), data)
	if count.Peek() != 7 || !slices.Equal(names.Peek(), []string{"a", "b"}) || note.Peek() != "hi" || !tt2.HasText("7") {
		t.Errorf("came back as %v, %v, %q, showing %v", count.Peek(), names.Peek(), note.Peek(), tt2.Texts())
	}
	tt2.e.close()

	// The code changed the count into a text: it starts as made.
	var text *Signal[string]
	tt3 := devTester(func() {
		text = NewSignal("zero")
		NewSignalFunc[[]string](nil, nil)
	}, data)
	if text.Peek() != "zero" {
		t.Errorf("a signal whose type changed came back as %q", text.Peek())
	}
	tt3.e.close()
}

// TestDevStateLater brings back the signals and the scroll of a branch
// the next run opens only after its first frame, as main's elements took
// their state back as they came.
func TestDevStateLater(t *testing.T) {
	defer func(a struct{ framework, examples string }) { devApp = a }(devApp)
	devApp.framework = "framework/" // the tests' functions are the app's
	var count *Signal[int]
	view := func(open *Signal[bool]) func() {
		return func() {
			Show(open.Get, func() {
				count = NewSignal(0)
				ScrollView().Style(Style{Height: style.Px(150)}).Label("Notes").Children(func() {
					for i := range 50 {
						Text(fmt.Sprintf("Note %d", i))
					}
				})
			})
		}
	}
	open := NewSignal(true)
	tt := devTester(view(open), nil)
	count.Set(7)
	notes, _ := tt.Find("Notes")
	tt.Scroll(notes.Center(), 0, 120)
	tt.Frame()
	scrolled := tt.e.x(tt.find("Notes")).scrollY
	data := tt.e.keptNow()
	tt.e.close()

	open2 := NewSignal(false)
	tt2 := devTester(view(open2), data)
	tt2.Frame()
	open2.Set(true)
	tt2.Frame()
	tt2.Frame()
	if count.Peek() != 7 {
		t.Errorf("a signal of a branch opened later came back as %d", count.Peek())
	}
	if got := tt2.e.x(tt2.find("Notes")).scrollY; scrolled == 0 || got != scrolled {
		t.Errorf("scrolled to %v, then brought back to %v", scrolled, got)
	}
	if tt2.e.dev.kept != nil {
		t.Error("what was taken back is still kept")
	}
	tt2.e.close()
}

// devMade makes a signal, for views making several in one element.
func devMade(v int) *Signal[int] { return NewSignal(v) }

// TestDevStateSignalsGoneInAnyOrder writes down every signal the views
// made, though the rows making them moved up as one before them went:
// none takes the place of another.
func TestDevStateSignalsGoneInAnyOrder(t *testing.T) {
	defer func(a struct{ framework, examples string }) { devApp = a }(devApp)
	devApp.framework = "framework/" // the tests' functions are the app's
	items := NewSignalFunc([]int{1, 2}, nil)
	made := map[int]*Signal[int]{}
	tt := devTester(func() {
		For(items.Get, func(i int) int { return i }, func(i int) { made[i] = devMade(0) })
	}, nil)
	// Each row moves up as the one before it goes, keeping where it was
	// made: the second place makes three in turn.
	for _, now := range [][]int{{2}, {2, 3}, {3}, {3, 4}} {
		items.Set(now)
		tt.Frame()
	}
	made[3].Set(5)
	made[4].Set(9)
	var k keptWindow
	if err := json.Unmarshal(tt.e.keptNow(), &k); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, v := range k.Signals {
		got = append(got, string(v))
	}
	slices.Sort(got)
	if !slices.Equal(got, []string{"5", "9"}) {
		t.Errorf("wrote down %v, want 5 and 9", got)
	}
	tt.e.close()
}

// TestDevStateHiddenScroll scrolls back a scroll container hidden as the
// window starts once it shows: what was kept of it waits for it to be
// laid out.
func TestDevStateHiddenScroll(t *testing.T) {
	view := func(hidden *Signal[bool]) func() {
		return func() {
			ScrollView().Style(Style{Height: style.Px(150)}).Label("Notes").Hidden(hidden.Get).Children(func() {
				for i := range 50 {
					Text(fmt.Sprintf("Note %d", i))
				}
			})
		}
	}
	tt := devTester(view(NewSignal(false)), nil)
	notes, _ := tt.Find("Notes")
	tt.Scroll(notes.Center(), 0, 120)
	tt.Frame()
	scrolled := tt.e.x(tt.find("Notes")).scrollY
	data := tt.e.keptNow()
	tt.e.close()

	hidden := NewSignal(true)
	tt2 := devTester(view(hidden), data)
	tt2.Frame()
	hidden.Set(false)
	tt2.Frame()
	tt2.Frame()
	if got := tt2.e.x(tt2.find("Notes")).scrollY; scrolled == 0 || got != scrolled {
		t.Errorf("scrolled to %v, then brought back to %v", scrolled, got)
	}
	tt2.e.close()
}
