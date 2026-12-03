package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The cards' styles.
var (
	cardStyle = ui.Style{Radius: cardRadius, Background: col(colCardBG), Shadow: shadowOf(shadowCard), NoShrink: true}
	cardTitle = ui.Style{FontSize: titleFont, FontWeight: s.Semibold, LineHeight: 24.0 / titleFont, NoWrap: true}

	kpisStyle = ui.Style{Direction: s.Horizontal, Align: s.Stretch, Height: kpiHeight, Gap: gap, NoShrink: true}
	kpiStyle  = cardStyle.With(ui.Style{Width: s.Px(0), Grow: 1, MinWidth: s.Px(0), Padding: s.Pad(18, cardPadding, 0, cardPadding), Gap: 6})
	kpiLabel  = ui.Style{FontSize: 13, LineHeight: 16.0 / 13, TextColor: col(colMuted), NoWrap: true}
	kpiValueS = ui.Style{FontSize: 24, LineHeight: 32.0 / 24, FontWeight: s.Bold, NoWrap: true}
	deltaUp   = ui.Style{
		Direction: s.Horizontal, Align: s.Center, AlignSelf: s.Start, Height: 22, Padding: s.Pad(0, 8), Radius: 11,
		FontSize: 12, FontWeight: s.Semibold, Background: col(colUpBG), TextColor: col(colUpText), NoWrap: true,
	}
	deltaDown  = deltaUp.With(ui.Style{Background: col(colDownBG), TextColor: col(colDownText)})
	sparkStyle = ui.Style{
		Direction: s.Horizontal, Align: s.End, Gap: sparkStep - sparkBarWidth,
		Position: s.Absolute, Right: s.Px(cardPadding), Bottom: s.Px(20),
	}

	row2Style  = ui.Style{Direction: s.Horizontal, Align: s.Stretch, Height: row2Height, Gap: gap, NoShrink: true}
	chartStyle = cardStyle.With(ui.Style{Width: s.Px(0), Grow: 1, MinWidth: s.Px(0), Padding: s.Pad(16, cardPadding, cardPadding, cardPadding), Gap: plotTop - 264})
	chartHead  = ui.Style{Direction: s.Horizontal, Align: s.Center, Justify: s.SpaceBetween, Height: 32, NoShrink: true}
	segTrack   = ui.Style{Direction: s.Horizontal, Align: s.Center, Padding: s.Pad(2), Radius: 8, Background: col(colSegmentTrack), NoShrink: true}
	segStyle   = ui.Style{
		Direction: s.Horizontal, Align: s.Center, Justify: s.Center, Width: segmentWidth, Height: segmentHeight, Radius: 6,
		FontSize: 13, FontWeight: s.Semibold, TextColor: col(colMuted), NoWrap: true, NoShrink: true,
		Hover:   &ui.Style{TextColor: col(colText)},
		Checked: &ui.Style{Background: col(colCardBG), TextColor: col(colText), Shadow: shadowOf(shadowSmall)},
	}
	plotStyle = ui.Style{Direction: s.Horizontal, Align: s.Stretch, Height: plotBottom - plotTop, Overflow: s.Clip, NoShrink: true}
	gridStyle = ui.Style{Position: s.Absolute, Left: s.Px(0), Right: s.Px(0), Height: 1, Background: col(colGrid)}
	slotStyle = ui.Style{Width: chartSlot, NoShrink: true}
	barStyle  = ui.Style{Position: s.Absolute, Bottom: s.Px(0), Corners: s.Round(4, 4, 0, 0), Background: col(colBar)}
	prevStyle = barStyle.With(ui.Style{Left: s.Px(3), Width: 8, Background: col(colBarPrevious)})

	filtersStyle = cardStyle.With(ui.Style{Width: filtersWidth, Padding: s.Pad(cardPadding)})
	checkStyle   = ui.Style{
		// The built-in box is 16 DIPs: 1 DIP in, it is centered where
		// the spec's 18 DIP box is, and its label starts at x 968.
		AlignSelf: s.Start, Height: checkStride, Padding: s.Pad(0, 0, 0, 1), Gap: 11, LineHeight: 20.0 / fontSize,
	}
	compareRow  = ui.Style{Direction: s.Horizontal, Align: s.Center, Justify: s.SpaceBetween, Height: 28, NoShrink: true}
	actionsRow  = ui.Style{Direction: s.Horizontal, Align: s.Center, Justify: s.End, Height: controlH, Gap: applyX - resetX - buttonWidth, NoShrink: true}
	secondaryBt = ui.Style{
		Width: buttonWidth, Height: controlH, Padding: s.Pad(0), Radius: 8, FontWeight: s.Medium,
		Background: col(colSecondaryBG), BorderColor: col(colSecondaryBdr), NoShrink: true,
	}
	applyStyle = primaryBtn.With(ui.Style{Width: buttonWidth})
)

