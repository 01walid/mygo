package mobile

import (
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const wheelRow = 36

// Wheel shows a wheel of items a finger spins to choose one, as
// UIPickerView, choosing value's item, with a tick of the haptics as the
// choice changes.
//
//	mobile.Wheel(c, app.size, []string{"S", "M", "L", "XL"})
func Wheel(c *ui.Context, value *ui.Signal[int], items []string) ui.Element {
	box := ui.Box(c).BaseStyle(ui.Style{Height: style.Px(wheelRow * 5), Grow: 1, Overflow: style.Clip}).Role(ui.RoleSlider).Focusable()
	n := len(items)
	if n == 0 {
		return box
	}
	cur := func() int { return max(0, min(value.Get(), n-1)) }
	set := func(i int) {
		i = max(0, min(i, n-1))
		if i != value.Peek() {
			value.Set(i)
			mygo.Haptics.Selection()
		}
	}
	box.OnKey(func(k ui.KeyEvent) bool {
		switch k.Key {
		case ui.KeyUp:
			set(ui.Untrack(cur) - 1)
		case ui.KeyDown:
			set(ui.Untrack(cur) + 1)
		default:
			return false
		}
		return true
	})
	d := newDrag(c, style.Vertical)
	box.Children(func() {
		// The band of the choice.
		ui.Box(c).Style(ui.Style{Position: style.Absolute, Left: style.Px(4), Right: style.Px(4), Top: style.Px(wheelRow * 2), Height: style.Px(wheelRow),
			Radius: 8, Background: style.Palette.Surface})
		track := ui.Column(c).Style(func() ui.Style {
			return ui.Style{Position: style.Absolute, Left: style.Px(0), Right: style.Px(0), Top: style.Px(wheelRow * 2),
				Pose: style.Pose{Y: -float32(cur())*wheelRow + d.at.Get(), Scale: 1}, Transition: d.transition()}
		})
		d.on(track)
		d.bounds = func() (float32, float32) {
			at := float32(ui.Untrack(cur)) * wheelRow
			return -float32(n-1)*wheelRow + at, at
		}
		d.release = func(pos, velocity float32) {
			at := float32(ui.Untrack(cur))*wheelRow - pos - throw(velocity)
			set(int(at/wheelRow + 0.5))
		}
		track.Children(func() {
			for i, item := range items {
				ui.Row(c).Style(ui.Style{Direction: style.Horizontal, Height: style.Px(wheelRow), NoShrink: true, Align: style.Center, Justify: style.Center}).
					OnClick(func() { set(i) }).Children(func() {
					// Only the items near the choice show their text.
					ui.Show(c, func() bool { return abs(float32(cur()-i)) <= 4 }, func() {
						ui.Text(c, item).Style(func() ui.Style {
							dist := abs(float32(cur() - i))
							return ui.Style{NoWrap: true, TextColor: style.Palette.Text.Alpha(max(0.2, 1-dist*0.35))}
						})
					})
				})
			}
		})
	})
	return box
}

// numbers returns the labels of the numbers from lo to hi, formatted.
func numbers(lo, hi int, format string) []string {
	out := make([]string, 0, hi-lo+1)
	for i := lo; i <= hi; i++ {
		out = append(out, fmt.Sprintf(format, i))
	}
	return out
}

// TimePicker shows wheels of hours and minutes choosing value's time of
// day, which keeps its date, as UIDatePicker's time mode, of 24 hours.
func TimePicker(c *ui.Context, value *ui.Signal[time.Time]) ui.Element {
	hour, minute := ui.NewSignal(value.Peek().Hour()), ui.NewSignal(value.Peek().Minute())
	ui.Effect(func() {
		v := value.Get()
		hour.Set(v.Hour())
		minute.Set(v.Minute())
	})
	ui.Effect(func() {
		h, m := hour.Get(), minute.Get()
		ui.Untrack(func() struct{} {
			v := value.Peek()
			if v.Hour() != h || v.Minute() != m {
				value.Set(time.Date(v.Year(), v.Month(), v.Day(), h, m, v.Second(), v.Nanosecond(), v.Location()))
			}
			return struct{}{}
		})
	})
	return ui.Row(c).Style(ui.Style{Direction: style.Horizontal, Gap: 4}).Children(func() {
		Wheel(c, hour, numbers(0, 23, "%02d")).Label("Hour")
		Wheel(c, minute, numbers(0, 59, "%02d")).Label("Minute")
	})
}

// DatePicker shows wheels of month, day and year choosing value's date,
// which keeps its time of day, as UIDatePicker's wheels, the months named
// in the window's language.
func DatePicker(c *ui.Context, value *ui.Signal[time.Time]) ui.Element {
	v0 := value.Peek()
	year0 := v0.Year() - 100
	month, day, year := ui.NewSignal(int(v0.Month())-1), ui.NewSignal(v0.Day()-1), ui.NewSignal(v0.Year()-year0)
	ui.Effect(func() {
		v := value.Get()
		month.Set(int(v.Month()) - 1)
		day.Set(v.Day() - 1)
		year.Set(v.Year() - year0)
	})
	ui.Effect(func() {
		m, d, y := month.Get(), day.Get(), year.Get()
		ui.Untrack(func() struct{} {
			v := value.Peek()
			yy, mm := year0+y, time.Month(m+1)
			dd := min(d+1, time.Date(yy, mm+1, 0, 0, 0, 0, 0, v.Location()).Day())
			if v.Year() != yy || v.Month() != mm || v.Day() != dd {
				value.Set(time.Date(yy, mm, dd, v.Hour(), v.Minute(), v.Second(), v.Nanosecond(), v.Location()))
			}
			return struct{}{}
		})
	})
	names := i18n.Months(c.Locale(), i18n.Wide, true)
	return ui.Row(c).Style(ui.Style{Direction: style.Horizontal, Gap: 4}).Children(func() {
		Wheel(c, month, names[:]).Label("Month").Style(ui.Style{Grow: 2})
		ui.Dynamic(c, func() {
			// The days of the month chosen.
			last := time.Date(year0+year.Get(), time.Month(month.Get()+2), 0, 0, 0, 0, 0, time.UTC).Day()
			Wheel(c, day, numbers(1, last, "%d")).Label("Day")
		})
		Wheel(c, year, numbers(year0, year0+200, "%d")).Label("Year")
	})
}
