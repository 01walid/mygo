package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

// The chart demo's data: visits of a site by month, from two sources, and
// a temperature through a day.
var (
	chartMonths = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"}
	chartShares = []float64{48, 27, 15, 10}
	chartNames  = []string{"macOS", "Windows", "Linux", "Browsers"}
	chartDay    = time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)
)

// chartData is a chart demo's data, in signals that its marks follow.
type chartData struct {
	search, direct, temps *ui.Signal[[]float64]
}

func newChartData() *chartData {
	return &chartData{
		search: ui.NewSignalFunc([]float64{42, 58, 51, 74, 88, 69}, slices.Equal),
		direct: ui.NewSignalFunc([]float64{18, 22, 30, 26, 35, 41}, slices.Equal),
		temps:  ui.NewSignalFunc([]float64{6, 5, 4.5, 4, 5, 7.5, 10, 12.5, 14, 15, 14.5, 12, 9.5}, slices.Equal),
	}
}

func (d *chartData) shuffle() {
	search, direct, temps := make([]float64, 6), make([]float64, 6), make([]float64, 13)
	for i := range search {
		search[i] = float64(20 + rand.IntN(80))
		direct[i] = float64(10 + rand.IntN(40))
	}
	for i := range temps {
		temps[i] = 4 + 11*math.Sin(float64(i)/12*math.Pi) + rand.Float64()*3
	}
	ui.Batch(func() {
		d.search.Set(search)
		d.direct.Set(direct)
		d.temps.Set(temps)
	})
}

var (
	chartBox   = ui.Style{Width: 440, Height: 200}
	plotStyle  = ui.Style{Width: s.Fill, Height: s.Fill}
	axisLabel  = ui.Style{NoWrap: true, FontSize: 11, TextColor: s.Palette.TextMuted}
	barMove    = &ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond}, Position: true, Size: true}
	barStyle   = ui.Style{Radius: 4, Background: s.Palette.Accent, Transition: barMove}
	legend     = ui.Style{Direction: s.Horizontal, Gap: 14, Padding: s.Pad(0, 0, 8, 0)}
	swatch     = ui.Style{Width: 10, Height: 10, Radius: 3}
	rule       = ui.Style{Background: s.Palette.TextMuted}
	pointStyle = ui.Style{Radius: 5, Background: s.Palette.Accent, BorderWidth: 2, BorderColor: s.Palette.Background}
	tip        = ui.Style{NoWrap: true, FontSize: 12, Padding: s.Pad(3, 8), Radius: 6, Background: s.Palette.Surface,
		BorderWidth: 1, BorderColor: s.Palette.Border}
	donutRow = ui.Style{Direction: s.Horizontal, Width: s.Fill, Height: s.Fill, Gap: 24, Align: s.Center, Justify: s.Center}
	donutMid = ui.Style{Width: s.Fill, Height: s.Fill, Align: s.Center, Justify: s.Center}
	share    = ui.Style{FontSize: 22, FontWeight: s.Bold}
)

func init() {
	demo("chart", func() {
		kind := ui.NewSignal(0)
		d := newChartData()
		ui.Row().Style(ui.Style{Direction: s.Horizontal, Gap: 12}).Children(func() {
			ui.Segmented(kind, "Bars", "Line", "Stacked", "Donut").Label("Chart")
			ui.Show(func() bool { return kind.Get() < 3 }, func() {
				ui.Button("Shuffle").OnClick(d.shuffle)
			})
		})
		ui.Column().Style(chartBox).Children(func() {
			ui.TabPanels(kind, func() { chartBars(d) }, func() { chartLine(d) },
				func() { chartStacked(d) }, func() { chartDonut() })
		})
	})
}

// chartGrid paints a line across the plot at each tick.
func chartGrid(area ui.Element, ticks []chart.Tick) {
	area.Draw(func(p *ui.Painter, r ui.Rect) {
		for _, tick := range ticks {
			y := chart.Y(r, tick.At)
			p.Line(r.X, y, r.X+r.W, y, 1, p.Theme().Border)
		}
	})
}

