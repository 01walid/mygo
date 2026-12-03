# 输入

元素通过在创建时附加的事件回调处理用户输入：`OnClick`、`OnHover`、`OnPointer`、`OnPointerMove`、`OnKey`、`OnKeyUp`、`OnScroll`、`OnFocus`、`OnTouch`、`OnPinch`、`OnLongPress` 和 `ui.Shortcut`。

处理器在帧与帧之间于主线程上运行，批量执行且不被跟踪：一个处理器中的多次信号写入会在下一帧之前一起生效；在处理器中用 `Get` 或 `Peek` 读取信号不会产生订阅。

`ui.Element` 的存续时间与元素留在窗口中的时间相同。把它保存在变量中，或用 `Ref` 保存，以便在处理器中访问它（`Focus`、`Bounds`、`Focused`、`FocusWithin`、`Valid`）；元素被移除后，它的方法不再起作用。

```go
var cardStyle = ui.Style{
	Padding: s.Pad(12),
	Radius:  8,
	Hover:   &ui.Style{Background: s.Palette.SurfaceHover},
}

ui.Column().Style(cardStyle).Focusable().OnPointer(func(ev ui.PointerEvent) {
	if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks == 2 {
		open(item)
	}
})
```

## 指针

- **`OnClick(func())`** 在元素内松开主按钮时运行，在元素具有焦点时按 Enter 或 Space 时运行（非文本元素），或在被辅助技术激活时运行。
- **`OnHover(func(in bool))`** 在指针进入元素时以 `true` 运行，离开时以 `false` 运行。如果只是悬停时的外观变化，最好在 `ui.Style` 上使用 `Hover: &ui.Style{...}`，它不需要处理器或绑定。
- **`OnPointer(func(ui.PointerEvent))`** 在按下、移动和松开时运行（`PointerPress`、`PointerMove`、`PointerRelease`、`PointerCancel`）。按下元素会捕获指针，直到松开或取消。`PointerEvent` 带有元素盒子中的 `X` 和 `Y`、`Window`（`ui.Point`）、`Button`（0 为主按钮，1 为辅助按钮，2 为中键）、`Clicks`（1 为单击，2 为双击，……）和 `Mods`。被取消的按下（`PointerCancel`，例如系统或菜单抢走了指针）不会触发 `OnClick`。
- **`OnPointerMove(func(x, y float32))`** 在未按下的指针移过元素或其子元素时运行（指针静止时修饰键变化也会再次运行），`(x, y)` 位于元素的盒子中。
- **`c.Modifiers()`** 返回截至上一个输入事件时按住的修饰键（`ui.Shift`、`ui.Ctrl`、`ui.Alt`、`ui.Super`、`ui.Cmd`）。

元素把指针事件交给指针下最内层的目标：可单击的行中的按钮接收它自己的单击。辅助单击（或 macOS 上按住 Control 单击）打开最内层的 `ContextMenu` 或 `PopoverMenu`。

```go
var last ui.Point
panning := false
ui.Box().Style(ui.Style{Grow: 1}).OnPointer(func(ev ui.PointerEvent) {
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button == 2 {
			panning, last = true, ui.Point{X: ev.X, Y: ev.Y}
		}
	case ui.PointerMove:
		if panning {
			pan.Update(func(p ui.Point) ui.Point {
				return ui.Point{X: p.X + ev.X - last.X, Y: p.Y + ev.Y - last.Y}
			})
			last = ui.Point{X: ev.X, Y: ev.Y}
		}
	case ui.PointerRelease, ui.PointerCancel:
		panning = false
	}
})
```

## 键盘焦点

`Focusable()` 让元素在单击时获得焦点，并把它放进 Tab / Shift+Tab 的顺序中。用键盘移动焦点时会绘制焦点环，并让外围的滚动容器滚动到刚好显示该元素。

- `el.Focus()` 把键盘焦点移到 `el`。
- `el.Focused()` 报告 `el` 当前是否具有焦点；`el.FocusWithin()` 报告 `el` 或其后代是否具有焦点。
- `el.OnFocus(func(in bool))` 在 `el` 获得或失去焦点时运行。
- `el.Disabled(v)` 在 `v` 为 true 时让元素不再接收焦点和输入。
- 元素具有焦点时按 Escape 会让它失去焦点（如果没有其他东西先处理 Escape，例如关闭浮层）。

```go
var search ui.Element
ui.TextInput(query).Ref(&search).Placeholder("Search")
ui.Shortcut(ui.Cmd, ui.KeyK, func() { search.Focus() })
```

## 快捷键

`ui.Shortcut(mods, key, fn)` 绑定一个整个窗口范围内的快捷键，只要调用它的组件、`Show` 分支、`For` 行或浮层仍然挂载，它就一直有效：

```go
ui.Shortcut(ui.Cmd, ui.KeyS, save)
```

- `ui.Cmd` 在 macOS 和 iOS 上是 Command，在其他平台上是 Control。
- `ui.KeyBack` 和 `ui.KeyForward` 匹配鼠标的后退/前进键和浏览器键（[`ui.Router`](navigation.md) 会自动处理）。
- 焦点优先：如果具有焦点的元素或其祖先在 `OnKey` 中处理了该键，快捷键不会运行。
- 模态浮层（`ui.Dialog`、`ui.AlertDialog`）打开期间，会暂停在它们外部注册的快捷键。
- `ui.ShortcutText(mods, key)` 按平台菜单的方式格式化快捷键（macOS 上为 `⌘K`、`⇧⌘Z`；其他平台为 `Ctrl+K`、`Ctrl+Shift+Z`）。

## 元素上的按键

