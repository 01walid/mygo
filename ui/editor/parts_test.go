package editor

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// A diff's find bar takes clicks over the separator under it, which still
// takes them beside the bar, in both layouts.
func TestDiffFindBarOverSeparators(t *testing.T) {
	lines := make([]string, 60)
	for i := range lines {
		lines[i] = "name " + strconv.Itoa(i)
	}
	old := strings.Join(lines, "\n")
	lines[30] = "changed"
	nw := strings.Join(lines, "\n")
	for _, layout := range []DiffLayout{DiffUnified, DiffSplit} {
		d := &DiffState{Old: NewBuffer(old), New: NewBuffer(nw), Layout: layout}
		tt := newTester(func(c *ui.Context) { DiffView(c, d).Style(fillStyle) }, 900, 300)
		tt.Frame()
		tt.Frame()
		d.Find("name")
		tt.Frame()
		if err := tt.Click("Match case"); err != nil {
			t.Fatal(err)
		}
		if !d.eds[1].find.caseSens {
			t.Errorf("layout %v: a click on Match case did not reach the find bar", layout)
		}
		if err := tt.Click("Expand 27 unmodified lines"); err != nil {
			t.Fatal(err)
		}
		if tt.HasText("Expand 27 unmodified lines") {
			t.Errorf("layout %v: the separator under the bars' box did not expand", layout)
		}
	}
}

// TestDiffSeparatorsKeepRoomOnlyForScrollbars: a diff that fits its
// content shows no scroll bar, so its separators run to the viewer's right
// edge; one that scrolls keeps the room of the scroll bar's track.
func TestDiffSeparatorsKeepRoomOnlyForScrollbars(t *testing.T) {
	lines := make([]string, 60)
	for i := range lines {
		lines[i] = "line " + strconv.Itoa(i)
	}
	old := strings.Join(lines, "\n")
	lines[30] = "changed"
	nw := strings.Join(lines, "\n")

	for _, tc := range []struct {
		name string
		fit  bool
		want float32 // where the separators end, from the viewer's left edge
	}{
		{"fit content", true, 800},
		{"scrolling", false, 800 - scrollbarWidth},
	} {
		d := &DiffState{Old: NewBuffer(old), New: NewBuffer(nw), FitContent: tc.fit}
		var right float32
		d.RenderSeparator = func(c *ui.Context, sep ui.Element, s *DiffSeparator) {
			// A frame's bounds are the last frame's, which the second Frame reads.
			b := sep.Bounds()
			right = b.X + b.W
			sep.Children(func() { ui.Text(c, "separator") })
		}
		tt := newTester(func(c *ui.Context) { DiffView(c, d).Style(ui.Style{Width: ui.Fill}) }, 800, 600)
		tt.Frame()
		tt.Frame()
		if right != tc.want {
			t.Errorf("%s: separators end at %v, want %v", tc.name, right, tc.want)
		}
	}
}

// The sides of a split diff wrap their lines at the same width, whether
// or not it fits its content, though only the new side draws the scroll
// bar of a viewer that scrolls.
func TestDiffSplitSidesWrapAlike(t *testing.T) {
	long := strings.Repeat("word ", 80)
	old := "a\n" + long + "\nb\nc"
	nw := "a\n" + long + "\nB\nc"
	for _, fit := range []bool{false, true} {
		d := &DiffState{Old: NewBuffer(old), New: NewBuffer(nw), Layout: DiffSplit, Wrap: true, FitContent: fit}
		tt := newTester(func(c *ui.Context) { DiffView(c, d).Style(ui.Style{Width: ui.Fill}) }, 800, 600)
		tt.Frame()
		tt.Frame()
		if o, n := d.eds[0].view.wrapWidth, d.eds[1].view.wrapWidth; o != n || o <= 0 {
			t.Errorf("FitContent %v: the old side wraps at %v, the new one at %v", fit, o, n)
		}
	}
}