// chartLabel is the demo's axis labels.
func chartLabel() func(chart.Side, chart.Tick) {
	return func(side chart.Side, tick chart.Tick) { ui.Text(tick.Label).Style(axisLabel) }
}

// chartScale is the y scale of values up to the largest of vs, rounded.
func chartScale(vs []float64) chart.Linear {
	_, hi := chart.Extent(vs...)
	return chart.NewLinear(0, hi).Nice(4)
}

// The bars' scale moves to new data's as the bars, bound to the scale it
// heads for, move with a Transition of the same length; its grid lines and
// the labels of its axis slide along.

func chartBars(d *chartData) {
	x := chart.NewBand(chartMonths...).Padding(0.35, 0.2)
	y := chart.AnimateLinear(func() chart.Linear { return chartScale(d.search.Get()) }, barMove.Animation)
	axes := chart.Axes{Label: chartLabel(), Gap: 6, Ticks: func(side chart.Side) []chart.Tick {
		switch side {
		case chart.Left:
			return y.Ticks(4)
		case chart.Bottom:
			return x.Ticks()
		}
		return nil
	}}
	chart.Plot(axes, func(area ui.Element) {
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			for _, tick := range y.Ticks(4) {
				p.Line(r.X, chart.Y(r, tick.At), r.X+r.W, chart.Y(r, tick.At), 1, p.Theme().Border)
			}
		})
		for i := range chartMonths {
			ui.Box().Style(func() ui.Style {
				return chart.RectStyle(x.Band(i), y.Target().Span(0, d.search.Get()[i])).With(barStyle)
			}).
				Tooltip(func() string { return fmt.Sprintf("%s: %.0f visits", chartMonths[i], d.search.Get()[i]) })
		}
	}).Label("Visits by month").Style(plotStyle)
}

func chartLine(d *chartData) {
	x := chart.NewTime(chartDay, chartDay.Add(24*time.Hour))
	sel := ui.NewSignal(-1)
	xs := make([]float32, 13)
	for i := range xs {
		xs[i] = x.At(chartDay.Add(time.Duration(i) * 2 * time.Hour))
	}
	describe := func(i int) string {
		return fmt.Sprintf("%s: %.1f °C", chartDay.Add(time.Duration(i)*2*time.Hour).Format("15:04"), d.temps.Peek()[i])
	}
	ui.Dynamic(func() {
		temps := d.temps.Get()
		lo, hi := chart.Extent(temps...)
		y := chart.NewLinear(lo, hi).Nice(4)
		ticks := y.Ticks(4)
		ys := make([]float32, len(temps))
		for i, v := range temps {
			ys[i] = y.At(v)
		}
		chart.Plot(chart.Axes{Left: ticks, Bottom: x.Ticks(6), Label: chartLabel(), Gap: 6}, func(area ui.Element) {
			area.Draw(func(p *ui.Painter, r ui.Rect) {
				t := p.Theme()
				for _, tick := range ticks {
					y := chart.Y(r, tick.At)
					p.Line(r.X, y, r.X+r.W, y, 1, t.Border)
				}
				p.FillPath(chart.Area(r, xs, nil, ys, chart.CurveMonotone), t.Accent.Alpha(0.15))
				p.StrokePath(chart.Line(r, xs, ys, chart.CurveMonotone), 2, t.Accent)
			})
			chart.Select(area, chart.Selection{Index: sel, Xs: func() []float32 { return xs }, Label: "Temperature on March 5", Describe: describe})
			ui.Dynamic(func() {
				i := sel.Get()
				if i < 0 {
					return
				}
				chart.RuleX(xs[i], 1).Style(rule)
				chart.Point(xs[i], ys[i], 10, 10).Style(pointStyle)
				h := s.Start
				if xs[i] > 0.5 {
					h = s.End
				}
				chart.Anchor(xs[i], 1, h, s.Start, func() { ui.Text(describe(i)).Style(tip) })
			})
		}).Style(plotStyle)
	})
}

