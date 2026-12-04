package main

import (
	"context"

	"github.com/auron-labs/mygo-framework/v2/jobs"
	"github.com/auron-labs/mygo-framework/v2/state"

	mygomcp "github.com/auron-labs/mygo-framework/v2/mygomcp"
	"github.com/auron-labs/mygo-framework/v2/onevra/theme"
	"github.com/egoist/mygo/ui"
)

func nativeFixture() mygomcp.Fixture {
	return mygomcp.Fixture{
		Name: appName, Width: panelWidth, Height: panelHeight,
		Factory: func() (func(*ui.Context), func(), error) {
			manager := jobs.New(context.Background())
			// The harness never persists preferences.
			cell := state.NewCell(preferences{})
			saver := state.Autosave(cell, saveDelay, func(context.Context, preferences) error { return nil })
			s := &screen{prefs: cell, saver: saver, jobs: manager}
			cleanup := func() {
				_ = saver.Close(context.Background())
				_ = manager.Shutdown(context.Background())
			}
			return func(c *ui.Context) { theme.Apply(c); s.view(c) }, cleanup, nil
		},
	}
}