// A diff that fits its content is as high as its lines with the unchanged
// ones folded before it is first drawn: below the view of a scroll
// container, it would else stand as high as all its lines until scrolled
// to, then shrink, and the container's end with it, under the user.
func TestDiffFitContentFoldsBeforeDrawn(t *testing.T) {
	var lines []string
	for i := range 400 {
		lines = append(lines, "line "+strconv.Itoa(i))
	}
	old := strings.Join(lines, "\n")
	lines[200] = "changed"
	nw := strings.Join(lines, "\n")
	for _, layout := range []DiffLayout{DiffUnified, DiffSplit} {
		d := &DiffState{Old: NewBuffer(old), New: NewBuffer(nw), Layout: layout, FitContent: true}
		var h float32
		tt := newTester(func(c *ui.Context) {
			ui.ScrollView(c).Style(fillStyle).Children(func() {
				ui.Box(c).Style(ui.Style{Height: ui.Px(5000)})
				// A frame's bounds are the last frame's.
				h = DiffView(c, d).Style(ui.Style{Width: ui.Fill}).Bounds().H
			})
		}, 800, 600)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if max := float32(40 * d.eds[1].view.lineHeight); h <= 0 || h > max {
			t.Errorf("layout %v: the diff not yet drawn is %v high, want at most %v", layout, h, max)
		}
	}
}

// A long diff that fits its content measures the wraps of the lines it
// shows, not of those it folds away, which it measures once they show:
// a window resized through widths would else measure every line at each.
func TestDiffFitContentMeasuresLinesShown(t *testing.T) {
	var lines []string
	for i := range 20000 {
		lines = append(lines, "line "+strconv.Itoa(i)+" "+strings.Repeat("word ", i%40))
	}
	old := strings.Join(lines, "\n")
	lines[10000] = "changed"
	nw := strings.Join(lines, "\n")
	d := &DiffState{Old: NewBuffer(old), New: NewBuffer(nw), Wrap: true, FitContent: true}
	// Compared before a window shows them, so that the first frame folds:
	// while a comparison off the main thread runs, every line shows.
	d.Hunks()
	tt := newTester(func(c *ui.Context) {
		ui.ScrollView(c).Style(fillStyle).Children(func() { DiffView(c, d).Style(ui.Style{Width: ui.Fill}) })
	}, 800, 600)
	tt.Frame()
	tt.Frame()
	if d.Comparing() {
		t.Fatal("compared again off the main thread")
	}
	v := &d.eds[1].view
	if known := v.heights.wraps.known; known == 0 || known > 1000 {
		t.Errorf("%d of the %d lines' wraps measured, those shown being a few", known, v.text.LineCount())
	}
	d.ExpandUnchanged = true
	tt.Frame()
	tt.Frame()
	if known := v.heights.wraps.known; known < v.text.LineCount() {
		t.Errorf("all lines shown, %d of their %d wraps measured", known, v.text.LineCount())
	}
}

// HoverDelay sets how long the pointer rests before the hover is asked.
func TestCodeEditorHoverDelay(t *testing.T) {
	st := &State{Buffer: NewBuffer("SELECT 1\n"), HoverDelay: 2 * time.Second}
	asked := 0
	st.OnHover = func(r HoverRequest) { asked++ }
	tt := newTester(func(c *ui.Context) { View(c, st).Style(fillStyle) }, 600, 300)
	tt.Frame()
	ed := &st.ed
	tt.Move(ed.textX+ed.view.charWidth*2, float32(-ed.scrollY)+ed.view.lineHeight/2)
	tt.Advance(time.Second)
	tt.Frame()
	if asked != 0 {
		t.Fatal("asked before the delay")
	}
	tt.Advance(1500 * time.Millisecond)
	tt.Frame()
	if asked != 1 {
		t.Fatalf("asked %d times after the delay", asked)
	}
}

// The pointer's first rest asks for a hover at the text's very start too.
func TestCodeEditorHoverAtStart(t *testing.T) {
	st := &State{Buffer: NewBuffer("SELECT 1\n")}
	var asked []int
	st.OnHover = func(r HoverRequest) { asked = append(asked, r.Offset) }
	tt := newTester(func(c *ui.Context) { View(c, st).Style(fillStyle) }, 600, 300)
	tt.Frame()
	ed := &st.ed
	tt.Move(ed.textX+ed.view.charWidth/4, float32(-ed.scrollY)+ed.view.lineHeight/2)
	tt.Advance(time.Hour)
	tt.Frame()
	if len(asked) != 1 || asked[0] != 0 {
		t.Fatalf("resting on the first character asked for %v", asked)
	}
}

