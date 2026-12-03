package ui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// outlineFiles is a tree of paths: a directory's children, nil for a file.
var outlineFiles = map[string][]string{
	"src":       {"src/ui", "src/main.go"},
	"src/ui":    {"src/ui/list.go", "src/ui/tree.go"},
	"docs":      {},
	"README.md": nil,
}

func outlineKids(path string) []string { return outlineFiles[path] }

func baseName(path string) string { return path[strings.LastIndexByte(path, '/')+1:] }

func pathKey(p string) string { return p }

// arrowOf clicks the arrow of the row showing name, holding mods.
func arrowOf(t *testing.T, tt *Tester, name string, mods Modifiers) {
	t.Helper()
	r := textBox(tt, name)
	if r.W == 0 {
		t.Fatalf("no %q among %q", name, tt.Texts())
	}
	tt.HoldModifiers(mods)
	tt.ClickAt(Point{r.X - 10, r.Y + r.H/2})
	tt.HoldModifiers(0)
}

// TestTreeExpandAll checks the keys and clicks that open and close all
// inside an item, and that closing an item chooses it from a row inside.
func TestTreeExpandAll(t *testing.T) {
	sel := NewSignal("")
	open := NewSet[string]()
	roots := []string{"src", "docs", "README.md"}
	tt := NewTester(func() {
		Tree(roots, pathKey, outlineKids, func(p string, r TreeRow) { Text(baseName(p)) }).
			Expanded(open).Select(sel).RowLabel(baseName)
	}, 400, 400)
	if tt.HasText("main.go") {
		t.Fatal("a closed item shows its children")
	}
	// A click on the arrow opens; the row is not chosen.
	arrowOf(t, tt, "src", 0)
	if !open.PeekHas("src") || !tt.HasText("main.go") || sel.Peek() != "" {
		t.Fatalf("a click on the arrow: open %v, shows %q, chose %q", open.PeekHas("src"), tt.Texts(), sel.Peek())
	}
	// Right opens the item chosen, then goes to its first child; Left goes
	// to the parent, then closes it; with treeAllMod(), all inside.
	tt.Click("ui")
	for _, step := range []struct {
		mods   Modifiers
		key    Key
		chosen string
		open   bool
	}{
		{0, KeyRight, "src/ui", true},
		{0, KeyRight, "src/ui/list.go", true},
		{0, KeyLeft, "src/ui", true},
		{0, KeyLeft, "src/ui", false},
		{0, KeyLeft, "src", false},
		{0, KeyLeft, "src", false},
		{treeAllMod(), KeyRight, "src", true},
	} {
		tt.Key(step.mods, step.key)
		if got := sel.Peek(); got != step.chosen || open.PeekHas("src/ui") != step.open {
			t.Fatalf("%v %v: chose %q, src/ui open %v", step.mods, step.key, got, open.PeekHas("src/ui"))
		}
	}
	// treeAllMod() opened all inside src, which closes with them.
	tt.Key(treeAllMod(), KeyLeft)
	if open.PeekHas("src") || open.PeekHas("src/ui") {
		t.Fatalf("all-Left left open %v %v", open.PeekHas("src"), open.PeekHas("src/ui"))
	}
	// A click on the arrow with treeAllMod() opens all inside too.
	arrowOf(t, tt, "src", treeAllMod())
	if !open.PeekHas("src/ui") || !tt.HasText("tree.go") {
		t.Fatalf("an all-click: src/ui open %v", open.PeekHas("src/ui"))
	}
	// Closing an item moves the choice to it from a row inside.
	tt.Click("tree.go")
	arrowOf(t, tt, "src", 0)
	if sel.Peek() != "src" || tt.HasText("tree.go") {
		t.Errorf("after closing src, chose %q", sel.Peek())
	}
	// Closing another leaves the choice.
	arrowOf(t, tt, "src", 0)
	tt.Click("README.md")
	arrowOf(t, tt, "src", 0)
	if sel.Peek() != "README.md" {
		t.Errorf("closing src chose %q", sel.Peek())
	}
	// Assistive technology: a tree of items with their levels, open or not.
	arrowOf(t, tt, "src", treeAllMod())
	tree := accessOn(tt)
	for _, want := range []struct {
		name  string
		level int
		state platform.AccessStates
	}{
		{"src", 1, platform.AccessExpandable | platform.AccessExpanded},
		{"ui", 2, platform.AccessExpandable | platform.AccessExpanded},
		{"list.go", 3, 0},
		{"docs", 1, 0},
		{"README.md", 1, 0},
	} {
		n := accessNode(t, tree, RoleTreeItem, want.name)
		if got := n.States & (platform.AccessExpandable | platform.AccessExpanded); n.Level != want.level || got != want.state {
			t.Errorf("%s: level %d, states %b", want.name, n.Level, got)
		}
	}
}

