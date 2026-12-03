# 从右到左

原生 UI 窗口按应用语言的方向阅读：阿拉伯语、希伯来语、波斯语和乌尔都语从右到左，其他语言从左到右。设置 `MYGO_DIRECTION=rtl`（或 `ltr`）可以在不翻译应用的情况下试用一种布局；原生 UI、网页（`mygo.dir`）和系统自己的控件都遵循它（见[语言](../i18n.md)）。

从右到左时：

- `ui.Row` 从右侧开始排列子元素，`Justify`、`Align`、`AlignSelf` 和 `TextAlign` 的 `Start` 指右侧；
- 网格的列（`Columns`）从右侧开始，[`GridView`](grid-view.md) 的条目从右侧开始填充各行；
- 两侧都没有指定位置的绝对定位元素放在右侧；
- 横向滚动从右侧开始，垂直滚动条在左侧；
- 控件镜像沿行方向指向的部分：箭头和 V 形箭头，滑块和进度条的填充，开关，标签页、分段控件、单选按钮组、列表、网格视图、[表格](table.md)的单元格和步进器的 Left 和 Right 键，[路由器](navigation.md)页面滑动的方向以及 Alt+Left 和 Alt+Right 中哪个是后退，还有菜单和浮层打开的位置；
- 没有强方向字符的段落，如数字，从右到左阅读；其他段落无论如何都采用其第一个强方向字符的方向。

和 Godot 一样，坐标系不做镜像：在 `ui.Rect`、`Draw` 的绘制器和指针位置中，X 仍然向右增长；和 CSS 一样，物理的属性保持物理：`Left`、`Right`、`Padding` 的左右、滚动偏移。文本、图像和图标不做镜像；需要朝另一方向的内容，读取 `c.Direction()` 后自行绘制。

## 元素的方向

`Element.Direction` 让元素及其内部按某个方向布局，而不论周围的方向：`ui.LeftToRight` 在从右到左的窗口中让代码示例、电话号码或媒体播放器的控件保持从左到右，与 Flutter 的 `Directionality` 相同。在创建元素后、子元素之前立即设置它，因为控件在创建时读取方向：

```go
ui.Row().Direction(ui.LeftToRight).Children(func() {
	ui.Button("Previous")
	ui.Button("Play")
	ui.Button("Next")
})
```

`c.Direction()` 返回正在创建的元素的方向，供你自己绘制沿行方向指向内容的控件使用。

## 试用

[检查器](inspector.md)的工具栏有一个 **RTL** 按钮，可在应用运行时把窗口切换为从右到左布局，再切换回来；检查器本身保持从左到右。在测试中，`tt.SetDirection(ui.RightToLeft)` 让 `ui.Tester` 的窗口从右到左布局。

双向文本在两个方向下都能正常工作：`ui.Text` 和 `ui.Shape` 用 Unicode 双向算法为阿拉伯语、希伯来语和混合方向的文本段排序（`ui.Glyph.RTL` 标记从右到左的字形），`ui/richtext` 按段落文本的方向对齐段落。

## 1.0 尚未提供

`Padding`、`Margin` 和绝对位置的逻辑边缘 `Start`/`End`，以及分栏视图和范围滑块的指针和按键镜像。
