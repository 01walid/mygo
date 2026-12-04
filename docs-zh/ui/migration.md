# 迁移到 1.0 的 `ui`

MyGo 1.0 用一个保留式、基于信号的引擎取代了即时模式的 `ui` 引擎。在 1.0 之前，你的视图函数（`func(c *ui.Context)`）每帧都运行，任何东西变化时都重建整棵树。在 1.0 中，视图（`func()`）在窗口打开时**只运行一次**；元素只要保持挂载就一直存在，只有绑定到变化信号的属性才会更新、布局和绘制。

## 变化一览

| 1.0 之前（即时模式） | 1.0（保留式，基于信号） |
|---|---|
| `func(c *ui.Context)` 每帧运行 | `func()` 只运行一次；窗口服务通过 `c := ui.Current()` 获取 |
| `ui.Column(c)`、`ui.Button(c, "Save")` | `ui.Column()`、`ui.Button("Save")`（隐式的父元素栈） |
| 普通结构体字段或 `ui.Local(el, key, init)` | `ui.NewSignal(v)`、`ui.NewSignalFunc(v, eq)`、`ui.NewMemo(fn)` |
| `if ui.Button(c, "Save").Clicked() { ... }` | `ui.Button("Save").OnClick(func() { ... })` |
| 绑定的指针（`ui.TextInput(c, &draft)` + `.Submitted()`） | 信号（`ui.TextInput(draft).OnSubmit(...)`、`ui.Checkbox(done, "Done")`、`ui.Slider(vol, 0, 1)`） |
| 视图主体中的普通 `if` 和 `for` | `ui.Show`、`ui.For`、`ui.Dynamic` |
| 链式样式方法（`.Padding(16).Gap(8).Bold()`） | `ui.Style{Padding: s.Pad(16), Gap: 8, FontWeight: s.Bold}`，配合 `s "github.com/egoist/mygo/style"` |
| `ui.Grid(c).ColumnTracks(ui.FitContent(), ui.Fr(1)).ColumnSpan(2)`、`.Wrap()`、`.GapX(8)` | 在子元素或容器的样式上设置 `ui.Style{Columns: s.Tracks(s.FitContent(), s.Fr(1))}`、`ColumnSpan: 2`、`Wrap: true`、`GapX: 8` |
| `if row.Hovered() { row.Background(t.SurfaceHover) }` | `Hover: &ui.Style{Background: s.Palette.SurfaceHover}`（还有 `Pressed`、`Focused`、`Disabled`、`Checked`） |
| `t := c.Theme(); ...Background(t.Surface)` | `s.Palette.Surface`、`s.LightDark(light, dark)` 和 `theme.Resolve(c)` |
| 用 `ui.Handle` + `.Bind(&h)` 跨帧保持标识 | `ui.Element` 与元素存在得一样久（`.Ref(&el)`、`el.Focus()`、`el.Bounds()`、`el.Valid()`） |
| `ui.Local` + `io.Closer` / `OnUnmount` | `ui.Effect` 和 `ui.OnCleanup` |
| 从 goroutine 调用 `c.Services()` / `win.Update(...)` | 在启动 goroutine 之前获取 `c := ui.Current()`，然后调用 `c.Post(func() { ... })`（或 `win.Update`） |
| `ui.Text(c, fmt.Sprintf("%d items", app.n))` | `ui.Textf("%d items", count)` 或 `ui.Text(func() string { ... })` |
| `Draw` 在每帧重建时运行 | `Draw` 不跟踪信号；用 `Peek` 读取，并从 `Effect` 或处理器中调用 `el.Repaint()` |

## 用 `mygo migrate-ui` 迁移

`mygo migrate-ui [dir]` 把目录（默认为当前目录）下的 Go 文件从旧 API 改写为 1.0 的写法。默认情况下，它只列出将要更改的文件和将要留下的 TODO；加上 `-write` 再运行一次才会应用更改，之后请审阅差异。它跳过 `vendor`、`node_modules`、`build`、`.mygo` 和 `testdata`，第二次运行不会再改动任何东西。

它改写机械性的部分：

