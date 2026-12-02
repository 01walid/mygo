package ui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
)

func TestSelect(t *testing.T) {
	plan := NewSignal("Free")
	other := 0
	tt := NewTester(func(c *Context) {
		Row(c).Style(Style{Padding: style.Pad(20), Gap: 100, Align: style.Start}).Children(func() {
			Select(c, plan, []string{"Free", "Pro", "Team"}).Label("Plan")
			Button(c, "Other").OnClick(func() { other++ })
		})
	}, 400, 400)
	tt.Click("Plan")
	if !tt.HasText("Team") {
		t.Fatalf("the options did not show: %q", tt.Texts())
	}
	wantFocus(t, tt, "Free") // the choice is highlighted
	tt.Click("Team")
	if plan.Peek() != "Team" || tt.HasText("Pro") {
		t.Errorf("plan %q, texts %q", plan.Peek(), tt.Texts())
	}
	wantFocus(t, tt, "Plan")
	// The keys.
	tt.Key(0, KeyDown)
	wantFocus(t, tt, "Team")
	tt.Key(0, KeyHome)
	tt.Key(0, KeyDown)
	tt.Key(0, KeyEnter)
	if plan.Peek() != "Pro" {
		t.Errorf("plan %q after Home, Down, Enter", plan.Peek())
	}
	tt.Key(0, KeySpace)
	tt.Key(0, KeyF)
	wantFocus(t, tt, "Free")
	tt.Key(0, KeyEscape)
	if plan.Peek() != "Pro" || tt.HasText("Team") {
		t.Errorf("Escape: plan %q, texts %q", plan.Peek(), tt.Texts())
	}
	wantFocus(t, tt, "Plan")
	// A press outside closes it and goes no further.
	tt.Click("Plan")
	tt.Click("Other")
	if other != 0 || tt.HasText("Team") {
		t.Errorf("a press outside: other %d, texts %q", other, tt.Texts())
	}
	for _, n := range tt.Access().Nodes {
		if n.Label == "Plan" && (n.Role != RolePopUpButton || n.Value != "Pro") {
			t.Errorf("Plan is %v %q, plan %q", n.Role, n.Value, plan.Peek())
		}
	}
}

func TestSelectPopupFitsTheWindow(t *testing.T) {
	var opts []string
	for i := range 40 {
		opts = append(opts, "Option "+string(rune('A'+i%26))+string(rune('a'+i/26)))
	}
	v := NewSignal(opts[0])
	tt := NewTester(func(c *Context) {
		Column(c).Style(Style{Padding: style.Pad(20)}).Children(func() {
			Select(c, v, opts).Label("Pick")
		})
	}, 300, 300)
	tt.Click("Pick")
	tt.Key(0, KeyEnd)
	r := box(t, tt, opts[len(opts)-1])
	if r.Y+r.H > 300 || r.Y < 0 {
		t.Errorf("the last option at %v is out of the window after End", r)
	}
	tt.Key(0, KeyEnter)
	if v.Peek() != opts[len(opts)-1] {
		t.Errorf("chose %q", v.Peek())
	}
}

func TestCombobox(t *testing.T) {
	font := NewSignal("Helvetica")
	fonts := []string{"Arial", "Courier", "Helvetica", "Times", "Comic Sans"}
	tt := NewTester(func(c *Context) {
		Column(c).Style(Style{Padding: style.Pad(20), Gap: 8, Align: style.Start}).Children(func() {
			Combobox(c, font, fonts).Label("Font")
			Button(c, "Elsewhere")
		})
	}, 400, 400)
	tt.Focus("Font")
	tt.Key(Cmd, KeyA)
	tt.Type("co")
	texts := tt.Texts()
	if !slices.Contains(texts, "Courier") || !slices.Contains(texts, "Comic Sans") || slices.Contains(texts, "Arial") {
		t.Fatalf("typing co shows %q", texts)
	}
	wantFocus(t, tt, "Font")
	tt.Key(0, KeyDown)
	tt.Key(0, KeyEnter)
	if font.Peek() != "Comic Sans" || tt.HasText("Courier") {
		t.Errorf("chose %q, texts %q", font.Peek(), tt.Texts())
	}
	wantFocus(t, tt, "Font")
	// Down shows them all.
	tt.Key(0, KeyDown)
	if !tt.HasText("Arial") {
		t.Error("Down did not show every option")
	}
	tt.Key(0, KeyEscape)
	if tt.HasText("Arial") {
		t.Error("Escape left the options")
	}
	// A click on an option chooses it, and the field keeps the focus.
	tt.Key(Cmd, KeyA)
	tt.Type("t")
	tt.Click("Times")
	if font.Peek() != "Times" {
		t.Errorf("chose %q", font.Peek())
	}
	wantFocus(t, tt, "Font")
	// Leaving the field puts the choice back.
	tt.Key(Cmd, KeyA)
	tt.Type("zz")
	tt.Click("Elsewhere")
	if font.Peek() != "Times" || tt.find("Font") == 0 {
		t.Fatalf("font %q", font.Peek())
	}
	ed := tt.e.ext[tt.find("Font")].widget.(*textEdit)
	if ed.value.Peek() != "Times" {
		t.Errorf("the field shows %q after it lost the focus", ed.value.Peek())
	}
}
