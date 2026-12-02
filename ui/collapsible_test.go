package ui

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

func TestCollapsible(t *testing.T) {
	open := NewSignal(false)
	tt := NewTester(func(c *Context) {
		Column(c).Style(Style{Gap: 8}).Children(func() {
			Collapsible(c, "Advanced", open, func() {
				Text(c, "Inside")
				Button(c, "Inner")
			})
			Button(c, "After")
		})
	}, 400, 400)
	if tt.HasText("Inside") {
		t.Fatal("closed, it shows its content")
	}
	if n := accessNode(t, tt.Access(), platform.RoleDisclosure, "Advanced"); n.States&platform.AccessExpanded != 0 {
		t.Errorf("closed, the disclosure: %+v", n)
	}
	tt.Click("Advanced")
	if !open.Peek() || !tt.HasText("Inside") {
		t.Fatalf("a click: open %v, shows %q", open.Peek(), tt.Texts())
	}
	if n := accessNode(t, tt.Access(), platform.RoleDisclosure, "Advanced"); n.States&platform.AccessExpanded == 0 {
		t.Errorf("open, the disclosure: %+v", n)
	}
	// Tab goes into the content; Space and Enter close and open.
	tt.Key(0, KeyTab)
	if !focused(tt, "Inner") {
		t.Fatal("Tab did not go into the content")
	}
	tt.Key(Shift, KeyTab)
	tt.Key(0, KeySpace)
	if open.Peek() || tt.HasText("Inside") {
		t.Fatal("Space did not close it")
	}
	tt.Key(0, KeyEnter)
	if !open.Peek() {
		t.Fatal("Enter did not open it")
	}
}

func TestAccordion(t *testing.T) {
	general, privacy, advanced := NewSignal(true), NewSignal(false), NewSignal(false)
	tt := NewTester(func(c *Context) {
		Accordion(c, func() {
			AccordionItem(c, "General", general, func() { Button(c, "Save") })
			AccordionItem(c, "Privacy", privacy, func() { Text(c, "Tracking") })
			AccordionItem(c, "Advanced", advanced, func() { Text(c, "Logs") })
		})
	}, 400, 400)
	if !tt.HasText("Save") || tt.HasText("Tracking") {
		t.Fatalf("shows %q", tt.Texts())
	}
	tt.Click("General")
	if general.Peek() || tt.HasText("Save") || !focused(tt, "General") {
		t.Fatalf("a click: open %v", general.Peek())
	}
	// The arrows, Home and End move between the headers.
	for _, step := range []struct {
		key  Key
		want string
	}{{KeyDown, "Privacy"}, {KeyDown, "Advanced"}, {KeyDown, "Advanced"}, {KeyHome, "General"}, {KeyUp, "General"}, {KeyEnd, "Advanced"}, {KeyUp, "Privacy"}} {
		tt.Key(0, step.key)
		if !focused(tt, step.want) {
			t.Fatalf("%v did not move to %s", step.key, step.want)
		}
	}
	tt.Key(0, KeyEnter)
	if !privacy.Peek() || !tt.HasText("Tracking") {
		t.Fatal("Enter did not open Privacy")
	}
	// Tab goes through the content of the sections open.
	tt.Key(Shift, KeyTab)
	tt.Key(0, KeySpace)
	if !general.Peek() || !tt.HasText("Save") {
		t.Fatal("Space did not open General")
	}
	tt.Key(0, KeyTab)
	if !focused(tt, "Save") {
		t.Fatal("Tab did not go into General's content")
	}
	for _, s := range []struct {
		name string
		open bool
	}{{"General", true}, {"Privacy", true}, {"Advanced", false}} {
		if n := accessNode(t, tt.Access(), platform.RoleDisclosure, s.name); (n.States&platform.AccessExpanded != 0) != s.open {
			t.Errorf("%s: %+v", s.name, n)
		}
	}
}

// The arrows, Home and End pass over the headers that are disabled, and
// scroll to the one that gets the focus.
func TestAccordionDisabledAndScroll(t *testing.T) {
	shut := NewSignal(false)
	tt := NewTester(func(c *Context) {
		Accordion(c, func() {
			AccordionItem(c, "One", shut, func() {})
			AccordionItem(c, "Two", shut, func() {}).Disabled(true)
			AccordionItem(c, "Three", shut, func() {})
		})
	}, 200, 200)
	tt.Click("Two")
	if shut.Peek() {
		t.Error("a disabled section opened")
	}
	tt.Click("One")
	tt.Key(0, KeyDown)
	if !focused(tt, "Three") {
		t.Fatal("Down did not pass over the disabled item")
	}
	var opens [20]*Signal[bool]
	var sc Element
	tt = NewTester(func(c *Context) {
		sc = ScrollView(c).Style(Style{Height: 100, Width: 200}).Children(func() {
			Accordion(c, func() {
				for i := range opens {
					opens[i] = NewSignal(false)
					AccordionItem(c, fmt.Sprintf("Section %c", 'A'+i), opens[i], func() {})
				}
			})
		})
	}, 200, 200)
	tt.Click("Section A")
	tt.Key(0, KeyEnd)
	if !focused(tt, "Section T") || tt.e.x(sc.id).scrollY == 0 {
		t.Errorf("End: scrolled to %v", tt.e.x(sc.id).scrollY)
	}
	tt.Key(0, KeyHome)
	if !focused(tt, "Section A") || tt.e.x(sc.id).scrollY > 1 {
		t.Errorf("Home: scrolled to %v", tt.e.x(sc.id).scrollY)
	}
}

func TestToolbar(t *testing.T) {
	clicks := 0
	tt := NewTester(func(c *Context) {
		Column(c).Children(func() {
			Toolbar(c, func() {
				Button(c, "Bold").OnClick(func() { clicks++ })
				Button(c, "Italic")
				Spacer(c)
				Button(c, "Share").Style(Style{Background: style.Palette.Accent})
			}).Label("Format").Style(Style{Width: style.Fill})
			Button(c, "After")
		})
	}, 500, 200)
	tt.Click("Bold")
	if clicks != 1 || !focused(tt, "Bold") {
		t.Fatal("a click")
	}
	for _, step := range []struct {
		key  Key
		want string
	}{{KeyRight, "Italic"}, {KeyRight, "Share"}, {KeyRight, "Share"}, {KeyHome, "Bold"}, {KeyEnd, "Share"}, {KeyLeft, "Italic"}} {
		tt.Key(0, step.key)
		if !focused(tt, step.want) {
			t.Fatalf("%v did not move to %s", step.key, step.want)
		}
	}
	// One stop of Tab.
	tt.Key(0, KeyTab)
	if !focused(tt, "After") {
		t.Fatal("Tab did not leave the toolbar")
	}
	// Its buttons take no face until hovered, but those the app styled.
	tt.MoveTo(Point{250, 190})
	bold := tt.e.style(tt.find("Bold"))
	if tt.e.theme.Resolve(bold.Background).A != 0 {
		t.Errorf("a toolbar's button has a face: %+v", bold.Background)
	}
	if tt.e.style(tt.find("Share")).Background != style.Palette.Accent {
		t.Error("the app's style of a button was lost")
	}
	accessNode(t, tt.Access(), platform.RoleToolbar, "Format")
}