- 去掉 `c *ui.Context` 参数，以及 `ui` 调用和你自己接收上下文的函数的 `c` 参数（`ui.Box(c)` 变成 `ui.Box()`）。仍在使用 `c` 的视图以 `c := ui.Current()` 开头。
- 元素上的一串样式方法变成一个 `ui.Style` 字面量：`.Padding(16).Gap(8).Bold()` 变成 `.Style(ui.Style{Padding: s.Pad(16), Gap: 8, FontWeight: s.Bold})`，并把 `style` 包导入为 `s`（文件中 `s` 已被占用时则用包名）。长度 0 变成 `s.Px(0)`，透明色变成 `s.Transparent`。
- 移动了位置的名称随之更改：`ui.Hex`、`ui.RGBA`、各种对齐方式以及 `style` 包的其他值；主题的颜色（`t.Surface`、`c.Theme().Accent`）变成 `s.Palette` 的颜色。改名的元素换用新名称（`ui.Scroll` 改为 `ui.ScrollView`，`ui.Progress` 改为 `ui.ProgressBar`）。
- 简单的 `if el.Clicked() { … }`（没有初始化语句，没有 `else`，也没有从中 `return` 或 `break`）变成 `el.OnClick(func() { … })`，`Submitted()` 变成 `OnSubmit`，`c.Shortcut(mods, key)` 变成 `ui.Shortcut(mods, key,
  func() { … })`。`c.Key(k)` 变成元素上的 `.Key(k)`。
