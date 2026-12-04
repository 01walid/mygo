package ui

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// TestAccessibilityOfLists checks a list's rows to assistive technology:
// each says which of all it is and that it can be chosen and focused,
// focusing one chooses it with the list taking the focus, the arrows
// move assistive technology's focus with the choice, and the last row
// made, out of view, scrolls into view when asked, the rows after it
// coming.
func TestAccessibilityOfLists(t *testing.T) {
	sel := NewSignal(-1)
	var l *ListElement[int, int]
	tt := NewTester(func() {
		Column().Style(Style{Height: style.Fill}).Children(func() {
			Button("Before").OnClick(func() {})
			l = List(ints(1000), self, func(i int, r ListRow) {
				Textf("Row %d", i).Style(Style{Height: 30})
			}).Select(sel).Label("Rows").Style(Style{Grow: 1})
		})
	}, 300, 400)
	tt.send(platform.SurfaceEvent{Kind: platform.AccessibilityOn})
	tree := tt.h.access
	item := accessHaving(t, tree, RoleListItem, "Row 3")
	if item.PosInSet != 4 || item.SetSize != 1000 {
		t.Errorf("row 3 is %d of %d", item.PosInSet, item.SetSize)
	}
	if item.States&(platform.AccessSelectable|platform.AccessFocusable) != platform.AccessSelectable|platform.AccessFocusable ||
		item.Actions&(platform.ActionPress|platform.ActionFocus|platform.ActionScrollIntoView) == 0 {
		t.Errorf("row 3: %+v", item)
	}
	accessHaving(t, tree, RoleText, "Row 3") // its content shows too
	if b := accessHaving(t, tree, RoleButton, "Before"); b.Actions&platform.ActionScrollIntoView != 0 {
		t.Error("a button out of any scroll container scrolls into view")
	}
	// Focusing a row chooses it, the list taking the focus: assistive
	// technology follows the choice as the arrows move it.
	tt.send(platform.SurfaceEvent{Kind: platform.AccessAction, ID: item.ID, Action: platform.AccessFocus})
	tree = tt.h.access
	if sel.Peek() != 3 || tree.Focus != item.ID || !l.Focused() {
		t.Fatalf("focused row 3: chose %d, focus on %d (row %d)", sel.Peek(), tree.Focus, item.ID)
	}
	if n, _ := accessByID(tree, item.ID); n.States&platform.AccessChecked == 0 {
		t.Error("the chosen row is not chosen")
	}
	tt.Key(0, KeyDown)
	tree = tt.h.access
	if n, ok := accessByID(tree, tree.Focus); !ok || n.PosInSet != 5 || n.States&platform.AccessChecked == 0 {
		t.Errorf("Down: the focus is on %+v", n)
	}
	last := platform.AccessNode{}
	for _, n := range tree.Nodes {
		if n.Role == RoleListItem && n.PosInSet > last.PosInSet {
			last = n
		}
	}
	if last.Bounds.Y+last.Bounds.H <= 400 {
		t.Fatalf("the last row made shows: %+v", last)
	}
	tt.send(platform.SurfaceEvent{Kind: platform.AccessAction, ID: last.ID, Action: platform.AccessScrollIntoView})
	tree = tt.h.access
	if n, ok := accessByID(tree, last.ID); !ok || n.Bounds.Y+n.Bounds.H > 400.01 {
		t.Errorf("scrolled into view: %+v (%v)", n, ok)
	}
	beyond := false
	for _, n := range tree.Nodes {
		beyond = beyond || n.Role == RoleListItem && n.PosInSet > last.PosInSet
	}
	if !beyond {
		t.Error("no row after it came")
	}
}

// TestAccessibilityScrollsToARowNoLongerBuilt: a frame that scrolled to a
// row made more rows around it than the next keeps; assistive technology
// may ask for one of those, which then scrolls into view.
func TestAccessibilityScrollsToARowNoLongerBuilt(t *testing.T) {
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(ints(1000), self, func(i int, r ListRow) {
			Textf("Row %d", i).Style(Style{Height: 30})
		}).Style(Style{Width: style.Fill, Height: style.Fill})
	}, 300, 400)
	tt.send(platform.SurfaceEvent{Kind: platform.AccessibilityOn})
	handle(func() { l.ScrollTo(20, style.Center) })
	tt.Frame()
	tree := tt.h.access
	last := platform.AccessNode{}
	for _, n := range tree.Nodes {
		if n.Role == RoleListItem && n.PosInSet > last.PosInSet {
			last = n
		}
	}
	tt.send(platform.SurfaceEvent{Kind: platform.AccessAction, ID: last.ID, Action: platform.AccessScrollIntoView})
	r, ok := tt.Find(fmt.Sprintf("Row %d", last.PosInSet-1))
	if !ok || r.Y < 0 || r.Y+r.H > 400.01 {
		t.Errorf("row %d after asking to see it: %v (%v)", last.PosInSet-1, r, ok)
	}
}

// TestAccessibilityOfTables checks a table's rows to assistive
// technology: the header first, then rows that say which of all they are
// and hold their cells alone; a click on a row gives assistive
// technology's focus to it.
func TestAccessibilityOfTables(t *testing.T) {
	sel := NewSignal(2)
	cols := []TableColumn{{Title: "Name"}, {Title: "Size", Width: 80}}
	tt := NewTester(func() {
		Table(ints(500), self, cols, func(row, col int) { Textf("Cell %d %d", row, col) }).
			Select(sel).Style(Style{Width: style.Fill, Height: style.Fill})
	}, 400, 300)
	tt.send(platform.SurfaceEvent{Kind: platform.AccessibilityOn})
	tree := tt.h.access
	rows := 0
	for _, n := range tree.Nodes {
		if n.Role != RoleRow {
			continue
		}
		if rows++; rows == 1 {
			if n.PosInSet != 0 {
				t.Errorf("the header is row %d", n.PosInSet)
			}
			continue
		}
		if n.SetSize != 500 || n.States&platform.AccessSelectable == 0 {
			t.Errorf("a row: %+v", n)
		}
		// A row holds its cells, not another row.
		for _, m := range tree.Nodes {
			if inside(tree, m, n.ID) && m.Role != RoleCell {
				t.Errorf("row %d holds a node of role %d", n.PosInSet, m.Role)
			}
		}
	}
	if rows < 5 {
		t.Errorf("%d rows", rows)
	}
	tt.Click("Cell 4 0")
	tree = tt.h.access
	if n, ok := accessByID(tree, tree.Focus); !ok || n.Role != RoleRow || n.PosInSet != 5 {
		t.Errorf("clicked row 4: the focus is on %+v", n)
	}
}
