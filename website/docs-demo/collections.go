package main

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Icons of the collections' demos.
var (
	collectionsIconImage = icon(`<rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="9" cy="9" r="2"/><path d="m21 15-3.1-3.1a2 2 0 0 0-2.8 0L6 21"/>`)
	collectionsIconCode  = icon(`<path d="m16 18 6-6-6-6M8 6l-6 6 6 6"/>`)
)

// collectionsFile is a file of the demos' lists and tables.
type collectionsFile struct {
	id   int
	name string
	kind string
	size int // in bytes
}

// collectionsFiles returns the demos' files, new each time, for a demo to
// keep its own and change them.
func collectionsFiles() []*collectionsFile {
	names := []string{
		"Annual Report.pdf", "Budget 2026.xlsx", "Beach.jpg", "Cover Letter.docx",
		"Design Review.key", "Expenses.csv", "Family.jpg", "Flight Tickets.pdf",
		"Garden Plan.png", "Groceries.txt", "Holiday Video.mov", "Invoice 1042.pdf",
		"Lecture Notes.md", "main.go", "Meeting Notes.txt", "Mountains.jpg",
		"Podcast Episode.mp3", "Quarterly Plan.pages", "README.md", "Recipes.pdf",
		"Resume.pdf", "Road Trip.png", "Screenshot.png", "Slides.key",
		"Sunset.jpg", "Taxes 2025.pdf", "Team Photo.jpg", "Wedding Speech.docx",
	}
	kinds := map[string]string{
		".pdf": "PDF document", ".xlsx": "Spreadsheet", ".csv": "CSV text", ".jpg": "JPEG image",
		".png": "PNG image", ".docx": "Word document", ".pages": "Pages document", ".key": "Keynote",
		".txt": "Plain text", ".md": "Markdown", ".go": "Go source", ".mov": "QuickTime movie",
		".mp3": "MP3 audio",
	}
	files := make([]*collectionsFile, len(names))
	for i, name := range names {
		// Sizes that look like files', the same at every run.
		size := (i*7919+1237)%9000*137 + 900
		if k := path.Ext(name); k == ".mov" || k == ".mp3" {
			size *= 40
		}
		files[i] = &collectionsFile{id: i, name: name, kind: kinds[path.Ext(name)], size: size}
	}
	return files
}

// collectionsSize formats a size in bytes as Finder does.
func collectionsSize(n int) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1f MB", float64(n)/1e6)
	case n >= 1_000:
		return fmt.Sprintf("%d KB", n/1000)
	}
	return fmt.Sprintf("%d bytes", n)
}

// collectionsFileIcon is the icon of a file by its name.
func collectionsFileIcon(name string) *ui.SVG {
	switch path.Ext(name) {
	case ".jpg", ".png":
		return collectionsIconImage
	case ".go":
		return collectionsIconCode
	}
	return iconFile
}

var (
	listBoxStyle = framed.With(ui.Style{Height: 196})
	fileRow      = ui.Style{Direction: s.Horizontal, Gap: 8, Align: s.Center, Grow: 1}
	fileSize     = ui.Style{FontSize: 12, Opacity: s.Frac(0.7)}
	bar          = ui.Style{Direction: s.Horizontal, Gap: 12, Align: s.Center, AlignSelf: s.Stretch}
)