// TestCodeEditorDefinitionLink checks that, with Cmd held over a word of
// an editor that goes to definitions, the word shows as a link under a
// pointing hand, and that letting go of Cmd takes it away.
func TestCodeEditorDefinitionLink(t *testing.T) {
	st := &State{Buffer: NewBuffer("first line\nsecond line\n")}
	tt := newTester(func(c *ui.Context) { View(c, st).Style(fillStyle) }, 600, 300)
	tt.Frame()
	tt.Move(st.ed.textX+st.ed.view.charWidth*2, 5)
	tt.HoldModifiers(ui.Cmd)
	tt.Frame()
	if st.ed.link != ([2]int{}) || tt.Cursor() == ui.CursorPointer {
		t.Fatalf("a link %v with no OnDefinition", st.ed.link)
	}
	st.OnDefinition = func(int) {}
	// The options are read as the pointer moves: retained, the editor
	// reads them as its handlers run.
	tt.Move(st.ed.textX+st.ed.view.charWidth*2+1, 5)
	if st.ed.link != [2]int{0, 5} || tt.Cursor() != ui.CursorPointer {
		t.Fatalf("link %v, cursor %v over \"first\" with Cmd held", st.ed.link, tt.Cursor())
	}
	tt.Move(st.ed.textX+st.ed.view.charWidth*8, 5)
	if st.ed.link != [2]int{6, 10} {
		t.Fatalf("link %v over \"line\"", st.ed.link)
	}
	tt.HoldModifiers(0)
	tt.Frame()
	if st.ed.link != ([2]int{}) || tt.Cursor() != ui.CursorText {
		t.Fatalf("link %v, cursor %v after Cmd was let go", st.ed.link, tt.Cursor())
	}
}

// TestCodeEditorNoDefinitionClick checks that NoDefinitionClick leaves
// Cmd+click to the other clicks, with no link, while F12 still goes to
// the definition, and that NoDefinitionLink keeps the click but not the
// link.
func TestCodeEditorNoDefinitionClick(t *testing.T) {
	var asked []int
	st := &State{Buffer: NewBuffer("first line\nsecond line\n"), NoDefinitionClick: true,
		OnDefinition: func(off int) { asked = append(asked, off) }}
	tt := newTester(func(c *ui.Context) { View(c, st).Style(fillStyle) }, 600, 300)
	tt.Frame()
	x := st.ed.textX + st.ed.view.charWidth*2
	tt.Move(x, 5)
	tt.HoldModifiers(ui.Cmd)
	tt.Frame()
	if st.ed.link != ([2]int{}) || tt.Cursor() == ui.CursorPointer {
		t.Fatalf("link %v, cursor %v with NoDefinitionClick", st.ed.link, tt.Cursor())
	}
	tt.ClickAtWith(ui.Cmd, x, 5)
	tt.Frame()
	if len(asked) != 0 {
		t.Fatalf("Cmd+click went to the definitions at %v", asked)
	}
	tt.Key(0, ui.KeyF12)
	tt.Frame()
	if len(asked) != 1 || asked[0] != 2 {
		t.Fatalf("F12 went to the definitions at %v, not at 2", asked)
	}

	asked = nil
	st.NoDefinitionClick, st.NoDefinitionLink = false, true
	// Long enough after the first click not to be its double click.
	tt.Advance(time.Second)
	tt.Move(x, 5)
	tt.HoldModifiers(ui.Cmd)
	tt.Frame()
	if st.ed.link != ([2]int{}) || tt.Cursor() == ui.CursorPointer {
		t.Fatalf("link %v, cursor %v with NoDefinitionLink", st.ed.link, tt.Cursor())
	}
	tt.ClickAtWith(ui.Cmd, x, 5)
	tt.Frame()
	if len(asked) != 1 || asked[0] != 2 {
		t.Fatalf("Cmd+click went to the definitions at %v, not at 2", asked)
	}
}