// Each level of a tree adds Indent before its rows' arrows, 16 DIPs by
// default.
func TestTreeIndent(t *testing.T) {
	for _, indent := range []float32{-1, 6} {
		tt := NewTester(func() {
			tr := Tree([]string{"src"}, pathKey, outlineKids, func(p string, r TreeRow) { Text(baseName(p)) }).
				Expanded(NewSet("src", "src/ui"))
			if indent >= 0 {
				tr.Indent(indent)
			}
		}, 400, 400)
		parent, child := textBox(tt, "ui"), textBox(tt, "list.go")
		want := indent
		if want < 0 {
			want = treeIndent
		}
		if got := child.X - parent.X; child.W == 0 || got != want {
			t.Errorf("Indent %v: the child %v right of its parent, want %v", indent, got, want)
		}
	}
}

// A Prefix makes the start of the rows, its Arrow opening them.
func TestTreePrefix(t *testing.T) {
	open := NewSet[string]()
	tt := NewTester(func() {
		Tree([]string{"src", "README.md"}, pathKey, outlineKids, func(p string, r TreeRow) { Text(baseName(p)) }).
			Expanded(open).Indent(20).RowLabel(baseName).
			Prefix(func(r TreeRow) {
				Box().Style(Style{Width: style.Px(10 * float32(r.Depth())), NoShrink: true})
				r.Arrow().Style(Style{Width: 20, Height: 28, NoShrink: true}).Children(func() {
					if r.HasChildren() {
						Text(func() string {
							if r.Expanded() {
								return "-"
							}
							return "+"
						})
					}
				})
			})
	}, 400, 400)
	if got := strings.Join(tt.Texts(), " "); got != "+ src README.md" {
		t.Fatalf("shows %q", got)
	}
	if err := tt.Click("+"); err != nil {
		t.Fatal(err)
	}
	if !open.PeekHas("src") || !tt.HasText("main.go") || !tt.HasText("-") {
		t.Fatalf("a click on the prefix's arrow: %q", tt.Texts())
	}
	// The prefix indents, not Indent.
	if d := textBox(tt, "main.go").X - textBox(tt, "README.md").X; d != 10 {
		t.Errorf("main.go %v right of README.md", d)
	}
	if n := accessNode(t, accessOn(tt), RoleTreeItem, "src"); n.States&platform.AccessExpanded == 0 {
		t.Errorf("src: %+v", n)
	}
}