func init() {
	// List: files to choose several of, by their IDs, and delete.
	demo("list", func() {
		files := ui.NewSignalFunc(collectionsFiles(), nil)
		chosen := ui.NewSet(files.Peek()[2].id)
		row := ui.NewSignal(files.Peek()[2].id)
		opened := ui.NewSignal("")
		ui.List(files, func(f *collectionsFile) int { return f.id }, func(f *collectionsFile, r ui.ListRow) {
			ui.Row().Style(fileRow).Children(func() {
				ui.Icon(collectionsFileIcon(f.name)).Style(icon16)
				ui.Text(f.name).Style(noWrap.With(grow))
				ui.Text(collectionsSize(f.size)).Style(fileSize)
			})
		}).Select(row).SelectMany(chosen).RowLabel(func(f *collectionsFile) string { return f.name }).
			OnActivate(func(f *collectionsFile) { opened.Set(f.name) }).Label("Files").Style(listBoxStyle)
		ui.Row().Style(bar).Children(func() {
			status(func() string {
				if o := opened.Get(); o != "" {
					return "Opened " + o
				}
				if len(files.Get()) == 0 {
					return "No files"
				}
				return fmt.Sprintf("%d files, %d chosen: Shift-click or Cmd-click to choose several", len(files.Get()), chosen.Len())
			})
			ui.Spacer()
			ui.Button("Restore").Disabled(func() bool { return len(files.Get()) == len(collectionsFiles()) }).OnClick(func() {
				files.Set(collectionsFiles())
				opened.Set("")
				chosen.Clear()
			})
			ui.Button(func() string { return fmt.Sprintf("Delete %d", chosen.Len()) }).
				Disabled(func() bool { return chosen.Len() == 0 }).OnClick(func() {
				files.Set(slices.DeleteFunc(slices.Clone(files.Peek()), func(f *collectionsFile) bool { return chosen.PeekHas(f.id) }))
				chosen.Clear()
				opened.Set("")
			})
		})
	})
}

func init() {
	// Table: files sorted by a column, chosen and opened.
	cols := []ui.TableColumn{
		{Title: "Name", Sortable: true, MinWidth: 140},
		{Title: "Kind", Width: 140, Sortable: true},
		{Title: "Size", Width: 90, Align: s.End, Sortable: true},
	}
	demo("table", func() {
		files := collectionsFiles()
		// The names, renamed in place: F2, or Return on macOS.
		names := map[int]*ui.Signal[string]{}
		for _, f := range files {
			names[f.id] = ui.NewSignal(f.name)
		}
		order := ui.NewSignal(ui.SortOrder{Column: "Name"})
		row := ui.NewSignal(1) // Budget 2026.xlsx
		chosen := ui.NewSet(1)
		opened := ui.NewSignal("")
		sorted := ui.NewMemoFunc(func() []*collectionsFile {
			sort := order.Get()
			s := slices.Clone(files)
			slices.SortStableFunc(s, func(a, b *collectionsFile) int {
				var r int
				switch sort.Column {
				case "Kind":
					r = cmp.Compare(a.kind, b.kind)
				case "Size":
					r = cmp.Compare(a.size, b.size)
				}
				if r == 0 {
					r = cmp.Compare(strings.ToLower(names[a.id].Peek()), strings.ToLower(names[b.id].Peek()))
				}
				if sort.Descending {
					r = -r
				}
				return r
			})
			return s
		}, nil)
		ui.Table(sorted, func(f *collectionsFile) int { return f.id }, cols, func(f *collectionsFile, col int) {
			switch col {
			case 0:
				ui.Row().Style(row8).Children(func() {
					ui.Icon(collectionsFileIcon(f.name)).Style(icon16)
					ui.EditableText(names[f.id]).Style(noWrap)
				})
			case 1:
				ui.Text(f.kind).Style(noWrap)
			case 2:
				ui.Text(collectionsSize(f.size))
			}
		}).Sort(order).Select(row).SelectMany(chosen).RowLabel(func(f *collectionsFile) string { return names[f.id].Peek() }).
			OnActivate(func(f *collectionsFile) { opened.Set(names[f.id].Peek()) }).Label("Files").Style(framed.With(ui.Style{Height: 236}))
		status(func() string {
			if o := opened.Get(); o != "" {
				return "Opened " + o
			}
			return fmt.Sprintf("%d chosen. Click a header to sort; double-click a row to open it", chosen.Len())
		})
	})
}

var row8 = ui.Style{Direction: s.Horizontal, Gap: 8, Align: s.Center}

// collectionsNode is a file or a folder of the trees' demos.
type collectionsNode struct {
	path string
	kids []*collectionsNode
}

