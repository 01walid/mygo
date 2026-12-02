package mobile

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Switch shows a switch of the system's size and color, turning on: a
// UISwitch on Cupertino, green when on, and Material's, whose knob grows
// as it turns on, on Material. A tap turns it, with a light tap of the
// haptics.
func Switch(c *ui.Context, on *ui.Signal[bool], label string) ui.Element {
	cupertino := Current() == Cupertino
	w, h := float32(51), float32(31)
	onColor := style.RGB(0x34, 0xC7, 0x59)
	if !cupertino {
		w, h = 52, 32
		onColor = style.Palette.Accent
	}
	sw := ui.Box(c).Style(func() ui.Style {
		bg := style.Palette.Border
		if on.Get() {
			bg = onColor
		}
		return ui.Style{Width: style.Px(w), Height: style.Px(h), Radius: h / 2, Background: bg, NoShrink: true,
			Transition: settleTransition()}
	}).Role(ui.RoleSwitch).Label(label).Checked(on).Focusable().OnClick(func() {
		on.Set(!on.Peek())
		mygo.Haptics.Light()
	})
	sw.Children(func() {
		ui.Box(c).Style(func() ui.Style {
			in, d := float32(2), h-4
			if !cupertino {
				d = 16
				if on.Get() {
					d = 24
				}
				in = (h - d) / 2
			}
			x := float32(0)
			if on.Get() {
				x = w - d - 2*in
			}
			return ui.Style{Position: style.Absolute, Left: style.Px(in), Top: style.Px(in), Width: style.Px(d), Height: style.Px(d), Radius: d / 2,
				Background: style.RGB(255, 255, 255), Shadow: style.Shadow{Y: 1, Blur: 3, Color: style.RGBA(0, 0, 0, 0.25)},
				Pose: style.Pose{X: x, Scale: 1}, Transition: settleTransition()}
		})
	})
	return sw
}