func chartStacked(d *chartData) {
	x := chart.NewBand(chartMonths...).Padding(0.35, 0.2)
	colors := []s.Color{s.Palette.Accent, s.Palette.Accent.Alpha(0.45)}
	names := []string{"Search", "Direct"}
	stacked := ui.NewMemoFunc(func() [][]chart.Segment {
		return chart.Stack([][]float64{d.search.Get(), d.direct.Get()}, chart.StackStandard)
	}, nil)
	ui.Row().Style(legend).Children(func() {
		for s, name := range names {
			ui.Row().Style(row.With(ui.Style{Gap: 6})).Children(func() {
				ui.Box().Style(swatch.With(ui.Style{Background: colors[s]}))
				ui.Text(name).Style(small)
			})
		}
	})
	y := ui.NewMemoFunc(func() chart.Linear {
		hi := 0.0
		for _, seg := range stacked.Get()[1] {
			hi = max(hi, seg.Hi)
		}
		return chart.NewLinear(0, hi).Nice(4)
	}, nil)
	top := ui.NewMemo(func() float64 { ts := y.Get().Ticks(4); return ts[len(ts)-1].Value })
	ui.Dynamic(func() {
		top.Get()
		y := ui.Untrack(y.Peek)
		ticks := y.Ticks(4)
		chart.Plot(chart.Axes{Left: ticks, Bottom: x.Ticks(), Label: chartLabel(), Gap: 6}, func(area ui.Element) {
			chartGrid(area, ticks)
			for s := range names {
				for i := range chartMonths {
					ui.Box().Style(func() ui.Style {
						seg := stacked.Get()[s][i]
						return chart.RectStyle(x.Band(i), y.Span(seg.Lo, seg.Hi)).With(ui.Style{Background: colors[s], Transition: barMove})
					}).Tooltip(func() string {
						seg := stacked.Get()[s][i]
						return fmt.Sprintf("%s, %s: %.0f", chartMonths[i], names[s], seg.Hi-seg.Lo)
					})
				}
			}
		}).Label("Visits by month and source").Style(ui.Style{Width: s.Fill, Grow: 1})
	})
}

func chartDonut() {
	slices := chart.Pie(chartShares, 0.03)
	colors := make([]s.Color, len(slices))
	for i := range colors {
		colors[i] = s.Palette.Accent.Alpha(1 - float32(i)*0.22)
	}
	const inner, outer = 52, 88
	hovered := ui.NewSignal(-1)
	ui.Row().Style(donutRow).Children(func() {
		var ring ui.Element
		ring = ui.Box().Style(ui.Style{Width: 2 * outer, Height: 2 * outer}).Label("Users by platform").
			OnPointerMove(func(x, y float32) {
				i, ok := chart.SliceAt(slices, x-outer, y-outer, inner, outer)
				if !ok {
					i = -1
				}
				hovered.Set(i)
			}).
			OnHover(func(in bool) {
				if !in {
					hovered.Set(-1)
				}
			}).
			Draw(func(p *ui.Painter, r ui.Rect) {
				cx, cy := r.X+r.W/2, r.Y+r.H/2
				for i, s := range slices {
					out := float32(outer - 4)
					if i == hovered.Peek() {
						out = outer
					}
					p.FillPath(chart.Sector(cx, cy, inner, out, s), colors[i])
				}
			}).Children(func() {
			ui.Column().Style(donutMid).Children(func() {
				i := func() int { return max(hovered.Get(), 0) }
				ui.Text(func() string { return fmt.Sprintf("%.0f%%", chartShares[i()]) }).Style(share)
				ui.Text(func() string { return chartNames[i()] }).Style(small)
			})
		})
		ui.Effect(func() {
			hovered.Get()
			ring.Repaint()
		})
		ui.Column().Style(ui.Style{Gap: 6}).Children(func() {
			for i, name := range chartNames {
				ui.Row().Style(row).Children(func() {
					ui.Box().Style(swatch.With(ui.Style{Background: colors[i]}))
					ui.Text(fmt.Sprintf("%s  %.0f%%", name, chartShares[i])).Style(ui.Style{FontSize: 12})
				})
			}
		})
	})
}
