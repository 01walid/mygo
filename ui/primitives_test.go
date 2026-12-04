package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// Elements of an app's own take the roles, levels, states, values and
// ranges it gives them, and a menu's active descendant has the focus.
func TestAccessStatesOfYourOwn(t *testing.T) {
	mixed := NewSignal(CheckMixed)
	tt := NewTester(func() {
		Column().Style(Style{Align: style.Start}).Children(func() {
			Text("Settings").Role(RoleHeading).Level(2)
			CheckboxStateBase(mixed).Style(Style{Width: 20, Height: 20}).Label("All")
			Box().Style(Style{Width: 20, Height: 20}).Focusable().Role(RolePopUpButton).Label("Date").Expanded(true).Value("May 4")
			Box().Style(Style{Width: 80, Height: 20}).Focusable().Role(RoleSlider).Label("Rating").Range(0, 5, 3.0)
			menu := Column().Focusable().Role(RoleMenu).Label("Edit").AutoFocus()
			menu.Children(func() {
				Text("Cut").Role(RoleMenuItem)
				bold := Text("Bold").Role(RoleMenuItemCheckBox).Checked(true)
				Text("Left").Role(RoleMenuItemRadio).Checked(false)
				menu.ActiveDescendant(bold)
			})
		})
	}, 300, 300)
	tt.send(platform.SurfaceEvent{Kind: platform.AccessibilityOn})
	tree := tt.Access()
	if h := accessNode(t, tree, RoleHeading, "Settings"); h.Level != 2 {
		t.Errorf("heading level %d", h.Level)
	}
	if all := accessNode(t, tree, RoleCheckBox, "All"); all.States&platform.AccessMixed == 0 {
		t.Errorf("the check box is not mixed: %b", all.States)
	}
	if date := accessNode(t, tree, RolePopUpButton, "Date"); date.States&platform.AccessExpanded == 0 || date.Value != "May 4" {
		t.Errorf("pop-up button: %+v", date)
	}
	if r := accessNode(t, tree, RoleSlider, "Rating"); r.Min != 0 || r.Max != 5 || r.Now != 3 {
		t.Errorf("slider range %v..%v at %v", r.Min, r.Max, r.Now)
	}
	menu := accessNode(t, tree, RoleMenu, "Edit")
	accessNode(t, tree, RoleMenuItem, "Cut")
	bold := accessNode(t, tree, RoleMenuItemCheckBox, "Bold")
	left := accessNode(t, tree, RoleMenuItemRadio, "Left")
	if bold.States&platform.AccessChecked == 0 || left.States&platform.AccessChecked != 0 {
		t.Errorf("menu items checked: bold %b, left %b", bold.States, left.States)
	}
	// A menu holds its items, which are not folded into its name.
	if bold.Parent < 0 || tree.Nodes[bold.Parent].ID != menu.ID {
		t.Error("the item is not inside the menu")
	}
	if tree.Focus != bold.ID {
		t.Errorf("the focus is on %d, not on the active descendant %d", tree.Focus, bold.ID)
	}
}

// A region busy loading says so, and the items of a landmark which is
// current; loaded, the region has nothing of its own to say.
func TestBusyAndCurrent(t *testing.T) {
	loading := NewSignal(true)
	tt := NewTester(func() {
		Column().Style(Style{Align: style.Start}).Children(func() {
			Column().Busy(loading).Children(func() {
				Text("Inbox")
			})
			Row().Role(RoleNavigation).Label("Steps").Children(func() {
				Text("Cart")
				Text("Payment").Current(CurrentStep)
				Text("Today").Current(CurrentDate)
			})
		})
	}, 400, 300)
	tt.send(platform.SurfaceEvent{Kind: platform.AccessibilityOn})
	tree := tt.Access()
	inbox := accessNode(t, tree, RoleText, "Inbox")
	if inbox.Parent < 0 || tree.Nodes[inbox.Parent].Role != platform.RoleGroup || tree.Nodes[inbox.Parent].States&platform.AccessBusy == 0 {
		t.Fatalf("the text is not in a busy group: %+v", inbox)
	}
	region := tree.Nodes[inbox.Parent].ID
	steps := accessNode(t, tree, RoleNavigation, "Steps")
	for _, c := range []struct {
		label string
		want  platform.AccessCurrent
	}{{"Cart", platform.CurrentNone}, {"Payment", platform.CurrentStep}, {"Today", platform.CurrentDate}} {
		n := accessNode(t, tree, RoleText, c.label)
		if n.Current != c.want {
			t.Errorf("%s: current %v, want %v", c.label, n.Current, c.want)
		}
		if n.Parent < 0 || tree.Nodes[n.Parent].ID != steps.ID {
			t.Errorf("%s is not in the landmark", c.label)
		}
	}
	loading.Set(false)
	tt.Frame()
	tree = tt.Access()
	for _, n := range tree.Nodes {
		if n.ID == region || n.States&platform.AccessBusy != 0 {
			t.Errorf("still busy: %+v", n)
		}
	}
	if inbox := accessNode(t, tree, RoleText, "Inbox"); inbox.Parent >= 0 && tree.Nodes[inbox.Parent].Role == platform.RoleGroup {
		t.Errorf("the text is still in a group: %+v", tree.Nodes[inbox.Parent])
	}
}

