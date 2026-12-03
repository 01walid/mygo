# 布局

元素用 flexbox 以设备无关像素（DIP）布局它们的子元素。布局属性是 `ui.Style` 的字段，值的类型来自 `style` 包（导入为 `s`）：

```go
ui.Row().Style(ui.Style{Gap: 8, Padding: s.Pad(12)}).Children(func() {
	ui.Icon(folder)
	ui.Text("Documents").Style(ui.Style{Grow: 1})
	ui.Text("12 items").Style(ui.Style{TextColor: s.Palette.TextMuted})
})
```

## 容器

- `ui.Column()` 把子元素从上到下堆叠，并在宽度方向拉伸它们（`Direction: s.Vertical`、`Align: s.Stretch`）。`ui.Box()` 也是一列。
- `ui.Row()` 把子元素并排放置，并在垂直方向居中（`Direction: s.Horizontal`、`Align: s.Center`）。
- `ui.Spacer()` 沿父元素的方向占据空闲空间（`Grow: 1`），把兄弟元素推开。
- `ui.Divider()` 横跨父元素的方向绘制一条 1 DIP 的线。
- `ui.ScrollView()` 垂直滚动它的子元素（`Overflow: s.Scroll`、`Grow: 1`）。对于很长的集合，[`List`](list.md)、[`Table`](table.md)、[`Tree`](tree.md) 和 [`GridView`](grid-view.md) 只挂载视图中的行。

任何元素都可以在它的 `ui.Style` 中设置 `Direction: s.Horizontal` 或 `Direction: s.Vertical`。

## 尺寸

尺寸字段（`Width`、`Height`、`MinWidth`、`MaxWidth`、`MinHeight`、`MaxHeight`）接收 `s.Length`：

- 正数表示 DIP：`Width: 240`。
- `s.Px(0)` 显式设置为 0 DIP（因为零值 `0` 表示“未设置”，这样 `Style.With` 才能合并样式）。
- `s.Percent(p)` 取父元素内容盒子（有界时）的百分比。
- `s.Fill` 取父元素内容盒子的 100%。
- `s.Auto` 按元素的内容确定尺寸（默认值）。

```go
var card = ui.Style{
	Width:    s.Fill,
	MaxWidth: 540,
	MinWidth: s.Px(0), // allows shrinking inside a flex row
}
```

- `Grow`（`float32`）让元素沿父元素的方向分得一份剩余空间，类似 CSS 的 `flex-grow`。
- `NoShrink: true` 防止元素在空间不足时缩到比自身尺寸更小（类似 `flex-shrink: 0`）。

边框和内边距包含在元素的 `Width` 和 `Height` 之内（`box-sizing: border-box`）。

## 间距

- `Padding`（`s.Edges`）设置元素边框以内、子元素周围的空间，用 `s.Pad` 构建：一个值表示四边相同（`s.Pad(12)`），两个值表示垂直和水平（`s.Pad(8, 16)`），四个值表示上、右、下、左（`s.Pad(8, 12, 8, 16)`）。`s.Pad(0)` 显式清除内边距。
- `Gap`（`float32`）设置子元素沿容器方向的间距、换行容器各行之间的间距，以及[网格](grid.md)的列和行之间的间距。`GapX` 和 `GapY` 分别在水平和垂直方向上覆盖它：行的 `GapX` 位于子元素之间，`GapY` 位于各行之间。

## 换行

`Wrap: true` 在子元素沿方向放不下时把它们换到更多行上，就像标签和小块那样。每行与其中最高的子元素一样高，子元素（`Grow`）在自己所在行的剩余空间中增长，`AlignContent` 在交叉方向上放置各行：`s.Start`（默认值）、`s.Center`、`s.End`、`s.Stretch`（各行分享剩余空间）或各种间隔方式。[标记字段](token-field.md)的小块就是这样换行的。

```go
var tags = ui.Style{Direction: s.Horizontal, Wrap: true, GapX: 6, GapY: 4}

ui.Row().Style(tags).Children(func() {
	ui.For(app.tags, func(t string) string { return t }, func(t string) {
		ui.Badge(t)
	})
})
```

## 对齐

一种对齐类型 `s.Align` 同时用于 `Align`、`Justify` 和 `AlignSelf`：

- **`Justify`** 沿容器的方向放置子元素：`s.Start`（默认值）、`s.Center`、`s.End`、`s.SpaceBetween`、`s.SpaceAround` 和 `s.SpaceEvenly`。
- **`Align`** 在容器方向的交叉方向上放置子元素：`s.Stretch`（列的默认值）、`s.Start`、`s.Center`（行的默认值）和 `s.End`。
- **`AlignSelf`** 为单个子元素覆盖父元素的 `Align`。

```go
ui.Column().Style(ui.Style{
	Width:   s.Fill,
	Height:  s.Fill,
	Align:   s.Center,
	Justify: s.Center,
	Gap:     12,
}).Children(func() {
	ui.Text("Welcome")
	ui.PrimaryButton("Continue").OnClick(next)
})
```

## 定位

`Position: s.Absolute` 让元素脱离父元素的流，按 `Top`、`Right`、`Bottom` 和 `Left`（`s.Length`，从父元素的边缘量起）放置：

```go
ui.Box().Style(ui.Style{Width: 44, Height: 44, Align: s.Center, Justify: s.Center}).Children(func() {
	ui.Icon(bell).Style(ui.Style{FontSize: 24})
	ui.Badge("3").Style(ui.Style{Position: s.Absolute, Top: s.Px(0), Right: s.Px(0)})
})
```

兄弟元素按创建的顺序绘制，重叠处由后创建的先接收指针。

## 溢出和可见性

- **`Overflow`** 控制超出盒子的子元素：`s.Visible`（默认值）、`s.Clip`（裁剪到盒子的圆角）、`s.Scroll`（垂直滚动）、`s.ScrollX`（水平滚动）和 `s.ScrollBoth`。
- **`Element.Hidden(v)`** 在 `v`（`bool`、信号、记忆值或函数）为 true 时隐藏元素及其子元素：它不占空间、不绘制、不接收输入，并对辅助技术隐藏，同时保留它的状态、滚动位置和信号，供再次显示时使用。相比之下，`ui.Show` 每次条件翻转时都会挂载和销毁其分支的元素。

```go
ui.Column().Hidden(func() bool { return !showDetails.Get() }).Children(func() {
	ui.TextArea(notes)
})
```

要实时查看布局盒子、内边距和间距，打开[检查器](inspector.md#显示布局)并切换容器的布局叠加层。要为尺寸或位置的变化添加动画，见[动效](motion.md)。

## 网格

`Columns` 和 `Rows` 像 CSS grid 一样把子元素排成网格，轨道可以是 DIP、剩余空间的份额或内容：见[网格](grid.md)。

```go
var cards = ui.Style{Columns: s.Repeat(3, s.Fr(1)), Gap: 12}
```

## 1.0 尚未提供

`Margin` 和自动外边距、`WrapReverse`、`Reverse` 方向、`Baseline` 对齐、`AspectRatio`、`Sticky` 定位、`Attach`、`ZIndex`、`Dividers`、`Invisible`、`Debug` 轮廓，以及从右到左的逻辑边缘在 1.0 中尚未提供。
