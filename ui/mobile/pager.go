package mobile

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PageView shows one of count pages at a time, page, which a finger swipes
// between, as UIPageViewController and ViewPager do, one page a throw.
// Only the pages next to the one shown are made. It grows in its parent:
// size it with its Style.
//
//	mobile.PageView(c, app.page, 3, func(c *ui.Context, i int) { pages[i](c) })
func PageView(c *ui.Context, page *ui.Signal[int], count int, build func(c *ui.Context, i int)) ui.Element {
	box := ui.Box(c).BaseStyle(ui.Style{Grow: 1, Overflow: style.Clip}).Role(ui.RoleGroup)
	if count <= 0 {
		return box
	}
	at := func() int { return max(0, min(page.Get(), count-1)) }
	d := newDrag(c, style.Horizontal)
	box.Children(func() {
		track := ui.Row(c).Style(func() ui.Style {
			return ui.Style{Direction: style.Horizontal, Position: style.Absolute, Left: style.Px(0), Top: style.Px(0), Bottom: style.Px(0),
				Width: style.Percent(float32(count) * 100),
				Pose:  style.Pose{X: d.at.Get(), XPercent: -100 * float32(at()) / float32(count), Scale: 1}, Transition: d.transition()}
		})
		d.on(track)
		d.bounds = func() (float32, float32) {
			w, p := box.Bounds().W, float32(ui.Untrack(at))
			return -float32(count-1-int(p)) * w, p * w
		}
		d.release = func(pos, velocity float32) {
			w := box.Bounds().W
			if w <= 0 {
				return
			}
			p := ui.Untrack(at)
			switch to := pos + throw(velocity); {
			case to < -w/2:
				p++
			case to > w/2:
				p--
			}
			page.Set(max(0, min(p, count-1)))
		}
		track.Children(func() {
			for i := range count {
				ui.Box(c).Style(ui.Style{Width: style.Percent(100 / float32(count)), Height: style.Fill, NoShrink: true}).Children(func() {
					ui.Show(c, func() bool { p := at(); return i >= p-1 && i <= p+1 }, func() { build(c, i) })
				})
			}
		})
	})
	return box
}

// PageDots shows which of count pages is chosen, as UIPageControl does.
func PageDots(c *ui.Context, page *ui.Signal[int], count int) ui.Element {
	return ui.Row(c).Style(ui.Style{Gap: 8, Justify: style.Center, Padding: style.Pad(8)}).Children(func() {
		for i := range count {
			ui.Box(c).Style(func() ui.Style {
				color := style.Palette.TextMuted.Alpha(0.35)
				if page.Get() == i {
					color = style.Palette.Text
				}
				return ui.Style{Width: style.Px(7), Height: style.Px(7), Radius: 3.5, Background: color}
			})
		}
	})
}
