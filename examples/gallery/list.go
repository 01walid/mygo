package main

import (
	"fmt"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// tableFile is a file of the table on the List page.
type tableFile struct {
	id         int
	name, kind string
	size       int
}

func tableFiles() []tableFile {
	var files []tableFile
	for i, name := range []string{"report.pdf", "photo.jpg", "notes.md", "budget.xlsx", "slides.key", "song.mp3", "archive.zip", "logo.svg"} {
		kind := map[string]string{"pdf": "PDF document", "jpg": "JPEG image", "md": "Markdown", "xlsx": "Spreadsheet", "key": "Presentation", "mp3": "MP3 audio", "zip": "ZIP archive", "svg": "SVG image"}[name[strings.LastIndexByte(name, '.')+1:]]
		files = append(files, tableFile{id: i, name: name, kind: kind, size: (i*37%11 + 1) * 173})
	}
	return files
}

// sortFiles returns files in order.
func sortFiles(files []tableFile, order ui.SortOrder) []tableFile {
	rows := slices.Clone(files)
	slices.SortStableFunc(rows, func(a, b tableFile) int {
		var d int
		switch order.Column {
		case "Name":
			d = strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
		case "Kind":
			d = strings.Compare(a.kind, b.kind)
		case "Size":
			d = a.size - b.size
		}
		if order.Descending {
			d = -d
		}
		return d
	})
	return rows
}

var (
	rowsBox  = ui.Style{Height: 420, BorderWidth: 1, BorderColor: ui.Palette.Border, Radius: 8, Padding: ui.Pad(4), Grow: 0}
	listRow  = ui.Style{Direction: ui.Horizontal, Height: 32, Padding: ui.Pad(0, 12), Gap: 10, Align: ui.Center, Grow: 1}
	small12  = ui.Style{Font: "monospace", FontSize: 12}
	twoCards = ui.Style{Direction: ui.Horizontal, Gap: 18, Align: ui.Stretch, Height: 260}
	treeCard = ui.Style{Width: 220}
	growCard = ui.Style{Grow: 1, MinWidth: ui.Px(0)}
	fillList = ui.Style{Grow: 1, Height: ui.Px(0)}
)

func (g *gallery) list(c *ui.Context) {
	filter := ui.NewSignal("")
	picked := ui.NewSignal(-1)
	rows := ui.NewMemoFunc(func() []int {
		f := filter.Get()
		var rows []int
		for i := range 10000 {
			if f == "" || strings.Contains(strconv.Itoa(i), f) {
				rows = append(rows, i)
			}
		}
		return rows
	}, slices.Equal)
	open := func(n int) { g.router.Push(fmt.Sprintf("/list/%d", n)) }
	ui.TextInput(c, filter).Placeholder("Filter 10,000 rows").Label("Filter")
	var list *ui.ListElement[int, int]
	ui.Row(c).Style(row.With(ui.Style{Gap: 12})).Children(func() {
		ui.Text(c, func() string {
			return fmt.Sprintf("%d rows; only those in view are made. Pick one with a click or the arrows, open it with a double click or Enter; right-click one for its menu.", len(rows.Get()))
		}).Style(muted.With(grow))
		ui.Button(c, "Show picked").Disabled(func() bool { return !slices.Contains(rows.Get(), picked.Get()) }).OnClick(func() {
			// The row may not be made: the list scrolls to it all the same.
			list.ScrollTo(slices.Index(rows.Peek(), picked.Peek()), ui.Center)
		})
	})
	// A row opens in a page of its own; back, the list is as it was.
	list = ui.List(c, rows, func(n int) int { return n }, func(c *ui.Context, n int, _ ui.ListRow) {
		ui.Row(c).Style(listRow).ContextMenu(func(m *ui.Menu) {
			m.Item("Open").OnClick(func() { open(n) })
			m.Item("Pick").OnClick(func() { picked.Set(n) })
			m.Item("Starred").Checked(g.starred.PeekHas(n)).OnClick(func() { g.starred.Toggle(n) })
			m.Separator()
			m.Item("Copy Square").OnClick(func() { mygo.Clipboard.WriteText(fmt.Sprint(n * n)) })
		}).Children(func() {
			ui.Text(c, func() string {
				if g.starred.Has(n) {
					return fmt.Sprintf("Row %d  ★", n)
				}
				return fmt.Sprintf("Row %d", n)
			}).Style(grow)
			ui.Textf(c, "%d²  =  %d", n, n*n).Style(small12)
		})
	}).RowHeight(32).Select(picked).RowLabel(func(n int) string { return fmt.Sprintf("Row %d", n) }).
		OnActivate(open).Label("Rows").Style(rowsBox)
	g.chatCard(c)
	ui.Row(c).Style(twoCards).Children(func() {
		card(c, "Tree", func() {
			type node struct {
				path string
				kids []node
			}
			roots := []node{
				{"ui", []node{{"ui/widgets.go", nil}, {"ui/text", []node{{"ui/text/layout.go", nil}}}}},
				{"go.mod", nil},
			}
			leaf := ui.NewSignal("")
			ui.Tree(c, roots, func(n node) string { return n.path }, func(n node) []node { return n.kids },
				func(c *ui.Context, n node, _ ui.TreeRow) {
					ui.Text(c, n.path[strings.LastIndexByte(n.path, '/')+1:]).Style(noWrap)
				}).Select(leaf).Expanded(ui.NewSet("ui")).Label("Files").Style(fillList)
		}).Style(treeCard)
		card(c, "Table", func() {
			cols := []ui.TableColumn{{Title: "Name", Sortable: true}, {Title: "Kind", Width: 120, Sortable: true}, {Title: "Size", Width: 90, Align: ui.End, Sortable: true}}
			files := tableFiles()
			order := ui.NewSignal(ui.SortOrder{Column: "Name"})
			chosen := ui.NewSet[int]()
			sorted := ui.NewMemoFunc(func() []tableFile { return sortFiles(files, order.Get()) }, nil)
			ui.Table(c, sorted, func(f tableFile) int { return f.id }, cols, func(c *ui.Context, f tableFile, col int) {
				switch col {
				case 0:
					ui.Text(c, f.name).Style(noWrap)
				case 1:
					ui.Text(c, f.kind).Style(noWrap)
				case 2:
					ui.Textf(c, "%d KB", f.size)
				}
			}).Sort(order).SelectMany(chosen).RowLabel(func(f tableFile) string { return f.name }).
				OnActivate(func(f tableFile) { c.Toast("Opened " + f.name) }).Label("Files").Style(fillList)
			cmd := "Ctrl"
			if runtime.GOOS == "darwin" {
				cmd = "Cmd"
			}
			ui.Text(c, func() string {
				return fmt.Sprintf("%d chosen. Shift-click or %s-click to choose several; type a name to go to it. Click a header to sort, and drag its edge to resize it.", chosen.Len(), cmd)
			}).Style(small)
		}).Style(growCard)
	})
	card(c, "Outline", func() {
		// 100 folders of 100 files, made only as they show.
		type item struct {
			name   string
			folder bool
		}
		var roots []item
		for i := range 100 {
			roots = append(roots, item{fmt.Sprintf("Folder %03d", i+1), true})
		}
		children := func(it item) []item {
			if !it.folder {
				return nil
			}
			kids := make([]item, 100)
			for i := range kids {
				kids[i] = item{fmt.Sprintf("%s/File %03d", it.name, i+1), false}
			}
			return kids
		}
		ui.Tree(c, roots, func(it item) string { return it.name }, children, func(c *ui.Context, it item, _ ui.TreeRow) {
			ui.Text(c, it.name[strings.LastIndexByte(it.name, '/')+1:]).Style(noWrap.With(grow))
			if it.folder {
				ui.Text(c, "Folder").Style(small)
			} else {
				ui.Text(c, "Document").Style(small)
			}
		}).RowHeight(28).Select(ui.NewSignal("")).Label("Outline").Style(fillList)
		ui.Text(c, "10,100 items, made only as they show. Right and Left open and close the item chosen.").Style(small)
		notYet(c, "outlines in a table's columns (OutlineTable)")
	}).Style(ui.Style{Height: 340})
	card(c, "Grid view", func() {
		// 10,000 swatches, as many columns as fit, several chosen by their
		// numbers.
		swatches := make([]int, 10000)
		for i := range swatches {
			swatches[i] = i
		}
		chosen := ui.NewSet[int]()
		ui.GridView(c, swatches, func(n int) int { return n }, func(c *ui.Context, n int, _ ui.ListRow) {
			ui.Box(c).Style(ui.Style{Grow: 1, AlignSelf: ui.Stretch, Radius: 6, Background: hsl(float64(n%36)*10, 0.6, 0.65)})
			ui.Textf(c, "%d", n).Style(ui.Style{FontSize: 12, AlignSelf: ui.Center, Padding: ui.Pad(4, 0)})
		}).CellSize(96, 96).SelectMany(chosen).ItemLabel(func(n int) string { return fmt.Sprintf("Swatch %d", n) }).
			Label("Swatches").Style(ui.Style{Grow: 1, Height: ui.Px(0), Gap: 6, Padding: ui.Pad(6)})
		ui.Text(c, func() string {
			return fmt.Sprintf("%d chosen of 10,000, made only as they show. The arrows move in both directions; Shift and Cmd choose several.", chosen.Len())
		}).Style(small)
		notYet(c, "reordering by dragging")
	}).Style(ui.Style{Height: 380})
}

// chatItem is a row of the chat: a day's header, or a message.
type chatItem struct {
	header bool
	day    int
	msg    message
}

func (it chatItem) key() string {
	if it.header {
		return fmt.Sprint("day ", it.day)
	}
	return fmt.Sprint(it.msg.id)
}

var (
	chatBox   = ui.Style{Height: 380, BorderWidth: 1, BorderColor: ui.Palette.Border, Radius: 8, Padding: ui.Pad(4, 0)}
	dayRow    = ui.Style{Direction: ui.Horizontal, Justify: ui.JustifyCenter, Padding: ui.Pad(6, 0), Grow: 1}
	dayPill   = ui.Style{FontSize: 12, FontWeight: ui.Bold, Padding: ui.Pad(3, 10), Radius: 999, Background: ui.Palette.Surface, BorderWidth: 1, BorderColor: ui.Palette.Border}
	msgRow    = ui.Style{Direction: ui.Horizontal, Padding: ui.Pad(3, 12), Grow: 1}
	mineRow   = msgRow.With(ui.Style{Justify: ui.JustifyEnd})
	bubble    = ui.Style{MaxWidth: ui.Percent(72), Padding: ui.Pad(7, 12), Radius: 14, Background: ui.Palette.Surface}
	mine      = bubble.With(ui.Style{Background: ui.Palette.Accent, TextColor: ui.Palette.AccentText})
	chatInput = ui.Style{Grow: 1}
	chatRows  = ui.Style{Padding: ui.Pad(0), Background: ui.Transparent, Hover: &ui.Style{Background: ui.Transparent}}
)

// chatCard shows a chat: messages of every height, which the list
// measures as they show, a header before each day, and older messages
// loading above.
func (g *gallery) chatCard(c *ui.Context) {
	var start []message
	for id := range 200 {
		start = append(start, makeMessage(id))
	}
	messages := ui.NewSignalFunc(start, nil)
	draft := ui.NewSignal("")
	items := ui.NewMemoFunc(func() []chatItem {
		ms := messages.Get()
		var items []chatItem
		for i, m := range ms {
			if i == 0 || m.day() != ms[i-1].day() {
				items = append(items, chatItem{header: true, day: m.day()})
			}
			items = append(items, chatItem{day: m.day(), msg: m})
		}
		return items
	}, nil)
	card(c, "Chat", func() {
		var list *ui.ListElement[chatItem, string]
		send := func() {
			text := strings.TrimSpace(draft.Peek())
			if text == "" {
				return
			}
			ms := messages.Peek()
			messages.Set(append(slices.Clone(ms), message{id: ms[len(ms)-1].id + 1, text: text, mine: true}))
			draft.Set("")
			list.ScrollTo(len(items.Peek())-1, ui.End)
		}
		ui.Row(c).Style(row).Children(func() {
			ui.Text(c, func() string {
				return fmt.Sprintf("%d messages of every height; older ones load above without moving those in view.", len(messages.Get()))
			}).Style(muted.With(grow))
			ui.Button(c, "Load older").OnClick(func() {
				ms := messages.Peek()
				older := make([]message, 0, 24+len(ms))
				for id := ms[0].id - 24; id < ms[0].id; id++ {
					older = append(older, makeMessage(id))
				}
				messages.Set(append(older, ms...))
			})
			ui.Button(c, "Jump to latest").OnClick(func() { list.ScrollTo(len(items.Peek())-1, ui.End) })
		})
		list = ui.List(c, items, chatItem.key, func(c *ui.Context, it chatItem, _ ui.ListRow) {
			if it.header {
				label := "Today"
				if it.day < 0 {
					label = time.Now().AddDate(0, 0, it.day).Format("Monday, January 2")
				}
				ui.Row(c).Style(dayRow).Children(func() { ui.Text(c, label).Style(dayPill) })
				return
			}
			m := it.msg
			if m.mine {
				ui.Row(c).Style(mineRow).Children(func() { ui.Text(c, m.text).Style(mine) })
			} else {
				ui.Row(c).Style(msgRow).Children(func() { ui.Text(c, m.text).Style(bubble) })
			}
		}).EstimatedRowHeight(40).RowStyle(chatRows).Label("Messages").Style(chatBox)
		// The chat opens at its latest message.
		list.ScrollTo(len(items.Peek())-1, ui.End)
		ui.Row(c).Style(row).Children(func() {
			ui.TextInput(c, draft).Placeholder("Message").OnSubmit(send).Label("Message").Style(chatInput)
			ui.Button(c, "Send").Disabled(func() bool { return strings.TrimSpace(draft.Get()) == "" }).OnClick(send)
		})
		notYet(c, "following the end as messages come, and the day's header pinned at the top (sticky headers)")
	})
}
