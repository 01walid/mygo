# 进度条

<!-- preview progress 180 -->

`ui.ProgressBar` 创建一个进度条，按 0 到 1 之间的值填充。值可以是 `float64`，也可以是给出它的信号、memo 或函数；进度条会跟随它变化，只重绘自身：

```go
done := ui.NewSignal(2)
const total = 5
ui.ProgressBar(func() float64 {
	return float64(done.Get()) / float64(total)
}).Label("Uploading")
```

小于 0 或为 `NaN` 的值绘制为空，大于 1 的值绘制为满。进度条会横向铺满所在的列，最小宽度为 40 DIP；在行中要在 `Style` 里给它设置 `Width`。

它用主题的 `Accent` 颜色填充，轨道颜色为 `s.Palette.Border`。用 `Style` 可以修改轨道颜色、高度或圆角半径：

```go
ui.ProgressBar(progress).Style(ui.Style{
	Height:     8,
	Radius:     4,
	Background: s.Palette.Surface,
}).Label("Syncing")
```

1.0 还没有用于未知时长任务的不确定进度条。要显示磁盘使用量这类不表示进度的数值，用[量度计](meter.md)。

## 辅助功能

辅助技术会将其识别为一个从 0 到 1 的进度指示器，名称由 `Label` 指定。