// gapBox is a fixed gap of h DIPs in a column.
func gapBox(h s.Length) { ui.Box().Style(ui.Style{Height: h, NoShrink: true}) }

// overview is the overview page: the metric cards, the chart and filter
// cards, and the orders.
func overview(d *dashboard) {
	ui.Column().Style(pageStyle).Children(func() {
		ui.Row().Style(kpisStyle).Children(func() {
			for k := range kpis {
				metricCard(d, k)
			}
		})
		ui.Row().Style(row2Style).Children(func() {
			revenueChart(d)
			filterCard(d)
		})
		ordersCard(d)
	})
}

// metricCard is metric card k: its value follows the live tick.
func metricCard(d *dashboard, k int) {
	m := kpis[k]
	ui.Column().Style(kpiStyle).Children(func() {
		ui.Text(m.label).Style(kpiLabel)
		ui.Text(func() string { return kpiValue(k, d.tick.Get()) }).Style(kpiValueS)
		delta := deltaUp
		if !m.up {
			delta = deltaDown
		}
		ui.Row().Style(delta).Children(func() { ui.Text(m.delta) })
		ui.Row().Style(sparkStyle).Children(func() {
			for _, h := range m.spark {
				ui.Box().Style(ui.Style{Width: sparkBarWidth, Height: s.Length(h), Radius: 2, Background: col(colSpark)})
			}
		})
	})
}

// revenueChart is the chart card: the title, the segmented control and the
// plot, whose bars follow the segment and compare.
func revenueChart(d *dashboard) {
	ui.Column().Style(chartStyle).Children(func() {
		ui.Row().Style(chartHead).Children(func() {
			ui.Text(chartTitle).Style(cardTitle)
			seg := ui.SegmentedBase(d.segment)
			seg.Group.Label("Period").Style(segTrack).Children(func() {
				for _, name := range segments {
					seg.Segment().Label(name).Style(segStyle).Children(func() { ui.Text(name) })
				}
			})
		})
		ui.Row().Style(plotStyle).Children(func() {
			for _, y := range gridLines {
				ui.Box().Style(gridStyle.With(ui.Style{Top: s.Px(y - plotTop)}))
			}
			for i := range chartBars {
				plotSlot(d, i)
			}
		})
	})
}

// plotSlot is slot i of the plot: the previous period's bar, shown with
// compare, and the bar of the chosen series.
func plotSlot(d *dashboard, i int) {
	ui.Box().Style(slotStyle).Children(func() {
		ui.Box().Hidden(func() bool { return !d.compare.Get() }).Style(func() ui.Style {
			return prevStyle.With(ui.Style{Height: s.Length(previousHeight(d.segment.Get(), i))})
		})
		ui.Box().Style(func() ui.Style {
			h := s.Length(barHeight(d.segment.Get(), i))
			if d.compare.Get() {
				return barStyle.With(ui.Style{Left: s.Px(13), Width: 8, Height: h})
			}
			return barStyle.With(ui.Style{Left: s.Px(4), Width: 17, Height: h})
		})
	})
}

// filterCard is the filter card: a check box per status, the compare
// switch, and Reset and Apply.
func filterCard(d *dashboard) {
	ui.Column().Style(filtersStyle).Children(func() {
		ui.Text(filtersTitle).Style(cardTitle)
		gapBox(checkTop - 216 - cardPadding - 24)
		for k, st := range statusAll {
			ui.Checkbox(d.shown[k], st.label()).Style(checkStyle)
		}
		gapBox(compareY - checkTop - 4*checkStride)
		ui.Row().Style(compareRow).Children(func() {
			ui.Text(compareLabel).Style(ui.Style{LineHeight: 20.0 / fontSize, NoWrap: true})
			ui.Switch(d.compare, "").Label(compareLabel).Style(switchBox)
		})
		ui.Spacer()
		ui.Row().Style(actionsRow).Children(func() {
			ui.Button(resetLabel).Style(secondaryBt).OnClick(d.reset)
			ui.PrimaryButton(applyLabel).Style(applyStyle)
		})
	})
}
