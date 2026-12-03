package main

import (
	"fmt"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	glassArea  = ui.Style{Height: 420, Radius: 12, Overflow: s.Clip, BorderWidth: 1, BorderColor: s.Palette.Border}
	glassPhoto = ui.Style{Width: 180, Height: 96, Radius: 12, NoShrink: true}
	glassBar   = ui.Style{Direction: s.Horizontal, Position: s.Absolute, Top: s.Px(12), Left: s.Px(12), Right: s.Px(12),
		Padding: s.Pad(6, 8), Gap: 6, Align: s.Center, Radius: 26}
	glassButton = ui.Style{Width: 40, Height: 40, Radius: 20, Align: s.Center, Justify: s.Center, FontSize: 18}
	glassDone   = ui.Style{Padding: s.Pad(8, 16), Radius: 20, FontWeight: s.Bold, TextColor: s.Palette.AccentText}
	glassEdge   = ui.Style{Position: s.Absolute, Top: s.Px(0), Left: s.Px(0), Right: s.Px(0)}
	glassLens   = ui.Style{Position: s.Absolute, Left: s.Px(0), Top: s.Px(0), Width: 110, Height: 110, Radius: 55}
	glassPane   = ui.Style{Width: 76, Height: 44, Align: s.Center, Justify: s.Center}
	glassTiles  = []s.Color{s.Hex("#ef4444"), s.Hex("#f59e0b"), s.Hex("#10b981"), s.Hex("#06b6d4"), s.Hex("#6366f1"), s.Hex("#ec4899")}
	// progressive fades a blur out down the bar.
	progressive = &ui.LinearGradient{From: s.RGB(0, 0, 0), To: s.Transparent, Angle: 180, Start: 0.3, End: 1}
)

// glassPage shows the glass plugin's Liquid Glass: panes merging, a
// toolbar over content scrolling under it, and a lens to drag.
func (g *gallery) glassPage() {
	c := ui.Current()
	look, edge := ui.NewSignal(0), ui.NewSignal(0)
	lens := ui.NewSignal(ui.Point{X: 240, Y: 170})
	material := func() glass.Style {
		if look.Get() == 1 {
			return glass.Clear
		}
		return glass.Regular
	}
	ui.Text("The glass plugin's Liquid Glass, a material, as macOS draws it: what is under it shows through, frosted and bent along its edges. Scroll under the toolbar, and drag the lens.").Style(muted)
	ui.Row().Style(wrapRow.With(ui.Style{Align: s.Center})).Children(func() {
		ui.Segmented(look, "Regular", "Clear").Label("Glass")
		ui.Segmented(edge, "Glass bar", "Soft edge", "Hard edge", "Progressive blur").Label("Under the toolbar")
	})
	// Panes that nearly touch merge into one surface, as AppKit's
	// NSGlassEffectContainerView's do.
	ui.Text("Panes that nearly touch merge into one surface.").Style(muted)
	group := glass.NewGroup(glass.Group{Radius: 22})
	group.Style(ui.Style{Gap: 6, Align: s.Start}).Children(func() {
		for _, label := range []string{"Cut", "Copy", "Paste"} {
			group.Pane(ui.Box().Style(glassPane).Children(func() { ui.Text(label) }))
		}
	})
	ui.Box().Style(glassArea).Children(func() {
		// What shows through: photos and text, which start below the
		// toolbar and scroll under it, with the scroll bar below what
		// floats over the content.
		ui.ScrollView().Style(ui.Style{Width: s.Fill, Height: s.Fill, Padding: s.Pad(76, 16, 16, 16), Gap: 12}).
			ScrollbarInsets(s.Pad(64, 0, 0, 0)).Children(func() {
			for i := range 12 {
				a, b := glassTiles[i%len(glassTiles)], glassTiles[(i+2)%len(glassTiles)]
				ui.Row().Style(ui.Style{Direction: s.Horizontal, Gap: 14}).Children(func() {
					ui.Box().Style(glassPhoto.With(ui.Style{Gradient: &ui.LinearGradient{From: a, To: b, Angle: 135}}))
					ui.Column().Style(ui.Style{Grow: 1, Gap: 4}).Children(func() {
						ui.Text(fmt.Sprintf("Photo %d", i+1)).Style(ui.Style{FontWeight: s.Bold})
						ui.Text("Glass bends the light along its rim, and frosts what is under its middle.").Style(muted)
					})
				})
			}
		})
		// Over the content, as macOS's scroll edge, a scroll edge fading it
		// into the background or frosting it, or a blur, the stronger the
		// nearer the top; or none, under a toolbar of glass.
		ui.Box().Style(func() ui.Style {
			h := []float32{0, 74, 64, 88}[edge.Get()]
			return glassEdge.With(ui.Style{Height: s.Px(h), Invisible: h == 0})
		}).IgnoreInput(true).MaterialFunc(func() ui.Material {
			switch edge.Get() {
			case 1:
				return glass.ScrollEdge{}
			case 2:
				return glass.ScrollEdge{Hard: true}
			case 3:
				return glass.Blur{Radius: 6, Mask: progressive}
			}
			return nil
		})
		ui.Row().Style(glassBar).MaterialFunc(func() ui.Material {
			if edge.Get() == 0 {
				return glass.Glass{Style: material()}
			}
			return nil
		}).Children(func() {
			for _, ic := range []*ui.SVG{chevronIcon, starIcon, checkIcon} {
				ui.Box().Style(glassButton).Role(ui.RoleButton).Focusable().Label("Tool").
					MaterialFunc(func() ui.Material { return glass.Glass{Style: material(), Interactive: true} }).
					OnClick(func() { c.Toast("Clicked") }).
					Children(func() { ui.Icon(ic) })
			}
			ui.Spacer()
			ui.Row().Style(glassDone).Role(ui.RoleButton).Focusable().
				MaterialFunc(func() ui.Material {
					return glass.Glass{Style: material(), Tint: s.Palette.Accent, Interactive: true}
				}).
				OnClick(func() { c.Toast("Done") }).
				Children(func() { ui.Text("Done") })
		})
		// A lens to drag over what is under it.
		ui.Box().Style(glassLens).Label("Lens").
			MaterialFunc(func() ui.Material { return glass.Glass{Style: material(), Interactive: true} }).
			Draggable(lens, ui.DraggableOptions{Bounds: &ui.Rect{W: 600, H: 300}})
	})
}
