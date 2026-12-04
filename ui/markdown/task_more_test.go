package markdown

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/ui"
)

// taskCall is a call of Options.OnTask.
type taskCall struct {
	line    int
	checked bool
}

// clickBox clicks the center of a check box.
func clickBox(tt *ui.Tester, a platform.AccessNode) {
	tt.ClickAt(ui.Point{X: float32(a.Bounds.X + a.Bounds.W/2), Y: float32(a.Bounds.Y + a.Bounds.H/2)})
}

// boxFocused reports whether check box a has the keyboard focus.
func boxFocused(tt *ui.Tester, a platform.AccessNode) bool { return tt.Access().Focus == a.ID }

// lines joins ls with sep, ending the last one too: line k of the
// result, from 1, is ls[k-1].
func lines(sep string, ls ...string) string { return strings.Join(ls, sep) + sep }

// toggleTask checks or unchecks the task on line of src, from 1, as an
// app's OnTask writes the change into its Markdown.
func toggleTask(src string, line int, checked bool) string {
	ls := strings.SplitAfter(src, "\n")
	if checked {
		ls[line-1] = strings.Replace(ls[line-1], "[ ]", "[x]", 1)
	} else {
		ls[line-1] = strings.Replace(ls[line-1], "[x]", "[ ]", 1)
	}
	return strings.Join(ls, "")
}

// Every check box of a note whose tasks come after front matter and a
// code block holding what looks like a task, in nested lists, in an
// ordered list and in a quote, reports its item's line in the source and
// the other state, whatever the line endings.
func TestTaskClickReportsLineAndState(t *testing.T) {
	note := []string{
		"---",                    // 1, front matter: a rule, then a heading
		"title: Groceries",       // 2
		"tags: [home]",           // 3
		"---",                    // 4
		"",                       // 5
		"```md",                  // 6
		"- [ ] in code, no task", // 7
		"```",                    // 8
		"",                       // 9
		"- [ ] milk",             // 10
		"- [x] eggs",             // 11
		"  - [ ] free range",     // 12
		"    1. [X] a dozen",     // 13
		"- bread",                // 14, no task
		"",                       // 15
		"> - [ ] quoted",         // 16
	}
	want := []taskCall{{10, true}, {11, false}, {12, true}, {13, false}, {16, true}}
	names := []string{"milk", "eggs", "free range", "a dozen", "quoted"}
	for _, sep := range []string{"\n", "\r\n", "\r"} {
		var got []taskCall
		o := &Options{OnTask: func(line int, checked bool) { got = append(got, taskCall{line, checked}) }}
		src := lines(sep, note...)
		tt := ui.NewTester(func() { View(src, o) }, 500, 700)
		boxes := checkBoxes(tt)
		if len(boxes) != len(want) {
			t.Fatalf("%q: %d check boxes, want %d", sep, len(boxes), len(want))
		}
		for k, a := range boxes {
			checked := a.States&platform.AccessChecked != 0
			if a.Label != names[k] || checked == want[k].checked || a.States&platform.AccessFocusable == 0 || a.States&platform.AccessReadOnly != 0 {
				t.Errorf("%q: box %d is %+v, want %q, checked %v, focusable and not read-only", sep, k, a, names[k], !want[k].checked)
			}
			clickBox(tt, a)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q: OnTask got %v, want %v", sep, got, want)
		}
	}
}

// A check box is named by its task's text as it is now: after an edit,
// after a definition appended below makes its text a link, and of
// formatted text, its text alone.
func TestTaskNameFollowsItsText(t *testing.T) {
	src := ui.NewSignal("- [ ] milk\n- [ ] **oat** `milk`\n")
	o := &Options{OnTask: func(int, bool) {}}
	tt := ui.NewTester(func() { View(src, o) }, 400, 200)
	for _, edit := range []struct{ src, second string }{
		{src.Peek(), "oat milk"},
		{"- [ ] milk\n- [ ] [silk][s]\n", "[silk][s]"},
		{"- [ ] milk\n- [ ] [silk][s]\n\n[s]: https://example.com\n", "silk"},
		{"- [ ] milk\n- [ ] [wool][s]\n\n[s]: https://example.com\n", "wool"},
	} {
		src.Set(edit.src)
		tt.Frame()
		if b := checkBoxes(tt); len(b) != 2 || b[0].Label != "milk" || b[1].Label != edit.second {
			t.Errorf("after %q, the boxes are named %+v, want %q and %q", edit.src, b, "milk", edit.second)
		}
	}
}

// Check boxes without Options.OnTask show their state, read-only, and
// take neither the focus nor clicks.
func TestTasksWithoutOnTaskAreReadOnly(t *testing.T) {
	src := "- [ ] milk\n- [x] eggs\n"
	for _, o := range []*Options{nil, {OnLink: func(string) {}}} {
		tt := ui.NewTester(func() { View(src, o) }, 400, 200)
		checked := func(b []platform.AccessNode, k int) bool { return b[k].States&platform.AccessChecked != 0 }
		boxes := checkBoxes(tt)
		if len(boxes) != 2 || checked(boxes, 0) || !checked(boxes, 1) {
			t.Fatalf("boxes %+v, want milk unchecked and eggs checked", boxes)
		}
		for _, a := range boxes {
			if a.States&platform.AccessReadOnly == 0 || a.States&platform.AccessFocusable != 0 {
				t.Errorf("box %+v: want read-only and not focusable", a)
			}
			clickBox(tt, a)
		}
		tt.Key(0, ui.KeyTab)
		for _, a := range checkBoxes(tt) {
			if boxFocused(tt, a) {
				t.Errorf("Tab focused the read-only box %+v", a)
			}
		}
		if b := checkBoxes(tt); checked(b, 0) || !checked(b, 1) {
			t.Errorf("clicks changed the boxes: %+v", b)
		}
	}
}
