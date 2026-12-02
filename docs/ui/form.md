# Form

<!-- preview form 340 -->

Not yet in 1.0.

Until `Form`, `Field`, and `Fieldset` return, pair a `ui.Text` label with
its control in a `ui.Row` or `ui.Column`, and name the control with
`Label` for assistive technology:

```go
ui.Column().Style(ui.Style{Gap: 4}).Children(func() {
	ui.Text("Email").Style(ui.Style{FontSize: 12, TextColor: s.Palette.TextMuted})
	ui.TextInput(email).Label("Email")
})
```