func TestOutlineTable(t *testing.T) {
	sel := NewSignal("")
	sort := NewSignal(SortOrder{Column: "Name"})
	open := NewSet[string]()
	roots := []string{"src", "docs", "README.md"}
	cols := []TableColumn{{Title: "Name", Sortable: true}, {Title: "Kind", Width: 100}}
	tt := NewTester(func() {
		Column().Style(Style{Width: style.Fill, Height: style.Fill}).Children(func() {
			OutlineTable(roots, pathKey, outlineKids, cols, func(p string, col int) {
				switch {
				case col == 0:
					Text(baseName(p))
				case outlineFiles[p] != nil:
					Text("Folder")
				default:
					Text("File")
				}
			}).Sort(sort).Select(sel).Expanded(open).RowLabel(baseName)
		})
	}, 400, 400)
	tt.Click("src")
	tt.Key(0, KeyRight)
	tt.Key(0, KeyRight)
	tt.Key(0, KeyRight)
	if sel.Peek() != "src/ui" || !open.PeekHas("src/ui") || !tt.HasText("list.go") {
		t.Fatalf("chose %q, shows %q", sel.Peek(), tt.Texts())
	}
	// The first column is indented as its items are deep.
	if d := textBox(tt, "ui").X - textBox(tt, "src").X; d != treeIndent {
		t.Errorf("ui is %v right of src", d)
	}
	// The other columns are not.
	if a, b := textBox(tt, "Folder"), textBox(tt, "File"); a.X != b.X {
		t.Errorf("Folder at %v, File at %v", a.X, b.X)
	}
	tree := accessOn(tt)
	accessNode(t, tree, RoleColumnHeader, "Name")
	if n := accessNode(t, tree, RoleTreeItem, "ui"); n.Level != 2 || n.States&platform.AccessChecked == 0 || n.States&platform.AccessExpanded == 0 {
		t.Errorf("ui: %+v", n)
	}
	// Sorting is the app's, the header shows it.
	tt.Click("Name")
	if !sort.Peek().Descending {
		t.Error("a click on Name did not reverse the order")
	}
	// The keys of a table's rows close all inside too.
	tt.Click("ui")
	tt.Key(treeAllMod(), KeyLeft)
	tt.Key(0, KeyLeft)
	tt.Key(treeAllMod(), KeyLeft)
	if open.PeekLen() != 0 || sel.Peek() != "src" {
		t.Errorf("closing all: open %v, chose %q", open.PeekKeys(), sel.Peek())
	}
}

// TestTreeExpandBudget checks what opening an item costs: the rows it
// shows, not the others.
func TestTreeExpandBudget(t *testing.T) {
	var roots []*tnode
	for i := range 20 {
		roots = append(roots, dir(strings.Repeat("d", i+1), dir("a"), dir("b")))
	}
	open := NewSet[string]()
	tt := NewTester(func() {
		Tree(roots, func(n *tnode) string { return n.name }, func(n *tnode) []*tnode { return n.kids },
			func(n *tnode, r TreeRow) { Text(n.name) }).Expanded(open).RowHeight(24)
	}, 400, 2000)
	tt.Frame()
	before := tt.Stats()
	open.Add("ddd")
	tt.Frame()
	s := tt.Stats()
	// Two rows of five nodes: the row, the start, its indentation, the
	// arrow and the text.
	if n := s.Made - before.Made; n > 10 {
		t.Errorf("opening an item made %d nodes", n)
	}
	if n := s.Bindings - before.Bindings; n > 20 {
		t.Errorf("opening an item ran %d bindings", n)
	}
}

// Assistive technology opens and closes an item without choosing it.
func TestTreeExpandsForAssistiveTechnology(t *testing.T) {
	sel := NewSignal("README.md")
	open := NewSet[string]()
	tt := NewTester(func() {
		Tree([]string{"src", "README.md"}, pathKey, outlineKids, func(p string, r TreeRow) { Text(baseName(p)) }).
			Expanded(open).Select(sel).RowLabel(baseName)
	}, 400, 400)
	tree := accessOn(tt)
	act := func(a platform.AccessActionKind) {
		t.Helper()
		n := accessNode(t, tt.Access(), RoleTreeItem, "src")
		tt.send(platform.SurfaceEvent{Kind: platform.AccessAction, ID: n.ID, Action: a})
		tt.Frame()
	}
	accessNode(t, tree, RoleTreeItem, "src")
	act(platform.AccessExpand)
	if !open.PeekHas("src") || sel.Peek() != "README.md" || !tt.HasText("main.go") {
		t.Fatalf("expanding src: open %v, chose %q", open.PeekHas("src"), sel.Peek())
	}
	act(platform.AccessCollapse)
	if open.PeekHas("src") || sel.Peek() != "README.md" {
		t.Fatalf("collapsing src: open %v, chose %q", open.PeekHas("src"), sel.Peek())
	}
}
