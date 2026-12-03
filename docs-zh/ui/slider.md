# 滑块

<!-- preview slider 180 -->

`ui.Slider` 创建一个滑块，在低值和高值之间设置 `*ui.Signal[float64]`：拖动旋钮或在轨道上按下即可设置；滑块获得键盘焦点时，方向键每次移动范围的二十分之一，Home 和 End 跳到两端。

```go
volume := ui.NewSignal(35.0)

ui.Slider(volume, 0, 100).Label("Volume").Style(ui.Style{Width: 280})
ui.Textf("Volume: %.0f", volume)
```

用户拖动或步进时，滑块直接更新信号。要响应变化，在绑定、`ui.Watch` 或 `ui.Effect` 中读取信号。

## 步进

`ui.StepSlider` 把值设为低值或从低值起算的步长整数倍，刻度少到能分辨时在每个位置画一条刻度线，如同 AppKit 带刻度线的滑块：拖动时吸附到刻度，方向键按步长移动，Home 和 End 跳到两端。

```go
quality := ui.NewSignal(75.0)
ui.StepSlider(quality, 0, 100, 25).Label("Quality").Style(ui.Style{Width: 280})
```

要设置低值和高值两个值，用[范围滑块](range-slider.md)。要输入精确的数值，用[数字输入](number-input.md)或[步进器](stepper.md)。

## 样式

滑块默认高 20 DIP（有刻度线时为 28），宽至少 80 DIP；`Style` 合并到这一外观之上（`Width`、`Grow`），`Disabled` 接受布尔值，或给出它的信号、memo 或函数。要按自己的设计绘制滑块，`ui.SliderBase(value, lo, hi)` 具有指针操作、按键和滑块的角色，但什么都不绘制：根据 `value` 自行绘制（见[自定义控件](custom-widgets.md#headless-bases)）。

## 辅助功能

辅助技术看到一个表示其范围和值的滑块（`ui.RoleSlider`），由 `Label` 命名，可像方向键那样递增和递减。
