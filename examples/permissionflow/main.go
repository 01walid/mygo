// Permissionflow lists the permissions the system keeps for apps, with
// their status, and asks for them: with the system's prompt, or by
// guiding the user to System Settings, where a panel under its window
// holds the app to drag into the list (plugins/permissionflow).
//
//	go run ./examples/permissionflow
//
// Run from a terminal, macOS gives the permissions to the terminal: build
// the app (go run ./cmd/mygo build examples/permissionflow) to see them
// given to it.
package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/permissionflow"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// row is a permission the system has, and what is known of it.
type row struct {
	p     permissionflow.Permission
	state *ui.Signal[rowState]
}

// rowState is what is known of a permission: its status, the error
// asking for it ended with, and whether it is being asked for.
type rowState struct {
	status permissionflow.Status
	err    error
	busy   bool
}

func newRow(p permissionflow.Permission, s permissionflow.Status) *row {
	return &row{p: p, state: ui.NewSignal(rowState{status: s})}
}

// model is the state the window shows, and how it reaches the system,
// which the test replaces.
type model struct {
	rows    []*row
	request func(permissionflow.Permission)
	guide   func(permissionflow.Permission)
}

var (
	fill    = ui.Style{Width: s.Fill, Height: s.Fill}
	header  = ui.Style{Padding: s.Pad(16, 16, 8, 16), Gap: 4}
	title   = ui.Style{FontSize: 20, FontWeight: s.Bold}
	muted   = ui.Style{TextColor: s.Palette.TextMuted}
	list    = ui.Style{Padding: s.Pad(0, 16, 16, 16), Gap: 8}
	card    = ui.Style{Direction: s.Horizontal, Gap: 12, Padding: s.Pad(10, 12), Align: s.Center, Radius: 8, Background: s.Palette.Surface, BorderWidth: 1, BorderColor: s.Palette.Border}
	name    = ui.Style{FontWeight: s.Bold}
	empty   = ui.Style{Grow: 1, Align: s.Center, Justify: s.Center}
	details = ui.Style{Grow: 1, Gap: 2}
)

func (m *model) view(c *ui.Context) {
	ui.Column(c).Style(fill).Children(func() {
		ui.Column(c).Style(header).Children(func() {
			ui.Text(c, "Permissions").Style(title)
			ui.Text(c, "Request asks with the system's prompt. Guide opens the system's settings, with the app to drag where they take it.").Style(muted)
		})
		if len(m.rows) == 0 {
			ui.Column(c).Style(empty).Children(func() {
				ui.Text(c, "This system keeps none of these permissions for apps.").Style(muted)
			})
			return
		}
		ui.ScrollView(c).Style(ui.Style{Grow: 1}).Children(func() {
			ui.Column(c).Style(list).Children(func() {
				for _, r := range m.rows {
					m.rowView(c, r)
				}
			})
		})
	})
}

func (m *model) rowView(c *ui.Context, r *row) {
	ui.Row(c).Style(card).Children(func() {
		ui.Column(c).Style(details).Children(func() {
			ui.Text(c, r.p.Title()).Style(name)
			status := ui.Text(c, func() string {
				if s := r.state.Get(); s.err != nil {
					return s.err.Error()
				}
				return r.state.Get().status.String()
			})
			status.Style(func() ui.Style {
				st := r.state.Get()
				color := s.Palette.TextMuted
				switch {
				case st.err != nil:
					color = s.Palette.Danger
				case st.status == permissionflow.Granted:
					color = s.Palette.Success
				}
				return ui.Style{FontSize: 12, TextColor: color}
			})
		})
		off := func() bool { s := r.state.Get(); return s.status == permissionflow.Granted || s.busy }
		ask := func(fn func(permissionflow.Permission)) func() {
			return func() {
				r.state.Update(func(s rowState) rowState { s.busy = true; return s })
				fn(r.p)
			}
		}
		ui.Button(c, "Request").Label("Request " + r.p.Title()).Key(string(r.p) + "-request").Disabled(off).OnClick(ask(m.request))
		ui.PrimaryButton(c, "Guide").Label("Guide to " + r.p.Title()).Key(string(r.p) + "-guide").Disabled(off).OnClick(ask(m.guide))
	})
}

// refresh checks every permission again.
func (m *model) refresh() {
	for _, r := range m.rows {
		status, err := permissionflow.Check(r.p)
		r.state.Update(func(s rowState) rowState { s.status, s.err = status, err; return s })
	}
}

func main() {
	m := &model{}
	for _, p := range permissionflow.All() {
		if _, err := permissionflow.Check(p); !errors.Is(err, errors.ErrUnsupported) {
			m.rows = append(m.rows, newRow(p, permissionflow.NotDetermined))
		}
	}
	// done ends a request or a guide: it shows the status, or the error.
	done := func(p permissionflow.Permission, err error) {
		mygo.RunOnMain(func() {
			m.refresh()
			for _, r := range m.rows {
				if r.p == p {
					r.state.Update(func(s rowState) rowState {
						s.busy = false
						if err != nil && !errors.Is(err, context.DeadlineExceeded) {
							s.err = err
						}
						return s
					})
				}
			}
		})
	}
	m.request = func(p permissionflow.Permission) {
		go func() {
			_, err := permissionflow.Request(context.Background(), p)
			done(p, err)
		}()
	}
	m.guide = func(p permissionflow.Permission) {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
			defer cancel()
			_, err := permissionflow.Guide(ctx, p, permissionflow.GuideOptions{})
			done(p, err)
		}()
	}
	mygo.App.WhenReady(func() {
		m.refresh()
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Permissions",
			Width:   520,
			Height:  640,
			Content: ui.View(m.view),
		})
		// The user changes them in the system's settings meanwhile.
		go func() {
			for range time.Tick(time.Second) {
				mygo.RunOnMain(m.refresh)
			}
		}()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
