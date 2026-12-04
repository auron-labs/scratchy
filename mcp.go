package main

import (
	"context"

	"github.com/auron-labs/mygo-framework/v2/jobs"
	"github.com/auron-labs/mygo-framework/v2/state"

	mygomcp "github.com/auron-labs/mygo-framework/v2/mygomcp"
	"github.com/auron-labs/mygo-framework/v2/onevra/shells/plain"
	"github.com/egoist/mygo/ui"
)

func nativeFixture() mygomcp.Fixture {
	return mygomcp.Fixture{
		Name: appName, Width: panelWidth, Height: panelHeight,
		Factory: func() (func(*ui.Context), func(), error) {
			manager := jobs.New(context.Background())
			// The harness never persists preferences.
			cell := state.NewCell(preferences{Tabs: []tab{{ID: 1}}, ActiveTab: 1, Hotkey: defaultHotkey, Theme: themeScratchyDark})
			saver := state.Autosave(cell, saveDelay, func(context.Context, preferences) error { return nil })
			s := &screen{prefs: cell, saver: saver, jobs: manager}
			cleanup := func() {
				_ = saver.Close(context.Background())
				_ = manager.Shutdown(context.Background())
			}
			return func(c *ui.Context) { c.SetTheme(scratchyTheme(c)); s.harnessView(c) }, cleanup, nil
		},
	}
}

// harnessView builds the panel without a shell, which draws the tab bar in a
// header over the content.
func (s *screen) harnessView(c *ui.Context) {
	ui.Column(c).Fill().Children(func() {
		s.view(c)
		ui.Row(c).Absolute().Top(0).Left(0).Right(0).Height(plain.HeaderHeight(c)).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Grow(1).Children(func() { s.tabBar(c) })
			s.tabActions(c)
		})
	})
}
