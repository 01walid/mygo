# 数据、监视和错误边界

视图在主线程上读取信号，那里的工作必须保持快速，窗口才能及时响应。数据来自网络请求、数据库或文件时，**资源**（resource）在 goroutine 上运行这项工作，在输入变化或组件移除时取消它，并以信号的形式把结果送回主线程。

本页还介绍**可写的记忆值**（memo，用户可以编辑的派生状态）、**`ui.Watch`**（派生值变化时运行不被跟踪的副作用）和 **`ui.ErrorBoundary`**（把 panic 隔离在视图的一部分中）。

## 资源

`ui.NewResource` 接收两个函数：

- `source` **在主线程上以跟踪方式**运行，读取获取数据所依赖的输入。
- `fetch` **在它自己的 goroutine 上以不跟踪的方式**运行，接收一个 `context.Context` 和 `source` 返回的键。

`source` 的值变化（`==`）或组件被移除时，MyGo 会取消上一次获取的上下文，并忽略它可能投递的过时结果。

```go
func userProfile(userID *ui.Signal[string]) {
	user := ui.NewResource(userID.Get, func(ctx context.Context, id string) (User, error) {
		return fetchUser(ctx, id)
	})

	ui.Column().Style(ui.Style{Gap: 8}).Children(func() {
		ui.Show(user.Loading, func() {
			ui.Text("Loading...").Style(ui.Style{TextColor: s.Palette.TextMuted})
		})
		ui.Show(func() bool { return user.Err() != nil }, func() {
			ui.Row().Style(ui.Style{Gap: 8, Align: s.Center}).Children(func() {
				ui.Text(func() string {
					if err := user.Err(); err != nil {
						return err.Error()
					}
					return ""
				}).Style(ui.Style{TextColor: s.Palette.Danger})
				ui.Button("Retry").OnClick(user.Refetch)
			})
		})
		ui.Show(user.Ready, func() {
			ui.Text(func() string { return user.Value().Name }).Style(ui.Style{FontWeight: s.Bold})
		})
	})
}
```

`*ui.Resource[T]` 提供四个被跟踪的读取和两个操作：

- `Value() T`：最近一次加载或修改的值。重新加载期间它保留之前的值，因此刷新或切换条目时界面不会闪成空白。第一次加载成功（或调用 `Mutate`）之前，它返回 `T` 的零值。
- `Loading() bool`：有获取正在进行时为 true。
- `Ready() bool`：某次获取成功或调用了 `Mutate` 之后为 true，用来区分加载得到的零值（`0`、`""`、空切片）和尚未加载的数据。
- `Err() error`：上一次完成的获取返回的错误；获取进行中或成功之后为 `nil`。如果 `fetch` 在它的 goroutine 上 panic，`NewResource` 会恢复它，并通过 `Err` 报告一个 `*ui.PanicError`。
- `Refetch()`：取消正在进行的获取，并用当前的 source 值开始一次新的获取。
- `Mutate(v T)`：在本地设置 `Value` 而不获取（用于乐观更新），把 `Ready` 设为 true，并清除 `Err`。

### 不可比较的输入和一次性获取

如果获取的输入是 `==` 无法比较的切片、映射或结构体，用 `ui.NewResourceFunc` 并传入一个相等函数（或者传 `nil`，让 `source` 读取的内容每次变化都重新获取）：

```go
results := ui.NewResourceFunc(tags.Get, searchByTags, slices.Equal)
```

如果获取不需要输入，只应在挂载时运行一次（以及每次调用 `Refetch` 时），把 `nil` 作为 `source` 传入：

```go
config := ui.NewResource[struct{}, Config](nil, func(ctx context.Context, _ struct{}) (Config, error) {
	return loadConfig(ctx)
})
```

### 测试资源

`Resource` 通过 `ui.Current().Post` 投递结果，`Tester.Frame` 会确定性地处理它们。用通道驱动一个假的 `fetch`，测试就不必按挂钟时间休眠：

