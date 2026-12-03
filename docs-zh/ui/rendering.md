# 渲染

MyGo 在 GPU 上绘制：macOS 和 iOS 上用 Metal，Windows 上用 Direct3D 11（没有可用的 GPU 驱动时用 Windows 的软件渲染器 WARP），Linux（在 GTK 的 `GtkGLArea` 中）和 Android 上用 OpenGL，[浏览器](browsers.md)中用 WebGL 2，使用与 Linux 相同的着色器。圆角矩形、边框、渐变和阴影在着色器中根据到边缘的距离解析计算，因此在任何缩放下都保持清晰；文本从字形图集渲染，只上传新的字形。

## GPU 和 CPU 渲染器

只要可用，每个窗口都在 GPU 上绘制。在 Linux 上，第一个原生 UI 窗口会加载 OpenGL（Mesa 大约占用 50 MB 常驻内存）。在 OpenGL 无法用硬件运行的环境中，如虚拟机或没有设置 `GALLIUM_DRIVER=d3d12` 的 WSL，Linux 会回退到 CPU 渲染器（`internal/raster`）：它在多个核心上只重绘受损区域，并把这些脏矩形交给合成器。

环境变量：

- `MYGO_GPU=0` 在所有平台上强制使用 CPU 渲染器。
- `MYGO_GPU=1` 在 Linux 上即使是软件驱动也强制使用 OpenGL。

## 局部更新和空闲窗口

每一帧构建一个保留的 `scene.Scene`：干净的子树复制它之前的操作（`Reused`），按整设备像素移动的子树复制并平移它的操作（`Moved`），`scene.Differ` 计算受损矩形，让 GPU 和 CPU 渲染器都只重绘变化的部分。

只有某些事情把窗口标脏时，它才绘制一帧：用户输入、信号更新、`Context.Post`、`Context.After`、进行中的过渡或 `Painter.AnimationFrame`。空闲的窗口什么都不绘制。

在 macOS 上播放动画时，窗口保留三个 drawable，使 120 Hz 显示器不会因等待缓冲区而卡顿（动画期间每像素大约 4 字节，空闲时释放）。

要查看每帧的工作（绘制、复用、移动、塑形的节点数以及运行的绑定数），打开[检查器](inspector.md#performance-and-issues)的 **Performance** 标签页，或在测试中读取 `Tester.Stats()`。（按帧记录挂钟时间的 `MYGO_FRAME_STATS` 日志尚未接入 1.0 引擎。）

## 无窗口渲染和视频渲染

- `ui.Render(view, width, height, scale)` 挂载一个视图，在 CPU 上渲染一帧，并返回 `*image.RGBA`。
- `ui.NewRecorder(view, ui.RecorderOptions{...})` 在明确的时间戳上逐帧驱动保留式视图，用于在屏幕外以 GPU 或 CPU 编码视频（`plugins/render` 使用它）。

## 帧节奏

连续的帧，如过渡或 `Painter.AnimationFrame`，按显示器的刷新率控制节奏（例如在 120 Hz 显示器上为 120 fps）。设置 `MYGO_UNCAPPED=1` 可在不等待显示同步的情况下呈现帧，用于测量帧的余量或尽量降低延迟。不限帧率时，只有在有内容播放动画或请求帧时才绘制；空闲窗口仍然什么都不绘制。

| 平台 | 不限帧率（`MYGO_UNCAPPED=1`） |
|---|---|
| Windows | 在支持的情况下允许交换链撕裂（`DXGI_FEATURE_PRESENT_ALLOW_TEARING`），并以同步间隔 0 呈现（窗口调整大小期间回退到按节奏呈现，以免 DWM 卡住）。 |
| macOS | 关闭 `CAMetalLayer.displaySyncEnabled`，并在下一轮运行循环中安排下一帧；窗口服务器仍每次刷新合成一次，不会撕裂。 |
| Linux | 立即运行 GTK 的帧时钟，并在 X11 上把 GLX 交换间隔设为 0（Wayland 的 EGL 本来就以 0 交换）。会给窗口控制节奏的合成器仍会这样做。 |
| 浏览器 | 忽略：`requestAnimationFrame` 始终按显示器控制节奏。 |

在 [`plugins/game`](../plugins/game.md) 中，`game.View` 的固定模拟步长与显示器帧率或不限的帧率无关。