func TestCodeEditorMultiCursorModifier(t *testing.T) {
	for _, tc := range []struct {
		name     string
		opt      ui.Modifiers
		multiMod ui.Modifiers
		defMod   ui.Modifiers
	}{
		{name: "default-alt", opt: 0, multiMod: ui.Alt, defMod: ui.Cmd},
		{name: "explicit-alt", opt: ui.Alt, multiMod: ui.Alt, defMod: ui.Cmd},
		{name: "cmd", opt: ui.Cmd, multiMod: ui.Cmd, defMod: ui.Alt},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var asked []int
			st := &State{
				Buffer:              NewBuffer("abcd\nefgh\nijkl"),
				MultiCursorModifier: tc.opt,
				OnDefinition:        func(off int) { asked = append(asked, off) },
			}
			tt := newTester(func(c *ui.Context) { View(c, st).Style(fillStyle) }, 600, 300)
			tt.Frame()
			pointOf := func(off int) (float32, float32) {
				r, ok := st.Rect(off)
				if !ok {
					t.Fatalf("Rect(%d) not visible", off)
				}
				return r.X, r.Y + r.H/2
			}

			// Add caret at line 1 col 0, then remove it with the same modifier.
			st.Select(0, 0)
			tt.Frame()
			x1, y1 := pointOf(5) // "e"
			tt.ClickAtWith(tc.multiMod, x1, y1)
			tt.Frame()
			if sels := st.Selections(); len(sels) != 2 || sels[0].Head != 0 || sels[1].Head != 5 {
				t.Fatalf("add caret sels = %+v, want carets at 0 and 5", sels)
			}
			tt.Advance(time.Second)
			tt.ClickAtWith(tc.multiMod, x1, y1)
			tt.Frame()
			if sels := st.Selections(); len(sels) != 1 || sels[0].Head != 0 {
				t.Fatalf("remove caret sels = %+v, want caret at 0", sels)
			}

			// Column drag with multiMod|Shift via full pointer dispatch.
			tt.Advance(time.Second)
			xs, ys := pointOf(1)  // line 0 col 1
			xe, ye := pointOf(12) // line 2 col 2
			tt.HoldModifiers(tc.multiMod | ui.Shift)
			tt.Press(xs, ys)
			tt.Move(xe, ye)
			tt.Release(xe, ye)
			tt.HoldModifiers(0)
			if sels := st.Selections(); len(sels) != 3 || sels[0] != (Selection{1, 2}) || sels[1] != (Selection{6, 7}) || sels[2] != (Selection{11, 12}) {
				t.Fatalf("column drag sels = %+v, want [1..2, 6..7, 11..12]", sels)
			}

			// Definition link and click follow defMod, not multiMod.
			x0, y0 := pointOf(1)
			tt.Move(x0, y0)
			tt.HoldModifiers(tc.multiMod)
			tt.Frame()
			if st.ed.link != ([2]int{}) {
				t.Fatalf("link %v shown while holding multiMod", st.ed.link)
			}
			tt.HoldModifiers(tc.defMod)
			tt.Frame()
			if st.ed.link != [2]int{0, 4} || tt.Cursor() != ui.CursorPointer {
				t.Fatalf("link %v cursor %v while holding defMod", st.ed.link, tt.Cursor())
			}
			tt.Advance(time.Second)
			tt.ClickAtWith(tc.defMod, x0, y0)
			tt.Frame()
			if len(asked) != 1 || asked[0] != 1 {
				t.Fatalf("definition click asked = %v, want [1]", asked)
			}

			// NoDefinitionClick disables defMod click without affecting multiMod.
			st.NoDefinitionClick = true
			tt.Frame()
			asked = nil
			tt.Advance(time.Second)
			tt.ClickAtWith(tc.defMod, x0, y0)
			tt.Frame()
			if len(asked) != 0 {
				t.Fatalf("NoDefinitionClick still called OnDefinition: %v", asked)
			}
		})
	}

	// DiffState forwards MultiCursorModifier to both sides.
	d := &DiffState{
		Old:                 NewBuffer("abcd\nefgh"),
		New:                 NewBuffer("abcd\nefgh"),
		Layout:              DiffSplit,
		MultiCursorModifier: ui.Cmd,
	}
	tt := newTester(func(c *ui.Context) { DiffView(c, d).Style(fillStyle) }, 800, 300)
	tt.Frame()
	for i := range d.eds {
		if got := d.eds[i].multiCursorMod(); got != ui.Cmd {
			t.Fatalf("diff side %d multiCursorMod = %v, want ui.Cmd", i, got)
		}
	}
}
