# 图像

<!-- preview image 240 -->

`ui.Image` 显示一个 `*ui.Bitmap`，或按自身颜色显示一个 `*ui.SVG`；默认按其 DIP 尺寸显示，`Style` 给出别的尺寸时缩放以适应。

```go
//go:embed logo.png
var logoPNG []byte

var logo, _ = ui.DecodeBitmap(logoPNG)

ui.Image(logo).Fit(ui.Contain).Style(ui.Style{Width: 64, Height: 64})
```

## 位图

`ui.NewBitmap` 从 `image.Image` 创建位图，`ui.DecodeBitmap` 解码 PNG、JPEG 或 GIF（取第一帧）。位图只需在视图之外创建一次：转换图像有开销，而且只要你还在使用位图，MyGo 就会把它保留在 GPU 上。`Size` 返回它的像素尺寸。

`Update` 在位图中显示另一幅图片，用于像视频那样变化的位图。尺寸相同时，它复用位图的纹理，并在下一帧重绘每个显示它的 `Image`，不运行绑定，也不重新布局。由 `image.NewRGBA` 创建的 `*image.RGBA` 会被直接采用而不复制：在下一次 `Update` 之前不要改动它的像素。在主线程上调用 `Update`；在 goroutine 中，通过 `Context.Post`（或 `Window.Update`）投递它：

```go
c := ui.Current()
go func() {
	for frame := range frames { // *image.RGBA, a new one each time
		c.Post(func() { bitmap.Update(frame) })
	}
}()
```

`ui.Video` 提前播放视频的帧，开箱即支持动画 GIF（`ui.NewGIFDecoder`）和动画 PNG（`ui.NewAPNGDecoder`），视频文件和流则通过 `ui/video` 播放。

位图显示得比其像素大时，默认会平滑混合相邻像素；`Pixelated` 则把每个像素绘制为清晰的色块，就像绘制像素画和游戏精灵那样：

```go
tiles, err := ui.DecodeBitmap(tilesPNG)
if err != nil {
	log.Fatal(err)
}
tiles.Pixelated()
ui.Image(tiles).Style(ui.Style{Width: 64, Height: 64}) // 16×16 pixels, each 4×4
```

## 适应

`Fit` 指定图像如何填充它的元素：`ui.Contain`（默认值）保持宽高比放入其中，`ui.Cover` 覆盖整个盒子并裁掉多余部分，`ui.FillBox` 拉伸填满，`ui.ScaleDown` 按自身尺寸显示、放不下时才缩小，`ui.NaturalSize` 按自身尺寸居中显示并裁剪。要让图像带圆角，把它放进一个裁剪的盒子：

```go
ui.Box().Style(ui.Style{Width: 200, Height: 130, Radius: 8, Overflow: s.Clip}).Children(func() {
	ui.Image(photo).Fit(ui.Cover).Style(ui.Style{Width: s.Fill, Height: s.Fill})
})
```

要随信号变化显示另一张图片，就把来源的函数、信号或 memo（`func() ui.ImageSource`）而不是来源本身交给 `ui.Image`：它会跟随变化，并在样式没有设定尺寸时取所显示图片的尺寸；加上 `ContentTransition`，图片之间会交叉淡入淡出（见[过渡](transitions.md#内容过渡)）。要切换适应方式，把 `ui.Image` 放进 `ui.Dynamic` 或 `ui.Show`。

## SVG

`ui.ParseSVG` 解析 SVG，`ui.MustParseSVG` 解析作为程序一部分（例如嵌入文件）的 SVG，出错时会 panic。SVG 只需在视图之外解析一次。`Image` 按 SVG 自身的颜色、以 SVG 给出的尺寸（它的 `width` 和 `height`，或其 `viewBox`）显示它，除非 `Style` 设置了尺寸：

```go
ui.Image(illustration).Style(ui.Style{Width: 240, Height: 160})
```

要按文本颜色显示 SVG，例如作为图标，请使用[图标](icon.md)。

对 SVG 显示的每个尺寸，MyGo 只绘制一次，并在各帧之间复用结果。MyGo 绘制：

- 路径和基本形状、组、嵌套的 `svg` 元素、`use` 和 `symbol` 元素，以及变换；
- 颜色、`currentColor`、线性和径向渐变的填充和描边（及其连接、端点和虚线）、不透明度、裁剪路径和蒙版；
- 路径、线段、折线和多边形上的标记（`marker-start`、`marker-mid`、`marker-end` 和 `marker`）；
- 文本（`text`、`tspan` 和 `a`），由与窗口其他部分相同的文本栈排版和光栅化；
- 样式表和 `style` 属性、自定义属性（`var(...)`），以及跟随窗口主题（`Theme.Dark`）的 `@media (prefers-color-scheme: dark)` 查询。

MyGo 不绘制嵌入图像、图案、滤镜、混合模式、沿路径的文本、SMIL 动画和 `@font-face`。`Unsupported` 列出 SVG 中 MyGo 不绘制的内容，全部都能绘制时为空：

```go
svg, err := ui.ParseSVG(data)
if err != nil {
	return err
}
if missing := svg.Unsupported(); len(missing) > 0 {
	note = "Not shown: " + strings.Join(missing, ", ")
}
```

`SVG.Image(w, h, current)` 在窗口之外把 SVG 绘制为 `*image.RGBA`，例如用作菜单图标。在 `Draw` 回调中，`Painter.Image` 绘制位图或 SVG，`Painter.ImageRegion` 绘制位图中的一个矩形区域，可选 `ui.ImageOptions{FlipX, FlipY, Tint}`。

## 来自网络的图片

`ui/netimage` 从 URL 下载、缓存并显示图片，图片到达之前显示占位内容，到达后淡入：

```go
netimage.Image(url, netimage.Options{MaxSide: 240}).Style(ui.Style{Width: 80, Height: 80, Radius: 8})
```

图片在内存有空间时留在内存中，并按服务器的缓存头在各次运行之间保存在磁盘上。`MaxSide` 限制保留的位图大小：取大约显示时的尺寸，这样缩略图列表就不会持有原尺寸的照片。`netimage.Load` 返回一个 `ui.Reader[ui.ImageSource]`，用于以其他方式绘制；`netimage.Preload` 提前下载，`netimage.Forget` 和 `netimage.Clear` 清除缓存的条目，`netimage.SetClient` 设置 HTTP 客户端。

## 辅助功能

辅助技术看到一个图像；为有意义的图像设置 `Label`。
