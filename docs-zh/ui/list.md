# 列表

<!-- preview list 290 -->

`ui.List` 显示任意长度集合的行：它只构建视图中的行，以及两端之外的少数几行，因此数百万行的列表与一百行的列表开销相当。

```go
chosen := ui.NewSignal(0)

ui.List(files, func(f File) int { return f.ID }, func(f File, r ui.ListRow) {
	ui.Text(f.Name).Style(ui.Style{NoWrap: true, Grow: 1})
	ui.Text(f.Size).Style(ui.Style{FontSize: 12, TextColor: s.Palette.TextMuted})
}).Select(chosen).RowLabel(func(f File) string { return f.Name }).
	OnActivate(openFile).Label("Files")
```

`items` 是一个切片，或者是列表跟随的 `*ui.Signal[[]T]`、`*ui.Memo[[]T]` 或 `func() []T`。`key` 为每个条目返回唯一的可比较键，`row` 在一行显示期间只构建一次它的内容。条目变化时，键仍然存在的行会被保留；键对应的条目发生了变化的行会重新构建（与 [`ui.For`](views.md#structure-that-changes) 一样）。条目中独立变化的字段，要放在各自的信号中。

每一行都会接收一个 `ui.ListRow`，其中有：

- `r.Index()`：条目当前的索引（读取它的绑定会在上方条目增减时跟随它）；
- `r.Selected()`：该行是否被选中（读取它的绑定只跟随这一行）；
- `r.Element()`：该行的元素，用于附加 `ContextMenu` 等处理器或 `Label`。

## 尺寸和布局

列表会增长以填满父元素留下的空间（默认 `Grow: 1`），并垂直滚动。给它一个限制高度的父元素（或在 `Style` 中设置 `Height`），不要放在 `ScrollView` 中，那里它会展开到所有行，最多 4,096 行。

- `RowHeight(h)` 让每行的高度固定为 `h` DIP，跳过测量，是数百万行列表最省的选择。
- `EstimatedRowHeight(h)` 在测量到一些行之前，提示未测量的可变高度行的高度。
- `Overscan(n)` 设置视图两端之外保留构建的行数（默认为 `2`）。
- `RowStyle(st)` 把一个 `ui.Style` 合并到列表的默认行样式之上。在列表显示之前设置它；选中的行会在其上再合并选择样式。

没有条目时要显示空状态，用 `ui.Show` 切换：

```go
ui.Show(func() bool { return len(results.Get()) == 0 }, func() {
	ui.Text("No results").Style(ui.Style{TextColor: s.Palette.TextMuted, Padding: s.Pad(12)})
}, func() {
	ui.List(results, func(r Result) int { return r.ID }, func(r Result, _ ui.ListRow) {
		ui.Text(r.Title)
	})
})
```

## 选择和键盘

列表是 Tab 的一站。

- `Select(sel)` 允许通过单击，或在具有焦点时按 Up、Down、Home 和 End（macOS 以外还有 Page Up 和 Page Down，在 macOS 上它们只滚动）选择一行。`sel` 是保存所选键的 `*ui.Signal[K]`；设置一个没有条目对应的键，则不选择任何行。
- `SelectMany(set)` 允许用户选择多行，按键存入 `*ui.Set[K]`（由 `ui.NewSet` 创建）。单击选择一行，Cmd 单击（Linux 和 Windows 上为 Ctrl 单击）切换一行，Shift 单击或 Shift 加方向键扩展选择，Cmd+A 选择全部。在 Linux 和 Windows 上，Ctrl 加方向键移动而不选择，Ctrl+Space 切换所在的行。同时设置了 `Select` 时，`sel` 保存锚点/前导键。
- `OnActivate(fn)` 在双击或对选中行按 Enter 时运行 `fn(item)`。
- `RowLabel(fn)` 为辅助技术命名条目，并在列表具有焦点时启用键入选择。
- `DragSelect()` 配合 `SelectMany`，让在行上拖动来选择它们：从按下的行到指针下的行，再加上开始时按住 Cmd（Linux 和 Windows 上为 Ctrl）的情况下已选中的行。拖动停在列表顶部或底部附近，或越过它们时，列表会滚动。`list.DragSelecting()` 报告是否正在拖动选择，以便把跟随选择的工作推迟到拖动结束。
- 可以选择多行、而被右键单击的行不在已选中的行中时，右键单击打开该行的上下文菜单（`r.Element().ContextMenu`）会单独选中这一行，让菜单作用于选中的行；`MenuKeepsSelection()` 让选择保持原样。只能选择一行时（只有 `Select`），右键单击不选择任何行。

按 ID 选择并删除文件：

```go
files := ui.NewSignalFunc(initialFiles, nil)
chosen := ui.NewSet[int]()

ui.List(files, func(f File) int { return f.ID }, func(f File, _ ui.ListRow) {
	ui.Text(f.Name).Style(ui.Style{NoWrap: true})
}).SelectMany(chosen).RowLabel(func(f File) string { return f.Name }).Label("Files")

ui.Button(func() string { return fmt.Sprintf("Delete %d", chosen.Len()) }).
	Disabled(func() bool { return chosen.Len() == 0 }).
	OnClick(func() {
		files.Set(slices.DeleteFunc(slices.Clone(files.Peek()), func(f File) bool {
			return chosen.PeekHas(f.ID)
		}))
		chosen.Clear()
	})
```

列表具有键盘焦点时，选中的行以 `s.Palette.Accent` 和 `s.Palette.AccentText` 显示，否则以 `s.Palette.SurfacePressed` 显示。

## 滚动

`ui.List` 返回 `*ui.ListElement[T, K]`。把它保存在变量中，以便滚动或查看视图中有什么：

- `list.ScrollTo(i, align)` 滚动到第 `i` 行，将其置于 `s.Start`（顶部）、`s.Center`（中间）、`s.End`（底部），或 `0`（滚动最少、刚好完整显示它）。
- `list.Reveal(i, y, h)` 以最少的滚动显示第 `i` 行内的 `[y, y+h]` 区间（例如很高的行中的光标）。
- `list.ScrollBy(dy)` 滚动 `dy` DIP（正值向下），并报告列表是否移动了。
- `list.Visible()` 返回 `(first, last)`，即上一帧显示的行的半开区间 `[first, last)`。

## 跟随末尾

`FollowEnd()` 让列表从末尾开始显示；列表显示着末尾时，有行到来或变高，末尾都保持在视图中，就像聊天或日志那样。滚离末尾会停止跟随，滚回末尾则再次跟随。`FollowAnimation(a)` 让列表在行到来时按 `a`（`ui.Smooth`、弹簧或曲线）滑向末尾，而不是直接跳过去：正在进行的滑动在更多内容到来时从当前位置继续，用户滚动会停止它，上方加载的行（较早的消息）既不会移动视图中的行，也不会引发滑动。桌面要求减少动效时，直接显示末尾。

- `list.AtEnd()` 报告列表在上一帧是否显示了末尾；读取它的绑定会跟随它。
- `list.ScrollToEnd()` 滚动到末尾，设置了 `FollowEnd` 的列表随之再次跟随。

```go
var list *ui.ListElement[Message, int]
list = ui.List(messages, func(m Message) int { return m.ID }, messageRow).
	FollowEnd().FollowAnimation(ui.Smooth)

ui.Button("Jump to latest").Disabled(list.AtEnd).OnClick(list.ScrollToEnd)
```

## 分区标题

`Header(fn)` 指明哪些条目是分区的标题：位于列表顶部的分区标题会停留在那里，同时该分区的行从它下方滚过，直到下一个标题把它推走，就像聊天中的日期或联系人中的字母。给标题行设置背景，因为它们会绘制在下方的行之上。标题不能被选中：单击会穿过它们，按键会越过它们。

```go
ui.List(items, Item.Key, itemRow).
	Header(func(it Item) bool { return it.IsDay })
```

## 移动行

`MoveAnimation(a)` 让视图中的行在条目变化时滑到新位置，而不是直接跳过去：一行因上方的行出现、消失或移动而改变了位置时，会从原来显示的地方开始移动。滚动没有动画。

`Reorder(move)` 让用户把行拖到别处：被拖动的行属于已选中的行时，拖动所有选中的行，否则只拖动这一行。一条线显示它们将放到哪里，拖动多行时有一个徽标显示行数；指针靠近列表顶部或底部时，列表会滚动。`move` 得到这些行的索引（按顺序）以及它们将插到其前面的那一行的索引（放到末尾时为条目数）；`ui.MoveItems` 按此移动条目。设置了 `SelectMany` 时，在多个已选中行中的一行上按下，松开时才会单独选中它，这样拖动时它们仍保持选中：

```go
ui.List(tasks, Task.Key, taskRow).
	SelectMany(chosen).
	MoveAnimation(ui.Snappy).
	Reorder(func(rows []int, to int) {
		tasks.Set(ui.MoveItems(tasks.Peek(), rows, to))
	})
```

## MyGo 1.0 尚未提供

以下 1.0 之前的列表功能在 MyGo 1.0 中尚未提供：行的水平滚动（`RowWidth`、`ScrollWith`）、把行拖出（`DragRows`、`DragLabel`）、滚动到末尾的回调（`EndReached`、`NearEnd`），以及自定义选择颜色（`SelectionColor`）。

## 辅助功能

辅助技术看到一个由 `Label` 命名的列表（`RoleList`），其中的列表项（`RoleListItem`）由 `RowLabel` 或其文本命名，尽管只构建了可见的行，每一项仍会报告自己的位置和总数（`posInSet`、`setSize`）。设置了 `SelectMany` 时，列表报告可多选状态。

按列排列的行见[表格](table.md)；树见[树](tree.md)。