// collectionsProject is the tree of a project's files.
func collectionsProject() []*collectionsNode {
	var node func(p string, kids ...string) *collectionsNode
	node = func(p string, kids ...string) *collectionsNode {
		n := &collectionsNode{path: p}
		for _, k := range kids {
			switch k {
			case "ui":
				n.kids = append(n.kids, node(p+"/ui", "button.go", "list.go", "outline.go", "table.go"))
			case "docs":
				n.kids = append(n.kids, node(p+"/docs", "README.md", "architecture.md"))
			case "examples":
				n.kids = append(n.kids, node(p+"/examples", "todo", "gallery"))
			default:
				n.kids = append(n.kids, node(p+"/"+k))
			}
		}
		return n
	}
	return []*collectionsNode{node("mygo", "ui", "docs", "examples", "app.go", "window.go", "go.mod")}
}

func init() {
	// Tree: a project's files, a folder opening with a click on its arrow.
	tree := func(label string) (*ui.Signal[string], ui.Element) {
		chosen := ui.NewSignal("mygo/ui/button.go")
		t := ui.Tree(collectionsProject(), func(n *collectionsNode) string { return n.path },
			func(n *collectionsNode) []*collectionsNode { return n.kids },
			func(n *collectionsNode, r ui.TreeRow) {
				ic := iconFile
				if n.kids != nil {
					ic = iconFolder
				}
				ui.Icon(ic).Style(icon16)
				ui.Text(path.Base(n.path)).Style(noWrap)
			}).Select(chosen).Expanded(ui.NewSet("mygo", "mygo/ui")).
			RowLabel(func(n *collectionsNode) string { return path.Base(n.path) }).Label(label).
			Style(framed.With(ui.Style{Height: 206}))
		return chosen, t.Element
	}
	demo("tree", func() {
		chosen, _ := tree("Files")
		status(func() string { return "Chose " + chosen.Get() })
	})
	// Outline: the project's files in a table's columns, the folders
	// opening with Option-click (Alt-click) all inside them too.
	demo("outline", func() {
		chosen := ui.NewSignal("mygo/ui/button.go")
		cols := []ui.TableColumn{{Title: "Name"}, {Title: "Kind", Width: 110}, {Title: "Items", Width: 70, Align: s.End}}
		ui.OutlineTable(collectionsProject(), func(n *collectionsNode) string { return n.path },
			func(n *collectionsNode) []*collectionsNode { return n.kids }, cols,
			func(n *collectionsNode, col int) {
				switch col {
				case 0:
					ic := iconFile
					if n.kids != nil {
						ic = iconFolder
					}
					ui.Icon(ic).Style(icon16)
					ui.Text(path.Base(n.path)).Style(noWrap)
				case 1:
					kind := "File"
					if n.kids != nil {
						kind = "Folder"
					}
					ui.Text(kind).Style(muted)
				case 2:
					if n.kids != nil {
						ui.Textf("%d", len(n.kids)).Style(muted)
					}
				}
			}).Select(chosen).Expanded(ui.NewSet("mygo", "mygo/ui")).
			RowLabel(func(n *collectionsNode) string { return path.Base(n.path) }).Label("Outline").
			Style(framed.With(ui.Style{Height: 240}))
		status(func() string {
			return "Chose " + chosen.Get() + ". Right and Left open and close the item chosen, with Option (Shift elsewhere) all inside it"
		})
	})
}