`Element.OnKey(func(ui.KeyEvent) bool)` 在元素或其后代具有焦点时接收按键，从具有焦点的元素向上冒泡到其祖先。返回 `true` 消耗该键，返回 `false` 则让它继续冒泡到父元素、快捷键和 Tab 导航。

`Element.OnKeyUp(func(ui.KeyEvent) bool)` 以同样方式接收按键松开（例如游戏跟踪按住的键）。

`ui.KeyEvent` 带有：

- `Key`（`ui.Key`）：按当前键盘布局得到的逻辑键（`ui.KeyA`、`ui.KeyEnter`、`ui.KeyLeft`……）。
- `Physical`（`ui.Key`）：按美式布局上的物理位置得到的键（例如不论布局如何都是 WASD），不可用时为 `ui.KeyUnknown`。
- `Code`（`ui.KeyCode`）：USB HID 物理键码，可区分左右修饰键（`ui.CodeShiftLeft`、`ui.CodeSuperRight`、`ui.CodeNumpad5`……）。
- `Mods`（`ui.Modifiers`）和 `Repeat`（`bool`）。

```go
ui.Box().Style(ui.Style{Grow: 1}).Focusable().
	OnKey(func(ev ui.KeyEvent) bool {
		if ev.Physical == ui.KeyW && !ev.Repeat {
			moveForward(true)
			return true
		}
		return false
	}).
	OnKeyUp(func(ev ui.KeyEvent) bool {
		if ev.Physical == ui.KeyW {
			moveForward(false)
			return true
		}
		return false
	})
```

## 滚动和捏合

滚动容器（`ScrollView`、`List`、`Table`、`Tree`、`GridView`）自动处理滚轮和触控板滚动；按住 Shift 时，滚动容器会把垂直的滚轮滚动转为横向。

对于自定义的可滚动或可缩放视图（例如图表或终端）：

- `Element.OnScroll(func(ui.ScrollEvent) bool)` 在外围滚动容器之前运行。`ScrollEvent` 有 `X`、`Y`、`DX`、`DY`、`Precise`（触控板为 true，鼠标滚轮的刻度为 false）、`Momentum`、`Mods`，以及 `Distance() (dx, dy float32)`（把非精确的刻度按 40 DIP 换算）。返回 `false` 让外围滚动容器滚动。
- `Element.OnPinch(func(ui.Pinch))` 在触控板或触摸屏上双指捏合时运行（`X`、`Y`、`Scale`、`Rotation`）。

```go
ui.Box().Style(ui.Style{Width: s.Fill, Height: s.Fill}).
	OnPinch(func(pn ui.Pinch) { zoomAt(pn.X, pn.Y, pn.Scale) }).
	OnScroll(func(ev ui.ScrollEvent) bool {
		dx, dy := ev.Distance()
		panBy(dx, dy)
		return true
	})
```

## 触摸屏

在触摸屏上（Windows、Linux、浏览器、iOS 和 Android）：

- `Element.OnTouch(func(ui.Touch))` 接收落在元素或其子元素上的每根手指，带有 `ID`、`X`、`Y`、`StartX`、`StartY`、`Phase`（`TouchBegan`、`TouchMoved`、`TouchEnded`、`TouchCanceled`）、`Pressure` 以及接触面的 `Width`/`Height`（如有报告）。
- `Element.OnLongPress(func())` 在手指静止按住元素时运行。
- `Element.DragAxis(s.Horizontal | s.Vertical)` 让带 `OnPointer` 的元素沿一个轴认领触摸拖动，同时不妨碍外围滚动容器沿另一个轴滚动。
- `Element.PullToRefresh(refreshing, fn)` 为滚动容器添加下拉刷新，拉过阈值时调用 `fn`，由 `refreshing`（`*ui.Signal[bool]`）跟踪完成。

## 拖入的文件

`Element.OnFileDrop(func(files []string))` 接受从 Finder、资源管理器或文件管理器拖来的文件，`Element.OnFileDragOver(func(over
bool))` 在文件悬停于目标上方时通知：

```go
over := ui.NewSignal(false)
ui.Column().
	Style(func() ui.Style {
		if over.Get() {
			return dropStyle.With(ui.Style{BorderWidth: 2, BorderColor: s.Palette.Accent})
		}
		return dropStyle
	}).
	OnFileDragOver(over.Set).
	OnFileDrop(func(files []string) { loadFiles(files) })
```

在窗口内或在窗口和应用之间拖动 Go 值或带类型的 `transfer.Data`，见[拖放](drag-and-drop.md)。

## 输入法、剪贴板和 URL

`TextInput` 和 `TextArea` 自动连接系统的输入法（IME）。自定义编辑器用 `Element.TextClient` 或 `Element.TextInputClient` 连接（见[自定义控件](custom-widgets.md#自定义文本编辑器)）。

通过 `c := ui.Current()`：

- `c.WriteClipboard(text)` 把文本写入剪贴板。
- `c.Clipboard()` 返回一个 `ui.Clipboard`，带有 `Text()`、`SetText(s)`、`Formats()`、`Data(formats...)` 和 `SetData(data)`，用于多格式传输。
- `c.OpenURL(url)` 在系统浏览器中打开 URL。

## 1.0 尚未提供

`AutoFocus`、`FocusOptions{PreventScroll}`、`TabStop(false)`、`FocusGroup`、`FocusBind`、`FocusLeft`、`FocusTakesText`、`PassThrough`、`IgnoreInput`、`HitTest`、`PressedInside`、`PointerEvent` 上的 `PressedPointer` / 笔压，`Context.KeyDown`/`KeysDown`、`ObserveInput`、`ShortcutRepeated`，以及异步的 `OpenURLThen`/`WriteClipboardThen` 回调在 1.0 中尚未提供。
