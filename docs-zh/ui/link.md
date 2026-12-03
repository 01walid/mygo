# 链接

<!-- preview link 160 -->

`ui.Link` 创建一个文本，单击它，或在它获得键盘焦点时按 Enter 或 Space，会在浏览器或为该 URL 协议注册的应用中打开 URL。它使用主题的强调色，指针悬停时显示下划线：

```go
ui.Link("Privacy policy", "https://example.com/privacy")
```

标签可以是字符串，也可以是给出字符串的信号、记忆值（memo）或函数，链接会跟随它。

## 路由器中的路径

在[路由器](navigation.md)的页面中，不带协议的路径，如 `/notes/42` 或 `edit`，会让该路由器相对当前页面导航：

```go
ui.Link("Next note", strconv.Itoa(id+1))
```

## 句子内

段落中随文字换行的链接，用 `ui.RichText` 中的 `ui.Span`：

```go
ui.RichText(ui.Spans{
	{Text: "Read "},
	{Text: "the guide", Link: "https://example.com/guide"},
	{Text: " to get started."},
})
```

片段可以用 `OnClick` 代替 `Link`，在应用中运行一个函数。

## 其他操作

若链接在应用中执行操作而不打开 URL，给它一个空 URL 和 `OnClick`（或者使用[按钮](button.md)）：

```go
details := ui.NewSignal(false)
ui.Link(func() string {
	if details.Get() {
		return "Hide details"
	}
	return "Show details"
}, "").OnClick(func() { details.Set(!details.Peek()) })
```

## 辅助功能

辅助技术看到一个由文本命名的链接，跟随它的方式与单击一样。