- `ui.Text(fmt.Sprintf(…))` 变成 `ui.Textf(…)`。
- 网格变成带 `Columns` 的盒子（`ui.Grid(c).Columns(3)` 是一个 `Columns: s.Repeat(3, s.Fr(1))` 的 `ui.Box`，`ColumnTracks` 和 `RowTracks` 变成 `s.Tracks(…)`），网格的子元素保留它们的 `ColumnStart`、`ColumnSpan`、`RowStart` 和 `RowSpan`。行上的 `.Wrap()` 变成 `Wrap: true`；`.Gradient(from, to, angle)` 变成 `Gradient: &ui.LinearGradient{…}`。
- 变成文本输入的 `ui.Style` 字段的方法随之改写：`.PlaceholderColor(c)`、`.CaretWidth(w)`、`.CaretColor(c)`。
- 由 `ui.Span` 字面量组成的 `ui.RichText(c, spans…)` 变成由 `ui.Text` 文本段组成的 `ui.RichText(func() { … })`，它的 `.Children(fn)` 移入其中；以其他方式给出的文本段变成 `ui.Spans(…)`。每个 `ui.Span` 字面量的外观移入它的 `Style`（见[富文本](#富文本)）。

需要你做决定的地方，会在上方加一条 `// TODO(mygo 1.0): …` 注释，命令会列出每一条及其文件和行：

- 处理器修改、而视图现在只读取一次的状态：把它放进信号，并把信号或函数交给显示它的元素；
- 传给输入控件的指针（`ui.TextInput(&draft)`），它们现在接收信号；
- 创建元素的 `if`、`for` 和 `switch` 语句，它们现在只运行一次：改用 `ui.Show`、`ui.For` 或 `ui.Dynamic`；
- 已经移除的轮询和 API（`Hovered()`、`DoubleClicked()`、`ui.Local`、`ui.Handle`……），以及取代它们的写法（见 [1.0 不包含的内容](#10-不包含的内容)）；
- 在元素创建之后对它调用的样式方法，以及设为 0、而 1.0 的 `ui.Style` 无法与“未设置”区分的字段（`Radius(0)`、`Gap(0)`）。
- 富文本在 1.0 中以其他方式实现的部分：`DrawObjects`，以及文本段的 `Lang` 或 `NoLetterSpacing`。

用点号导入 `ui` 的文件保持原样。处理完 TODO 后，运行 `mygo vet`。

## 用 `mygo vet` 检查

`mygo vet [dir]` 先运行 Go vet，再检查原生 UI 中 1.0 模型可能引发的错误（见 [CLI](../cli.md#mygo-vet)）。每条发现都带有文件和行：

- **在绑定之外读取。** 在视图或组件主体中调用信号的 `Get`（记忆值的、`Selector` 的 `Is`、`Async` 或路由器的读取），只在元素创建时运行一次，此后不再更新：把信号或函数传给属性，在 `Show`、`For`、`Dynamic`、`Watch` 或 `Effect` 中读取它，或者确实只需读取一次时用 `Peek`。用 `fmt` 格式化 `*ui.Signal` 也是一样。这是 `Tester.Untracked` 的静态版本。
- **在视图之外创建元素。** 在处理器、goroutine、`init` 或包变量中创建元素会 panic；在绑定的函数（属性的、`Effect` 的）中创建，则每次变化都会重新创建。应修改信号，让 `Show`、`For` 或 `Dynamic` 创建它。
- **`Draw` 读取信号。** `Draw` 不跟踪：用 `Peek`，并从 `Effect` 中调用 `el.Repaint()`。
- **在 goroutine 或 `init` 中调用 `ui.Current()`。** 在窗口的线程之外调用它会 panic：在视图中、启动 goroutine 之前获取它，再用 `Post` 投递回来。
- **在处理器之外写入。** 在绑定运行时设置信号会导致循环或闪烁；在视图主体或 `Effect` 中设置会在应用运行时被报告（`Tester.OwnedWrites`）；在 goroutine 中设置则会产生竞争。在处理器或 `Watch` 的 apply 中写入，在创建信号时就给它值，或用 `Post` 投递写入。在主体或副作用中调用 `ui.Refresh` 同样会被报告。
- **在绑定中创建信号。** 在属性的函数中调用 `ui.NewSignal`，每次变化都会创建一个新信号。
- **不稳定的 `For` 键。** 常量键，或函数所得条目的地址，会让每一行都相同，或每次都是新的一行。
- **`ui.Style` 中的零值。** 设为 0 的字段什么也不设置：省略它，或者对零长度使用 `s.Px(0)`。

这些检查会跟踪哪个函数在哪里运行：传给 `OnClick` 的函数字面量是处理器，传给 `Text` 属性的是绑定，传给 `go` 的是 goroutine；具名函数按其调用者赋予它的角色检查，角色未知时则完全不检查，因此发现很少出错。测试（`_test.go` 文件）不检查。

## 迁移前后

1.0 之前的一个小计数器和可筛选列表：

```go
// Pre-1.0
type App struct {
	count int
	draft string
	items []string
}

func (a *App) view(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Fill().Padding(16).Gap(8).Children(func() {
		ui.Text(c, fmt.Sprintf("%d", a.count)).FontSize(32).Bold()
		if ui.PrimaryButton(c, "+").Clicked() {
			a.count++
		}
		if ui.TextInput(c, &a.draft).Placeholder("Add item").Submitted() && a.draft != "" {
			a.items = append(a.items, a.draft)
			a.draft = ""
		}
		if len(a.items) == 0 {
			ui.Text(c, "Empty").TextColor(t.TextMuted)
		} else {
			for i, it := range a.items {
				ui.Text(c.Key(i), it)
			}
		}
	})
}
```

同一个视图在 1.0 中：

```go
// 1.0
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	page  = ui.Style{Width: s.Fill, Height: s.Fill, Padding: s.Pad(16), Gap: 8}
	big   = ui.Style{FontSize: 32, FontWeight: s.Bold}
	muted = ui.Style{TextColor: s.Palette.TextMuted}
)

type Item struct {
	ID   int
	Name string
}

func appView() {
	count := ui.NewSignal(0)
	draft := ui.NewSignal("")
	items := ui.NewSignalFunc([]Item(nil), nil)
	add := func() {
		if text := draft.Peek(); text != "" {
			items.Update(func(xs []Item) []Item { return append(xs, Item{ID: len(xs), Name: text}) })
			draft.Set("")
		}
	}

	ui.Column().Style(page).Children(func() {
		ui.Textf("%d", count).Style(big)
		ui.PrimaryButton("+").OnClick(func() { count.Update(func(n int) int { return n + 1 }) })
		ui.TextInput(draft).Placeholder("Add item").OnSubmit(add)
		ui.Show(func() bool { return len(items.Get()) == 0 }, func() {
			ui.Text("Empty").Style(muted)
		}, func() {
			ui.For(items, func(it Item) int { return it.ID }, func(it Item) {
				ui.Text(it.Name)
			})
		})
	})
}
```

## 1.0 不包含的内容

下面这些 1.0 之前的 API 在 1.0 中有意没有同名的对应：

| 1.0 之前 | 1.0 |
|---|---|
| `el.Hovered()`、`el.Pressed()`、`el.Clicked()`、`Changed()`、`Submitted()` | `Hover`/`Pressed` 样式、`.OnHover`、`.OnPress`、`.OnClick`、信号的 `Effect` 或 `Watch`、`.OnSubmit` |
| `el.DoubleClicked()` | `.OnPointer(func(ev ui.PointerEvent) { … })`，判断 `ev.Kind == ui.PointerPress && ev.Clicks == 2` |
| `el.RightClicked()` | `.ContextMenu(func(m *ui.Menu) { … })`，或 `ev.Button == 1` 的 `.OnPointer` |
| `ui.Local`、`ui.Handle`、`OnUnmount` | 组件中的 `ui.NewSignal`、带 `.Ref(&el)` 的 `ui.Element`、`ui.OnCleanup` |
| `ui.ToastBase(c, t)` | `ui.ToastViewportBase(viewport, toast)`：`toast` 得到每条提示的 `ToastParts`；用 `c.AddToast` 添加提示 |
| `TextInput(…).TextRanges(…)`（文本输入中带样式的片段） | [`ui/richtext`](rich-text-editor.md) 的编辑器，或代码用 [`ui/editor`](code-editor.md) 的高亮 |
| `TextArea(…).TrackLines(&lines)`、`ui.TextLines` | [`ui/editor`](code-editor.md) 的 `View`，它有行号和边栏 |
| `p.MeasureText(width, spans…)`、`c.MeasureText` | `ui.ShapeText(s, style, width)`（在 `Draw` 中用 `p.ShapeText`），以及排版结果的 `Width` 和 `Height` |
| `p.TextLine(l, x, y, colorAt)` | `p.TextColored(l, x, y, color, colorAt)` |
| `ui.Grid`、`ui.Fr`、`ui.GridState` | 带 `Style.Columns`（`s.Tracks`、`s.Fr`）的 `ui.Box`；很长的虚拟化网格用 `ui.GridView` |

1.0 最初几个版本没有的一些 API 以 1.0 的形式回来了：`TruncateMiddle`、`TruncateStart` 和 `PreserveSpaces` 是 `ui.Element` 的方法；`MaxLength` 和 `OnPaste` 是文本输入和文本区域的方法，文本区域也有 `Keyboard`、`ReturnKey` 和 `Autofill`；`PlaceholderColor` 和 `CaretWidth` 是 `ui.Style` 的字段；`CheckboxState`、`SelectBaseOpen`（接收 `*ui.Signal[bool]`）、`TextInputBufferBase`、`TextAreaBufferBase`、`ui.ImageSize`、`ui.SafeToOpen`、`SVG.WithDark`、`Painter.StrokePathConicGradient` 和 `chart.AnimatedLinear.Peek` 保留原名。

## 富文本

1.0 之前，`ui.RichText(c, spans...)` 接受 `ui.Span`，每个 span 的外观由它自己的字段设置，`Children` 中的文本元素延续它的文字。在 1.0 中，`RichText` 由在它内部创建的元素组成，如同 HTML 的行内元素组成段落：它内部的 `ui.Text`、`ui.Textf` 或 `ui.Link` 是它文字中的一段，其 `Style` 叠加在段落的样式之上，并跟随自己的信号。

```go
// Before 1.0
ui.RichText(c,
	ui.Span{Text: "Saved "},
	ui.Span{Text: name, Weight: 600},
	ui.Span{Text: " to "},
	ui.Span{Text: "Documents", Color: t.Accent, Underline: true},
)
ui.RichText(c).Children(func() {
	ui.Text(c, "Read ")
	ui.Link(c, "the guide", url)
	ui.Text(c, " to get started.")
})

// 1.0
ui.RichText(func() {
	ui.Text("Saved ")
	ui.Text(name).Style(ui.Style{FontWeight: s.Semibold})
	ui.Text(" to ")
	ui.Text("Documents").Style(ui.Style{TextColor: s.Palette.Accent, Underline: true})
})
ui.RichText(func() {
	ui.Text("Read ")
	ui.Link("the guide", url)
	ui.Text(" to get started.")
})
```

由数据生成的文本段，如语法高亮器的记号，用 `ui.Spans`：`[]ui.Span`，或者它们的函数、信号、memo 或 `Async`，并跟随其变化。在 `RichText` 内部，它们延续段落的文字；单独使用时自成一个段落，与旧的 `RichText(c, spans...)` 相同：

```go
// Before 1.0
ui.RichText(c, tokens...)

// 1.0
ui.Spans(tokens)
```

现在的 `ui.Span` 只有 `Text`、一个 `Style`，以及应用自己排版的布局所用的内联对象（`ObjectWidth`、`ObjectHeight`、`ObjectDescent`，用于 `ui.ShapeRichText`）。其他字段移入了它的 `Style`，或移到取代它的文本段上：

| 1.0 之前的 `ui.Span` | 1.0 |
|---|---|
| `Font`、`Size`、`Weight`、`Italic`、`Color` | `Style.Font`、`FontSize`、`FontWeight`、`Italic`、`TextColor` |
| `Underline`、`WavyUnderline`、`DottedUnderline`、`Strikethrough`、`DecorationColor`、`DecorationThickness`、`UnderlineOffset` | `Style` 中的同名字段 |
| `Background`、`Radius`、`LetterSpacing`、`BaselineShift` | `Style` 中的同名字段 |
| `Features` | `Style.FontFeatures` |
| `Shadow`、`Stroke` | `Style.TextShadow`、`Style.TextStroke` |
| `PaddingX`、`PaddingY`、`PaddingStart` | `Style.Padding`：左右内边距占用行内空间，两者中较大的在开头；上下内边距只影响绘制（`s.Pad(y, x)`） |
| `Lang` | 设在 `RichText` 上的 `Lang`，它的文本段都采用 |
| `NoLetterSpacing` | 没有：文本段的 `LetterSpacing` 为零时取文本的设置 |

文本所含内容的方法，以及在其中绘制的对象，也已移除：

| 1.0 之前 | 1.0 |
|---|---|
| `RichText(c).Children(fn)` | `ui.RichText(fn)` |
| 带 `.DrawObjects(fn)` 的 `ui.Span{Text: "\uFFFC", ObjectWidth: w, …}` | `RichText` 内部的一个元素，立在文字之间：`ui.Box().Style(ui.Style{Width: s.Px(w), Height: s.Px(h)}).Draw(fn)`，用 `BaselineShift` 把它移到基线以下 |
| `ui.TextObject`、`TextLayout.Objects()` | 布局中标记为 `Object` 的字形 |
| 链接自己的菜单或工具提示 | 在 `RichText` 内部的 `Text` 或 `Link` 上调用 `.ContextMenu(…)`、`.Tooltip(…)` 或 `ui.TooltipBase(run, …)` |

`Text` 内部不含元素：在它上面调用 `Children` 会 panic，并提示改用 `RichText`。`ui.Span` 不能用 `==` 比较。文本段、链接和句中的元素见[文本](text.md#富文本)。

## 关键步骤

### 1. 把视图中可变的状态移入信号

把视图读取的结构体字段换成 `*ui.Signal[T]`（可比较类型用 `ui.NewSignal`，切片、映射以及包含它们的结构体用 `ui.NewSignalFunc`）。派生值变成 `*ui.Memo[T]`（`ui.NewMemo` / `ui.NewMemoFunc`）。组件自己的局部状态在组件函数内部创建；在组件或窗口之间共享的状态放在应用的结构体上，并传进去。

### 2. 用处理器和信号绑定取代轮询

去掉 `.Clicked()`、`.Changed()`、`.Submitted()`、`.Hovered()` 和 `.Pressed()` 检查：

- 动作变成回调：`.OnClick`、`.OnSubmit`、`.OnHover`、`.OnPointer`、`.OnKey`、`.OnFocus` 和 `ui.Shortcut(mods, key, fn)`。
- 编辑类控件直接接收信号（`ui.TextInput(draft)`、`ui.Checkbox(done, "Done")`、`ui.Switch(on, "Sync")`、`ui.Slider(vol, 0, 1)`）。用绑定、记忆值、`ui.Effect` 或 `ui.Watch` 对变化作出反应。
- 交互外观变成 `ui.Style` 上的状态字段（`Hover`、`Pressed`、`Focused`、`Disabled`、`Checked`），它们无需运行任何绑定就会更新。

### 3. 用 `Show`、`For` 和 `Dynamic` 取代条件和循环控制流

组件中的普通 `if` 和 `for` 只在挂载时运行一次。把依赖状态的分支和循环换成：

- `ui.Show(cond, then, otherwise...)`，用于条件子树。
- `ui.For(items, key, row)`，用于带键的集合（键未变的行保持挂载并就地移动；把每行中可变的字段放进各自的信号，这样编辑只更新受影响的属性）。
- `ui.Dynamic(func() { ... })`，在普通 Go 的 `if`/`switch`/`for` 更清楚时使用；让它保持小巧，因为变化时它的整棵子树都会重新挂载。
- `ui.List`、`ui.Table`、`ui.Tree` 和 `ui.GridView`，用于很长的虚拟化集合。

### 4. 把链式样式转换为 `ui.Style` 和 `style` 包

在 `"github.com/egoist/mygo/ui"` 旁边导入 `s "github.com/egoist/mygo/style"`。在包级别定义可复用的 `ui.Style` 值，并用 `.With(...)` 或 `ui.Styles(...)` 组合它们。把样式中的 `c.Theme().X` 换成 `s.Palette.X` 令牌（自定义的浅色/深色颜色对用 `s.LightDark(light, dark)`），它们无需绑定就会跟随主题变化。

### 5. 从组件签名中去掉 `c *ui.Context`

从组件和元素构造函数中移除 `c *ui.Context` 参数。组件需要窗口服务（`Theme`、`SetTheme`、`Post`、`After`、`Clipboard`、`Toast`、`OpenURL`、`Preferences`）时，在函数开头或处理器/副作用中调用 `c := ui.Current()`。在启动 goroutine 之前获取 `c`。

### 6. 取代 `ui.Handle` 和 `ui.Local`

- `ui.Element` 不再在一帧之后失效：直接保存它，或用 `.Ref(&el)` 获取它，以便在处理器中调用 `el.Focus()` 或 `el.Bounds()`。
- 用组件内部的局部 `ui.NewSignal` 值取代 `ui.Local`，用 `ui.OnCleanup` 取代 `io.Closer` / `OnUnmount`。

## 常见陷阱

- **在视图主体中只读取一次信号。** 组件只运行一次，所以写 `ui.Text(fmt.Sprintf("%d", count.Get()))` 只会读取 `count` 一次，此后不再更新。把信号传给 `ui.Textf("%d", count)`（注意：`ui.Textf` 的参数接收信号或记忆值，不接收 `func()`），或者把闭包传给 `ui.Text(func() string { ... })`。开发构建会连同文件和行记录不被跟踪的读取，[检查器](inspector.md)在 **Issues** 下列出它们，`Tester.Untracked()` 返回它们，让测试自动发现：

  ```go
  if u := tt.Untracked(); len(u) > 0 {
  	t.Fatalf("untracked signal reads: %v", u)
  }
  ```

  有意只读取一次信号时（例如初始化局部状态），用 `sig.Peek()` 或 `ui.Untrack(...)`。
- **`ui.Style` 中的零值表示“未设置”。** 要显式设置零，用 `s.Px(0)`、`s.Pad(0)`、`s.Frac(0)`、`s.Transparent` 或 `s.Pose{Scale: 1}`。
- **在视图之外创建元素。** 在 `OnClick` 处理器或 goroutine 中调用 `ui.Text(...)` 或 `ui.Button(...)` 会 panic。应修改信号，让 `Show`、`For` 或 `Dynamic` 更新这棵树。
- **信号中的切片和映射。** `ui.NewSignal` 要求可比较的类型。用 `ui.NewSignalFunc(init, equal)`（或传 `nil`，每次 `Set` 都通知）；使用相等函数时，修改之前先克隆，这样 `Set` 才能看到一个不同的值。

## 验证

在 `ui.Tester` 上运行你的测试套件，在每个 UI 测试结束时断言 `len(tt.Untracked()) == 0`，在热路径上检查 `tt.Stats()`（见[性能](performance.md#计数预算)），并在 CI 中运行 `mygo vet`（见上文）。