// A read-only input takes no typing, deleting, pasting or value from
// assistive technology, and keeps the input method off, but copies; it
// is editable again once it is no longer read-only.
func TestReadOnlyInput(t *testing.T) {
	text, readOnly := NewSignal("hello"), NewSignal(true)
	tt := NewTester(func() {
		TextInputBase(text).ReadOnly(readOnly).Style(Style{Width: 100}).Label("name")
	}, 200, 50)
	tt.Click("name")
	tt.Key(0, KeyEnd)
	tt.Type("x")
	tt.Key(0, KeyBackspace)
	tt.Command("paste")
	if text.Get() != "hello" {
		t.Fatalf("a read-only input became %q", text.Get())
	}
	if in := tt.TextInputState(); in.Active && !in.NoInputMethod {
		t.Error("a read-only input turned the input method on")
	}
	tt.Key(Cmd, KeyA)
	tt.Key(Cmd, KeyC)
	if got := tt.Clipboard(); got != "hello" {
		t.Errorf("copied %q", got)
	}
	tt.send(platform.SurfaceEvent{Kind: platform.AccessibilityOn})
	field := accessNode(t, tt.Access(), RoleTextField, "name")
	if field.States&platform.AccessReadOnly == 0 || field.Actions&platform.ActionSetValue != 0 {
		t.Errorf("assistive technology sees %+v", field)
	}
	tt.send(platform.SurfaceEvent{Kind: platform.AccessAction, ID: field.ID, Action: platform.AccessSetValue, Text: "bye"})
	if text.Get() != "hello" {
		t.Fatalf("assistive technology set a read-only input to %q", text.Get())
	}
	readOnly.Set(false)
	tt.Frame()
	tt.Key(0, KeyEnd)
	tt.Type("!")
	if text.Get() != "hello!" {
		t.Errorf("typed into %q", text.Get())
	}
}

// What an input method composes is not the input's text until it
// commits, which does not submit.
func TestComposing(t *testing.T) {
	text := NewSignal("")
	submitted := 0
	tt := NewTester(func() {
		TextInputBase(text).OnSubmit(func() { submitted++ }).Style(Style{Width: 100}).Label("name")
	}, 200, 50)
	tt.Click("name")
	tt.Compose("ni", 2)
	if text.Get() != "" {
		t.Fatalf("composing, the text is %q", text.Get())
	}
	tt.Type("你")
	if text.Get() != "你" {
		t.Errorf("after the commit, the text is %q", text.Get())
	}
	if submitted != 0 {
		t.Errorf("submitted %d times", submitted)
	}
}

// A panel attached to a link inside a text goes below the link's words.
func TestAttachToInlineText(t *testing.T) {
	var link Element
	tt := NewTester(func() {
		RichText(func() {
			Text("Read the ")
			link = Link("guide", "https://example.com")
			Text(" first.")
		}).Style(Style{Width: 300})
		AttachTo(link, Placement{Side: SideBottom, EdgeMargin: -1}, func(p Element) {
			p.Label("card").Style(Style{Width: 80, Height: 40})
		})
	}, 400, 200)
	tt.Frame()
	l := link.Bounds()
	card := box(t, tt, "card")
	if l.W <= 0 || card.X != l.X || card.Y != l.Y+l.H {
		t.Errorf("the link at %v, the card at %v", l, card)
	}
}

// Assistive technology learns how far the keys move the value of each
// kind of range.
func TestRangeSteps(t *testing.T) {
	a, b, s, low, high := NewSignal(50.0), NewSignal(50.0), NewSignal(5.0), NewSignal(10.0), NewSignal(90.0)
	stars := NewSignal(3)
	tt := NewTester(func() {
		Column().Style(Style{Align: style.Start}).Children(func() {
			Slider(a, 0, 200).Label("plain")
			SliderBase(b, 0, 100, SliderOptions{Step: 5}).Style(Style{Width: 100, Height: 20}).Label("stepped")
			Stepper(s, 0, 10, 0.5).Label("stepper")
			RangeSlider(low, high, 0, 100, 10).Label("price")
			Rating(stars, 5).Label("stars")
			Box().Style(Style{Width: 80, Height: 20}).Focusable().Role(RoleSlider).Label("custom").Range(0, 1, 0.5).Step(0.25)
			ProgressBar(0.5).Label("progress")
		})
	}, 400, 400)
	tree := tt.Access()
	for _, c := range []struct {
		role  platform.AccessRole
		label string
		step  float64
	}{
		{platform.RoleSlider, "plain", 10}, // a twentieth of the range (Slider)
		{platform.RoleSlider, "stepped", 5},
		{platform.RoleStepper, "stepper", 0.5},
		{platform.RoleSlider, "price minimum", 10},
		{platform.RoleSlider, "stars", 1},
		{platform.RoleSlider, "custom", 0.25},
		{platform.RoleProgress, "progress", 0},
	} {
		if n := accessNode(t, tree, c.role, c.label); n.Step != c.step {
			t.Errorf("%s: step %v, want %v", c.label, n.Step, c.step)
		}
	}
}
