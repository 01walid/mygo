# 表格

<!-- preview table 310 -->

`ui.Table` 把[列表](list.md)的虚拟化行放进列中，列上方是由 `ui.TableColumn` 组成的表头。只创建视口中的行；拖动表头的右边缘可以调整列宽，单击表头可以按该列排序。

```go
cols := []ui.TableColumn{
	{Title: "Name", Sortable: true, MinWidth: 140},
	{Title: "Kind", Width: 140, Sortable: true},
	{Title: "Size", Width: 90, Align: s.End, Sortable: true},
}

order := ui.NewSignal(ui.SortOrder{Column: "Name"})
chosen := ui.NewSignal(0)
sorted := ui.NewMemoFunc(func() []File {
	return sortFiles(files.Get(), order.Get())
}, nil)

ui.Table(sorted, func(f File) int { return f.ID }, cols, func(f File, col int) {
	switch col {
	case 0:
		ui.Text(f.Name).Style(ui.Style{NoWrap: true})
	case 1:
		ui.Text(f.Kind).Style(ui.Style{NoWrap: true})
	case 2:
		ui.Text(f.Size)
	}
}).Sort(order).Select(chosen).RowLabel(func(f File) string { return f.Name }).
	OnActivate(openFile).Label("Files")
```

`items` 是一个切片，或返回切片的信号、memo 或函数。`key` 为每个条目返回一个唯一的可比较键，`cell(item, col)` 构建该行第 `col` 列的内容。

## 列

每个 `ui.TableColumn` 设置：

- `Title`：表头文字；
- `ID`：写入 `ui.SortOrder.Column` 的标识（为空时取 `Title`）；
- `Width`：以 DIP 为单位的固定宽度，或为 `0`，与其他宽度为零的列分享剩余宽度；
- `MinWidth`：调整列宽或伸缩时以 DIP 为单位的最小宽度（调整过的列至少保持 `16` DIP 宽）；
- `Align`：单元格和表头的对齐方式：`s.Start`（默认值）、`s.Center` 或 `s.End`；
- `Sortable`：允许单击表头按该列排序。

拖动表头的右边缘会调整该列的宽度。它左侧的弹性列会锁定为当前宽度，使边缘跟随指针。

## 排序

把一个 `*ui.Signal[ui.SortOrder]` 传给 `Sort(order)`。单击 `Sortable` 列的表头，会把 `order` 设为该列的 `ID` 并升序排列（`Descending: false`）；再次单击则翻转 `Descending`。表头显示 `▲` 或 `▼`，并把排序状态报告给辅助技术。

表格按给定的顺序渲染条目：如上所示，在读取 `order` 的 `ui.NewMemoFunc` 中派生排序后的切片。由于行带有键，顺序变化时选择会跟随条目。

要按多列排序，把一个 `*ui.Signal[[]ui.SortOrder]` 传给 `SortBy(by)`，第一列在前。单击会只按该列排序，或把它反转；按住 Cmd 单击（Finder 的方式）或按住 Shift 单击（网页表格的方式）会把该列以升序添加到其他列之后，再次操作则反转它，第三次则移除它。多列排序时，表头为箭头编号。同时设置了 `Sort` 时，它保存其中的第一列。

```go
by := ui.NewSignalFunc([]ui.SortOrder{{Column: "Kind"}, {Column: "Name"}}, nil)
sorted := ui.NewMemoFunc(func() []File {
	out := slices.Clone(files.Get())
	slices.SortStableFunc(out, func(a, b File) int {
		for _, o := range by.Get() {
			if d := compareBy(a, b, o.Column); d != 0 {
				if o.Descending {
					return -d
				}
				return d
			}
		}
		return 0
	})
	return out
}, nil)

ui.Table(sorted, File.Key, cols, fileCell).SortBy(by)
```

对于你自己构建的表格，`Element.Sort(dir)` 告诉辅助技术某个列表头所在的列如何为行排序：`ui.SortAscending`、`ui.SortDescending`、`ui.SortOther` 或 `ui.SortNone`。

## 菜单

`HeaderMenu(fill)` 为表头提供上下文菜单，打开时由 `fill(m, col)` 填充；`CellMenu(fill)` 为单元格提供上下文菜单，由 `fill(m, item, col)` 填充。在可选择多行的表格中（`SelectMany`），右键单击未选中的行会单独选中它，让菜单作用于选中的行，与 Finder 一样；`MenuKeepsSelection()` 让选中的行保持不变。只选择一行时（`Select`），右键单击不选择任何行。

```go
ui.Table(files, File.Key, cols, fileCell).SelectMany(chosen).
	HeaderMenu(func(m *ui.Menu, col int) {
		m.Item("Hide " + cols[col].Title).OnClick(func() { hide(col) })
	}).
	CellMenu(func(m *ui.Menu, f File, col int) {
		m.Item("Move to Trash").OnClick(func() { trash(chosen.PeekKeys()) })
	})
```

## 行、选择和滚动

行默认高 `28` DIP。`RowHeight(h)` 设置另一个固定高度，或设为 `0`，按每行最高的单元格测量。

- `Select(sel)` 按键选择一行（`*ui.Signal[K]`）。
- `SelectMany(set)` 按键选择多行（`*ui.Set[K]`）。
- `OnActivate(fn)` 在双击或按 Enter 时运行 `fn(item)`。
- `RowLabel(fn)` 为行命名，用于键入查找和辅助技术。
- `table.Rows` 是底层的 `*ui.ListElement[T, K]`，用于 `ScrollTo`、`ScrollBy` 和 `Visible`。

## MyGo 1.0 尚未提供

1.0 之前的以下表格功能尚未进入 MyGo 1.0：单元格块选择（`CellSelect`、`CellsStyle`、`RowHeader`），拖动表头重新排列列，保存和恢复列布局（`Columns`），横向滚动，`Fixed`、`Frozen` 和 `VirtualColumns`，`HeaderCell`，`RoundRows`，以及吸顶的分区标题。在列中显示的大纲是 [`OutlineTable`](outline.md)。

## 辅助功能

辅助技术看到一个由 `Label` 命名的表格（`RoleTable`），其中有报告升序或降序排序状态的列表头（`RoleColumnHeader`），由 `RowLabel` 或其文本命名、带位置和数量的行（`RoleRow`），以及单元格（`RoleCell`）。
