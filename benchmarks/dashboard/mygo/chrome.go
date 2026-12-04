package main

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The sidebar's styles.
var (
	sidebarStyle = ui.Style{Width: sidebarWidth, NoShrink: true, Background: col(colSidebarBG)}
	brandStyle   = ui.Style{Direction: s.Horizontal, Align: s.Center, Height: topbarHeight, Padding: s.Pad(0, 0, 0, 20), Gap: 12, NoShrink: true}
	logoStyle    = ui.Style{Width: logoSize, Height: logoSize, Radius: logoRadius, Background: col(colLogo), NoShrink: true}
	brandName    = ui.Style{FontSize: titleFont, FontWeight: s.Semibold, TextColor: col(colCardBG), NoWrap: true}
	navStyle     = ui.Style{Padding: s.Pad(navTop-topbarHeight, navX, 0, navX), Gap: navStride - navHeight, NoShrink: true}
	navItem      = ui.Style{
		Direction: s.Horizontal, Align: s.Center, Gap: 12, Height: navHeight, Padding: s.Pad(0, 12, 0, 16),
		Radius: navRadius, TextColor: col(colSidebarText), NoWrap: true,
		Hover: &ui.Style{Background: col(colNavHover)},
	}
	// The active item keeps its color under the pointer.
	navActive  = navItem.With(ui.Style{Background: col(colNavActive), Hover: &ui.Style{Background: col(colNavActive)}})
	navIconOff = ui.Style{Width: navIcon, Height: navIcon, Radius: 4, Background: col(colNavIcon), NoShrink: true}
	navIconOn  = navIconOff.With(ui.Style{Background: col(colNavIconOn)})
	badgeStyle = ui.Style{
		Direction: s.Horizontal, Align: s.Center, Height: 20, Padding: s.Pad(0, 7), Radius: 10,
		Background: col(colBadgeBG), TextColor: col(colCardBG), FontSize: 12, FontWeight: s.Semibold, NoShrink: true,
	}
	sidebarRule = ui.Style{Height: 1, Background: col(colSidebarRule), NoShrink: true}
	userStyle   = ui.Style{Direction: s.Horizontal, Align: s.Start, Height: windowH - userRuleY - 1, Padding: s.Pad(19, 20, 0, 20), Gap: 12, NoShrink: true}
	userAvatarS = ui.Style{
		Width: userAvatar, Height: userAvatar, Radius: userAvatar / 2, Align: s.Center, Justify: s.Center,
		Background: col(colUser), TextColor: col(colPrimaryText), FontSize: 13, FontWeight: s.Semibold, NoShrink: true,
	}
	userText     = ui.Style{Height: userAvatar, Justify: s.Center}
	userNameS    = ui.Style{TextColor: col(colCardBG), LineHeight: 18.0 / 14, NoWrap: true}
	userRoleS    = ui.Style{FontSize: 12, TextColor: col(colSidebarMuted), LineHeight: 14.0 / 12, NoWrap: true}
	spacerStyle  = ui.Style{Grow: 1}
	topbarAvatar = userAvatarS.With(ui.Style{Width: controlH, Height: controlH, Radius: controlH / 2})
)

// sidebar is the dark sidebar: the brand, the nav items, the user.
func sidebar(d *dashboard) {
	isActive := ui.NewSelector(d.active)
	ui.Column().Style(sidebarStyle).Children(func() {
		ui.Row().Style(brandStyle).Children(func() {
			ui.Box().Style(logoStyle)
			ui.Text(appName).Style(brandName)
		})
		ui.Column().Style(navStyle).Children(func() {
			for i, name := range navItems {
				navButton(d, isActive, i, name)
			}
		})
		ui.Box().Style(spacerStyle)
		ui.Box().Style(sidebarRule)
		ui.Row().Style(userStyle).Children(func() {
			ui.Box().Style(userAvatarS).Children(func() { ui.Text(userInitials) })
			ui.Column().Style(userText).Children(func() {
				ui.Text(userName).Style(userNameS)
				ui.Text(userRole).Style(userRoleS)
			})
		})
	})
}

// navButton is nav item i: its icon, its label and, on one item, the badge.
// A click makes it the active item.
func navButton(d *dashboard, isActive *ui.Selector[int], i int, name string) {
	ui.ButtonBase().Label(name).Style(func() ui.Style {
		if isActive.Is(i) {
			return navActive
		}
		return navItem
	}).OnClick(func() { d.active.Set(i) }).Children(func() {
		ui.Box().Style(func() ui.Style {
			if isActive.Is(i) {
				return navIconOn
			}
			return navIconOff
		})
		ui.Text(name)
		if i == badgeItem {
			ui.Spacer()
			ui.Row().Style(badgeStyle).Children(func() { ui.Text("3") })
		}
	})
}

