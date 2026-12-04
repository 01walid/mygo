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
//	mobile.Wheel(app.size, []string{"S", "M", "L", "XL"})
func Wheel(value *ui.Signal[int], items []string) ui.Element {
	c := ui.Current()
	box := ui.Box().BaseStyle(ui.Style{Height: style.Px(wheelRow * 5), Grow: 1, Overflow: style.Clip}).Role(ui.RoleSlider).Focusable()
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
		ui.Box().Style(ui.Style{Position: style.Absolute, Left: style.Px(4), Right: style.Px(4), Top: style.Px(wheelRow * 2), Height: style.Px(wheelRow),
			Radius: 8, Background: style.Palette.Surface})
		track := ui.Column().Style(func() ui.Style {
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
				ui.Row().Style(ui.Style{Direction: style.Horizontal, Height: style.Px(wheelRow), NoShrink: true, Align: style.Center, Justify: style.Center}).
					OnClick(func() { set(i) }).Children(func() {
					// Only the items near the choice show their text.
					ui.Show(func() bool { return abs(float32(cur()-i)) <= 4 }, func() {
						ui.Text(item).Style(func() ui.Style {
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
// day, which keeps its date, as UIDatePicker's time mode: of 24 hours, or
// of 12 with a wheel of AM and PM, named in the window's language, as the
// user's region writes times (Context.Region), following it as it
// changes.
func TimePicker(value *ui.Signal[time.Time]) ui.Element {
	c := ui.Current()
	hour, minute := ui.NewSignal(value.Peek().Hour()), ui.NewSignal(value.Peek().Minute())
	ui.Watch(value.Get, func(v, _ time.Time) {
		hour.Set(v.Hour())
		minute.Set(v.Minute())
	})
	ui.Watch(func() [2]int { return [2]int{hour.Get(), minute.Get()} }, func(hm, _ [2]int) {
		h, m := hm[0], hm[1]
		v := value.Peek()
		if v.Hour() != h || v.Minute() != m {
			value.Set(time.Date(v.Year(), v.Month(), v.Day(), h, m, v.Second(), v.Nanosecond(), v.Location()))
		}
	})
	h12 := ui.NewMemo(func() bool { return twelveHours(c) })
	return ui.Row().Style(ui.Style{Direction: style.Horizontal, Gap: 4}).Children(func() {
		ui.Dynamic(func() {
			if !h12.Get() {
				Wheel(hour, numbers(0, 23, "%02d")).Label("Hour")
				Wheel(minute, numbers(0, 59, "%02d")).Label("Minute")
				return
			}
			// 12 is the first hour of a half of the day, shown as the
			// wheel's last.
			half := ui.NewSignal((hour.Peek() + 11) % 12)
			pm := ui.NewSignal(hour.Peek() / 12)
			ui.Watch(hour.Get, func(h, _ int) {
				half.Set((h + 11) % 12)
				pm.Set(h / 12)
			})
			ui.Watch(func() int { return (half.Get()+1)%12 + 12*pm.Get() }, func(h, _ int) {
				hour.Set(h)
			})
			am, pmName := i18n.DayPeriods(locale(c), i18n.Abbreviated)
			Wheel(half, numbers(1, 12, "%d")).Label("Hour")
			Wheel(minute, numbers(0, 59, "%02d")).Label("Minute")
			Wheel(pm, []string{am, pmName}).Label("AM/PM")
		})
	})
}

// twelveHours reports whether the user's region writes times of 12 hours,
// with AM and PM, or, where the system says nothing, the window's
// language does.
func twelveHours(c *ui.Context) bool {
	r := c.Region().Get()
	if r.HourCycle != 12 && r.HourCycle != 24 {
		return i18n.HourCycle(locale(c)) == 12
	}
	return r.HourCycle == 12
}

// locale returns the locale times are written in: the window's language
// in the user's region.
func locale(c *ui.Context) string {
	lang := c.Locale()
	if lang == "" {
		lang = "en"
	}
	return c.Region().Get().FormatLocale(lang)
}

// DatePicker shows wheels of month, day and year choosing value's date,
// which keeps its time of day, as UIDatePicker's wheels, the months named
// in the window's language.
func DatePicker(value *ui.Signal[time.Time]) ui.Element {
	c := ui.Current()
	v0 := value.Peek()
	year0 := v0.Year() - 100
	month, day, year := ui.NewSignal(int(v0.Month())-1), ui.NewSignal(v0.Day()-1), ui.NewSignal(v0.Year()-year0)
	ui.Watch(value.Get, func(v, _ time.Time) {
		month.Set(int(v.Month()) - 1)
		day.Set(v.Day() - 1)
		year.Set(v.Year() - year0)
	})
	ui.Watch(func() [3]int { return [3]int{month.Get(), day.Get(), year.Get()} }, func(mdy, _ [3]int) {
		m, d, y := mdy[0], mdy[1], mdy[2]
		v := value.Peek()
		yy, mm := year0+y, time.Month(m+1)
		dd := min(d+1, time.Date(yy, mm+1, 0, 0, 0, 0, 0, v.Location()).Day())
		if v.Year() != yy || v.Month() != mm || v.Day() != dd {
			value.Set(time.Date(yy, mm, dd, v.Hour(), v.Minute(), v.Second(), v.Nanosecond(), v.Location()))
		}
	})
	names := i18n.Months(c.Locale(), i18n.Wide, true)
	return ui.Row().Style(ui.Style{Direction: style.Horizontal, Gap: 4}).Children(func() {
		Wheel(month, names[:]).Label("Month").Style(ui.Style{Grow: 2})
		ui.Dynamic(func() {
			// The days of the month chosen.
			last := time.Date(year0+year.Get(), time.Month(month.Get()+2), 0, 0, 0, 0, 0, time.UTC).Day()
			Wheel(day, numbers(1, last, "%d")).Label("Day")
		})
		Wheel(year, numbers(year0, year0+200, "%d")).Label("Year")
	})
}
