# 滚动视图

<!-- preview scroll 280 -->

`ui.ScrollView` 创建一个纵向滚动其子元素的容器（它的基础样式为 `ui.Style{Overflow: s.Scroll, Grow: 1}`，角色为 `ui.RoleScroll`）：

```go
ui.ScrollView().Style(ui.Style{Padding: s.Pad(16), Gap: 12}).Children(func() {
	ui.For(posts, func(p Post) int { return p.ID }, func(p Post) {
		post(p)
	})
})
```

要横向滚动或双向滚动，在 `ui.Row`、`ui.Column` 或 `ui.Box` 上设置 `Overflow: s.ScrollX` 或 `Overflow: s.ScrollBoth`：

```go
ui.Row().Style(ui.Style{Overflow: s.ScrollX, Gap: 12, Padding: s.Pad(16)}).Children(func() {
	ui.For(cards, func(c Card) int { return c.ID }, func(c Card) {
		cardView(c)
	})
})

ui.Box().Style(ui.Style{Width: s.Fill, Height: s.Fill, Overflow: s.ScrollBoth}).Children(canvasContent)
```

滚动容器响应鼠标滚轮（每格 40 DIP；按住 Shift 横向滚动）、触控板（精确的 DIP 增量）和触摸屏（锁定轴向的平移、甩动减速，以及 iOS 上的越界回弹和 Android 上的越界退让）。滚动期间按整设备像素移动的未变化子元素会平移并重放已绘制的操作，而不重新绘制。

给滚动容器一个有界的尺寸，或设置 `Grow: 1`（`ui.ScrollView` 的默认值）。对于很长的行或条目集合，使用虚拟化的[列表](list.md)、[表格](table.md)、[树](tree.md)或[网格视图](grid-view.md)，它们只为视口中的条目创建元素。

## 滚动到可见

移动键盘焦点时，外层的滚动容器会自动滚动以显示获得焦点的元素（获得焦点的 `TextInput` 或 `TextInputClient` 会显示其光标）。

要在处理器或 effect 中把某个元素或它的一个子矩形滚动到可见，调用 `Element.Reveal(r)`：

```go
var match ui.Element
ui.Text(line).Ref(&match)

// Scroll ancestor scroll containers just enough to show match's box:
b := match.Bounds()
match.Reveal(ui.Rect{W: b.W, H: b.H})
```

`r` 相对于元素的盒子，因此很高的控件（如代码编辑器或文稿视图）可以让某一行或光标矩形可见。虚拟化列表还提供 `ListElement.ScrollTo`、`ListElement.ScrollBy` 和 `ListElement.Reveal`。

`Element.ScrollIntoView` 滚动元素周围的容器，在其姿态显示它的位置上让它可见，按 `Align` 对齐（`s.Start` 位于容器顶部，`s.Center` 位于中间，`s.End` 位于底部，或滚动最少距离以完整显示它），给定 `Animation` 时平滑滚动：

```go
row.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, Animation: &ui.Smooth})
```

## 用代码滚动

`Element.ScrollTo(x, y)` 把滚动容器滚动到其内容中的 `(x, y)`：立即滚动，或在给定动画时平滑滚动，期间的帧只做绘制。滚轮、手指或另一次 `ScrollTo` 会接管进行中的滚动；桌面要求减少动效时，立即滚动：

```go
var feed ui.Element
ui.ScrollView().Ref(&feed).Children(posts)

ui.Button("Back to top").OnClick(func() { feed.ScrollTo(0, 0, ui.Smooth) })
```

`Element.InView` 跟随元素是否显示在周围的容器中，用来在它接近时加载它要显示的内容，或在它滚动进入视口时让它入场（见[动效](motion.md#in-view-and-scrolling)）。

## 下拉刷新

在触摸屏上，`Element.PullToRefresh` 为纵向滚动容器添加下拉刷新：

```go
refreshing := ui.NewSignal(false)
c := ui.Current()

ui.ScrollView().PullToRefresh(refreshing, func() {
	go func() {
		got := fetchFeed()
		c.Post(func() {
			items.Set(got)
			refreshing.Set(false)
		})
	}()
}).Children(feed)
```

下拉越过顶部时，`refreshing` 被设为 true，显示旋转的指示器并运行回调；把 `refreshing` 设回 false 会收起指示器。

## 自定义滚动处理

自己滚动内容的元素，如终端、代码编辑器或可平移的图表，可以用 `Element.OnScroll` 在外层滚动容器之前截获滚轮和触控板输入：

```go
ui.Box().Style(ui.Style{Grow: 1}).OnScroll(func(ev ui.ScrollEvent) bool {
	dx, dy := ev.Distance() // DIPs (converts wheel lines using 40 DIPs/line)
	pan(dx, dy)
	return true // consumed; return false to pass to ancestor scroll containers
})
```

`ui.ScrollEvent` 带有 `X`、`Y`（相对于元素的指针坐标）、`DX`、`DY`、`Precise`、`Momentum` 和 `Mods`。

对于放在 `ScrollView` 中的自定义虚拟化控件（如全高的编辑器），`Element.Placer` 与 `Element.Shown()` 配合使用，可在外层滚动视图移动时只重新放置可见的部分。

## 滚动条

内容溢出滚动容器时，MyGo 用 `Theme.Scrollbar`（`s.Palette.Scrollbar`）绘制一个 6 DIP 宽、距边缘 2 DIP 的圆角滑块。在触摸屏上，滚动指示器在滚动时出现，空闲时淡出。

## 辅助功能

`ui.ScrollView` 的角色是 `ui.RoleScroll`；辅助技术看到一个滚动区域，并能把其中的元素滚动到可见。

## 1.0 尚未提供

- 外部的 `ScrollState` / `TrackScroll`，以及虚拟化列表的动画滚动。
- `Sticky` 元素和 `ScrollSnap` / `SnapAlign`。
- `ScrollbarStyle`、`ScrollbarInsets`、`Scrollbars(bool)`、`ScrollbarAxes`、`KeepScrollbars`，以及 `ui.Scrollbar` / `Painter.Scrollbar` 辅助函数。
