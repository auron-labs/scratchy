package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"scratchy/locales"
	"sync"

	"github.com/auron-labs/mygo-framework/v2/database"
	"github.com/auron-labs/mygo-framework/v2/errorreport"
	"github.com/auron-labs/mygo-framework/v2/jobs"
	"github.com/auron-labs/mygo-framework/v2/lifecycle"
	"github.com/auron-labs/mygo-framework/v2/state"

	"github.com/egoist/mygo"
)

// menu is the application menu bar. A panel app shows none, but macOS still
// routes Quit and the standard editing commands through it.
func (s *screen) menu() *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Role: mygo.RoleEditMenu},
	})
}

// show centres the panel on the display under the pointer and brings it to
// the front, for the hotkey, the tray and a second launch.
func (s *screen) show() {
	if s.win == nil {
		return
	}
	d := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	width, height := s.win.Size()
	s.win.SetPosition(d.WorkArea.X+(d.WorkArea.Width-width)/2, d.WorkArea.Y+(d.WorkArea.Height-height)/2)
	s.win.Show()
	s.win.Focus()
}

// toggle is the global hotkey's action.
func (s *screen) toggle() {
	if s.win.IsVisible() {
		s.hide()
		return
	}
	s.show()
}

// hideOnBlur hides the panel when the user clicks elsewhere, except while a
// native dialog of the panel's own has the focus or the panel is pinned.
func (s *screen) hideOnBlur() {
	if !s.dialogOpen.Load() && !s.prefs.Get().Pinned {
		s.hide()
	}
}

// shouldShowAtLaunch reports whether the first frame should present the
// panel. A login launch still creates it, but it stays hidden until the
// hotkey, the tray or a second instance opens it, unless the hotkey could not
// be registered: then the panel is the only place to say so.
func shouldShowAtLaunch(wasOpenedAtLogin func() bool, hotkeyUnavailable bool) bool {
	return hotkeyUnavailable || !wasOpenedAtLogin()
}

// newLifecycleHelper connects the application's owned state and shutdown work
// to the framework lifecycle helper.
func (s *screen) newLifecycleHelper(shutdown func(context.Context) error) (*lifecycle.Helper, error) {
	helper, err := lifecycle.New(mygo.App, lifecycle.Options{
		TrayID:             "main",
		TrayIcon:           trayIconPNG(),
		TrayIconIsTemplate: true,
		TrayTooltip:        appName,
		OpenLabel:          locales.Open(),
		OpenAtLoginLabel:   locales.OpenAtLogin(),
		// The panel never closes for good: a user close hides it.
		CloseToTray: func() bool { return true },
		Open:        func(string) { s.show() },
		Shutdown:    shutdown,
		ReportError: reportLifecycleError,
	})
	if err != nil {
		return nil, fmt.Errorf("create lifecycle helper: %w", err)
	}
	return helper, nil
}

// reportLifecycleError sends lifecycle failures through the same logging and
// error-reporting boundaries as the rest of the starter.
func reportLifecycleError(operation string, err error) {
	log.Printf("%s: %v", operation, err)
	errorreport.Capture(err, operation, "lifecycle")
}

// newShutdownOwner threads the whole shutdown sequence through one sync.Once.
// The deferred cleanup in run remains as the idempotent fallback for startup
// failures and returns that never ran the application quit sequence.
func newShutdownOwner(jobManager *jobs.Manager, saver *state.Saver[preferences], db *database.Database) func(context.Context) error {
	var once sync.Once
	var shutdownErr error
	return func(ctx context.Context) error {
		once.Do(func() {
			shutdownErr = shutdownApplication(ctx, jobManager, saver, db)
		})
		return shutdownErr
	}
}

// shutdownApplication stops work before closing the storage it uses. It runs
// synchronously in MyGo's quit sequence: an operating-system shutdown may end
// the process as soon as the quit listeners return, so this work must not be
// left to asynchronous cleanup. Each step keeps the starter's existing bound.
func shutdownApplication(ctx context.Context, jobManager *jobs.Manager, saver *state.Saver[preferences], db *database.Database) error {
	jobsCtx, stopJobs := context.WithTimeout(ctx, shutdownTimeout)
	jobsErr := jobManager.Shutdown(jobsCtx)
	stopJobs()
	saveCtx, stopSave := context.WithTimeout(ctx, saveTimeout)
	saveErr := saver.Close(saveCtx)
	stopSave()
	dbErr := db.Close()
	errorreport.Flush()
	return errors.Join(jobsErr, saveErr, dbErr)
}