// The top bar's styles.
var (
	topbarStyle = ui.Style{
		Direction: s.Horizontal, Align: s.Center, Height: topbarHeight, NoShrink: true,
		// The bottom rule's 1 DIP, and as much above, so the controls
		// center on y 32.
		Padding:    s.Pad(1, topbarTitleX-sidebarWidth, 1, topbarTitleX-sidebarWidth),
		Background: col(colTopbarBG),
	}
	bottomRule = ui.Style{Position: s.Absolute, Left: s.Px(0), Right: s.Px(0), Bottom: s.Px(0), Height: 1}
	topRule    = bottomRule.With(ui.Style{Background: col(colRule)})
	titleStyle = ui.Style{Grow: 1, MinWidth: s.Px(0), FontSize: titleFont + 4, FontWeight: s.Semibold, NoWrap: true}
	searchS    = ui.Style{
		Width: searchWidth, Height: controlH, Padding: s.Pad(8, 12), Radius: 8, NoShrink: true,
		Background: col(colInputBG), BorderColor: col(colInputBorder),
	}
	// switchBox is the spec's box of a switch, in which the built-in switch
	// is centered.
	switchBox    = ui.Style{Width: switchW, Height: switchH, Justify: s.Center, NoShrink: true}
	spinnerSlot  = ui.Style{Width: spinnerSize, Height: spinnerSize, NoShrink: true}
	spinnerStyle = ui.Style{Width: spinnerSize, Height: spinnerSize, Radius: spinnerRadius, Background: col(colPrimary)}
	primaryBtn   = ui.Style{
		Direction: s.Horizontal, Align: s.Center, Justify: s.Center, Height: controlH, Padding: s.Pad(0), Radius: 8,
		Background: col(colPrimary), BorderColor: col(colPrimary), TextColor: col(colPrimaryText), FontWeight: s.Medium,
		Shadow: shadowOf(shadowSmall), NoShrink: true,
		Hover:   &ui.Style{Background: col(primaryHover), BorderColor: col(primaryHover)},
		Pressed: &ui.Style{Background: col(primaryHover), BorderColor: col(primaryHover)},
	}
	exportStyle = primaryBtn.With(ui.Style{Width: exportWidth})
	menuPanel   = ui.Style{
		Width: menuWidth, Padding: s.Pad(menuPadding), Radius: 8, Background: col(colCardBG),
		BorderWidth: 1, BorderColor: col(colRule), Shadow: shadowOf(shadowCard),
	}
	menuItem = ui.Style{
		Direction: s.Horizontal, Align: s.Center, Height: menuItemHeight, Padding: s.Pad(0, 12), Radius: 6,
		TextColor: col(colText), NoWrap: true,
		Hover:   &ui.Style{Background: col(colMenuHover)},
		Focused: &ui.Style{Background: col(colMenuHover)},
	}
)

// space is a fixed gap of w DIPs in a row.
func space(w s.Length) { ui.Box().Style(ui.Style{Width: w, NoShrink: true}) }

// topbar is the white bar above the content: the page's title, the search
// input, the live switch with its spinner, the export menu, the avatar.
func topbar(d *dashboard) {
	liveTicker(d)
	ui.Row().Style(topbarStyle).Children(func() {
		ui.Text(func() string { return navItems[d.active.Get()] }).Style(titleStyle)
		ui.TextInput(d.search).Placeholder(searchPlaceholder).Style(searchS)
		space(liveX - searchX - searchWidth)
		ui.Switch(d.live, "").Label(liveLabel).Style(switchBox)
		space(spinnerX - liveX - switchW)
		ui.Box().Style(spinnerSlot).Children(func() {
			ui.Show(d.live, spinner)
		})
		space(exportX - spinnerX - spinnerSize)
		exportMenu(d)
		space(topAvatarX - exportX - exportWidth)
		ui.Box().Style(topbarAvatar).Children(func() { ui.Text(userInitials) })
		ui.Box().Style(topRule)
	})
}

// spinner is the square that turns once a second at a constant speed while
// it shows.
func spinner() {
	turn := ui.Loop(spinnerPeriodMs*time.Millisecond, ui.Linear)
	ui.Box().Style(func() ui.Style {
		return spinnerStyle.With(ui.Style{Pose: s.Pose{Rotate: 360 * turn.Get()}})
	})
}

// liveTicker advances the live tick every 100 ms while the live switch is
// on, on the window's clock, and puts it back to 0 when it goes off. MyGo
// has no repeating timer: each tick schedules the next (Context.After) at
// the interval's next deadline, so the ticks keep their pace.
func liveTicker(d *dashboard) {
	c := ui.Current()
	const every = liveIntervalMs * time.Millisecond
	ui.Watch(d.live.Get, func(live, _ bool) {
		if !live {
			d.tick.Set(0)
			return
		}
		next := c.Now().Add(every)
		var cancel func()
		var step func()
		step = func() {
			d.tick.Update(func(t uint64) uint64 { return t + 1 })
			next = next.Add(every)
			cancel = c.After(next.Sub(c.Now()), step)
		}
		cancel = c.After(every, step)
		ui.OnCleanup(func() { cancel() })
	})
}

// exportMenu is the export button and the menu it opens under it, drawn in
// the window.
func exportMenu(d *dashboard) {
	m := ui.MenuBase(d.menu)
	m.Trigger.Label(exportLabel).Style(exportStyle).Children(func() { ui.Text(exportLabel) })
	m.Popup(func(panel ui.Element) {
		panel.Style(menuPanel)
		for _, label := range menuItems {
			m.Item().Label(label).Style(menuItem).Children(func() { ui.Text(label) })
		}
	})
}