func init() {
	// Grid view: photos in as many columns as fit, chosen.
	type photo struct {
		name     string
		from, to s.Color
	}
	names := []string{
		"Beach", "Canyon", "Desert", "Forest", "Glacier", "Harbor", "Island", "Lagoon",
		"Meadow", "Mountains", "Northern Lights", "Orchard", "Prairie", "Rainforest", "Reef", "Savanna",
		"Sunrise", "Sunset", "Tundra", "Valley", "Vineyard", "Volcano", "Waterfall", "Wetlands",
	}
	palette := [][2]string{
		{"#fde68a", "#38bdf8"}, {"#fb923c", "#9a3412"}, {"#fcd34d", "#d97706"}, {"#4ade80", "#166534"},
		{"#e0f2fe", "#60a5fa"}, {"#93c5fd", "#1e3a8a"}, {"#5eead4", "#0f766e"}, {"#67e8f9", "#0e7490"},
		{"#bef264", "#4d7c0f"}, {"#c4b5fd", "#475569"}, {"#34d399", "#312e81"}, {"#fca5a5", "#65a30d"},
		{"#fde047", "#a3a3a3"}, {"#22c55e", "#064e3b"}, {"#f472b6", "#0891b2"}, {"#fdba74", "#a16207"},
		{"#fecaca", "#f59e0b"}, {"#f97316", "#7c3aed"}, {"#e2e8f0", "#64748b"}, {"#86efac", "#15803d"},
		{"#d8b4fe", "#7f1d1d"}, {"#ef4444", "#1c1917"}, {"#a5f3fc", "#0369a1"}, {"#a3e635", "#3f6212"},
	}
	photos := make([]photo, len(names))
	for i, n := range names {
		photos[i] = photo{n + ".jpg", s.Hex(palette[i][0]), s.Hex(palette[i][1])}
	}
	demo("grid-view", func() {
		chosen := ui.NewSet(photos[3].name)
		item := ui.NewSignal(photos[3].name)
		opened := ui.NewSignal("")
		shown := ui.NewSignalFunc(slices.Clone(photos), nil)
		ui.GridView(shown, func(p photo) string { return p.name }, func(p photo, _ ui.ListRow) {
			// The photo, a gradient of its colors.
			ui.Box().Style(photoStyle).Draw(func(pt *ui.Painter, r ui.Rect) {
				var path ui.Path
				roundRect(&path, ui.Rect{X: r.X + 6, Y: r.Y + 6, W: r.W - 12, H: r.H - 8}, 6)
				pt.FillPathGradient(&path, ui.LinearGradient{From: p.from, To: p.to, Angle: 135})
			})
			ui.Text(p.name).Style(photoName)
		}).CellSize(110, 104).Select(item).SelectMany(chosen).ItemLabel(func(p photo) string { return p.name }).
			OnActivate(func(p photo) { opened.Set(p.name) }).
			Reorder(func(items []int, to int) { shown.Set(ui.MoveItems(shown.Peek(), items, to)) }).Label("Photos").
			Style(framed.With(ui.Style{Height: 236, Gap: 4, Padding: s.Pad(4)}))
		status(func() string {
			if o := opened.Get(); o != "" {
				return "Opened " + o
			}
			return fmt.Sprintf("%d of %d chosen. The arrows move in both directions; drag photos to reorder them", chosen.Len(), len(photos))
		})
	})
}

var (
	photoStyle = ui.Style{Grow: 1, AlignSelf: s.Stretch}
	photoName  = ui.Style{NoWrap: true, FontSize: 12, AlignSelf: s.Center, Padding: s.Pad(0, 6, 4)}
)

// roundRect adds r with its corners rounded by radius to p.
func roundRect(p *ui.Path, r ui.Rect, radius float32) {
	const k = 1 - 0.5522847498
	x, y, w, h := r.X, r.Y, r.W, r.H
	p.MoveTo(x+radius, y).LineTo(x+w-radius, y).CubeTo(x+w-radius*k, y, x+w, y+radius*k, x+w, y+radius).
		LineTo(x+w, y+h-radius).CubeTo(x+w, y+h-radius*k, x+w-radius*k, y+h, x+w-radius, y+h).
		LineTo(x+radius, y+h).CubeTo(x+radius*k, y+h, x, y+h-radius*k, x, y+h-radius).
		LineTo(x, y+radius).CubeTo(x, y+radius*k, x+radius*k, y, x+radius, y).Close()
}