```go
started := make(chan chan string, 1)
tt := ui.NewTester(func() {
	res := ui.NewResource[struct{}, string](nil, func(ctx context.Context, _ struct{}) (string, error) {
		reply := make(chan string, 1)
		started <- reply
		return <-reply, nil
	})
	ui.Show(res.Loading, func() { ui.Text("loading") })
	ui.Show(res.Ready, func() { ui.Text(res.Value) })
}, 200, 100)

reply := <-started
reply <- "Ada"
// Wait until the goroutine posts back, then render the frame.
for !tt.FrameRequested() {
	runtime.Gosched()
}
tt.Frame()
```

## 可写的记忆值

`ui.Memo` 从信号派生出一个值，它读取的内容变化时重新计算。在记忆值上调用 `Set` 会给它一个本地覆盖值，直到它的某个来源再次变化，这时它又从来源重新计算。

这适合由上游数据初始化、但用户可以编辑的状态，例如切换文稿时重置的标题草稿，或新列表到来时重置的选择：

```go
docTitle := ui.NewSignal("Untitled")
draft := ui.NewMemo(func() string { return docTitle.Get() })

// User edits the draft locally:
draft.Set("Quarterly Report")

// Switching documents resets draft back to the new document's title:
docTitle.Set("Roadmap")
```

## 监视值（`ui.Watch`）

`ui.Effect` 以跟踪方式运行一个函数：它读取的每个信号都会让该副作用（effect）订阅它。如果副作用只应对*一个*派生值作出反应，然后执行读取其他信号但不订阅它们的工作，用 `ui.Watch`：

```go
ui.Watch(selectedID.Get, func(id, prev string) {
	// Untracked: reading other signals here will not re-run the watch.
	status.Set("Selected " + id)
})
```

`ui.Watch` 分两个阶段运行：

1. `compute` **以跟踪方式**运行，产生一个值。
2. `apply(v, prev)` **以不跟踪的方式**在挂载时运行（`prev` 为零值），之后每当 `compute` 的值变化（`==`）时运行。

在 `apply` 中创建的 `ui.OnCleanup`、记忆值或副作用都属于这次监视：它们在 `apply` 再次运行之前以及外围组件被移除时销毁，`compute` 返回相等的值时则保留。`compute` 和 `apply` 运行时，窗口的 `ui.Current()` 都处于活动状态。

对于 `==` 无法比较的类型，用 `ui.WatchFunc(compute, apply, equal)`；`equal` 传 `nil` 时，每次 `compute` 运行都会运行 `apply`。

## 错误边界

`ui.ErrorBoundary` 把 panic 隔离在视图的一棵子树中，这样某个面板或行中的错误不会拖垮整个窗口：

```go
ui.ErrorBoundary(func(err error, reset func()) {
	ui.Column().Style(ui.Style{Gap: 8, Padding: s.Pad(12)}).Children(func() {
		ui.Text("Something went wrong: " + err.Error()).Style(ui.Style{TextColor: s.Palette.Danger})
		ui.Button("Try again").OnClick(reset)
	})
}, func() {
	detailPane(selected)
})
```

构建主体时 panic，或者主体中的任何记忆值、副作用、监视或绑定之后 panic（无论嵌套在 `Show`、`For` 或子组件中多深）时：

1. 主体创建的一切都被移除，其中的记忆值和副作用被销毁。
2. `fallback` 在原处运行，接收 `err`（一个 `*ui.PanicError`，保存恢复得到的 `Value` 和 `Stack`；如果 `Value` 是 `error`，可以解包得到它）和一个 `reset` 函数。
3. 调用 `reset()` 会移除后备内容，并重新构建主体。
4. 边界之外的元素照常运行，不受影响。

错误边界可以嵌套：最内层的边界捕获 panic，后备内容自身的 panic 会传播到外围的边界。没有边界捕获的 panic 照常传播。

### 错误边界不捕获什么

与 React 和 Solid 一样，`ErrorBoundary` 捕获响应式图（视图的初次构建、记忆值、副作用、监视和属性绑定）抛出的 panic，这些由 MyGo 按自己的时机运行。它**不**捕获以下位置的 panic：

- 事件处理器（`OnClick`、`OnKey`、`OnPointer`、`OnSubmit`……），
- `Draw` 和 `Measure` 回调，
- 传给 `Context.After` 和 `Context.Post` 的回调。

这些在你的代码要求时运行，可以自己处理错误，或直接恢复 panic。
