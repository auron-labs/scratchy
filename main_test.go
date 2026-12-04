package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/auron-labs/mygo-framework/v2/database"
	"github.com/auron-labs/mygo-framework/v2/jobs"
	"github.com/auron-labs/mygo-framework/v2/state"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// newScreen returns a screen whose preferences are never persisted.
func newScreen(t *testing.T, initial preferences) *screen {
	t.Helper()
	if len(initial.Tabs) == 0 {
		initial.Tabs, initial.ActiveTab = []tab{{ID: 1}}, 1
	}
	initial.Hotkey, initial.Theme = defaultHotkey, themeScratchyDark
	cell := state.NewCell(initial)
	saver := state.Autosave(cell, time.Hour, func(context.Context, preferences) error { return nil })
	t.Cleanup(func() { _ = saver.Close(context.Background()) })
	return &screen{prefs: cell, saver: saver, jobs: jobs.New(t.Context()), runUI: func(f func()) { f() }}
}

func newTester(s *screen) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) { c.SetTheme(scratchyTheme(c)); s.harnessView(c) }, panelWidth, panelHeight)
}

func persistentScreen(t *testing.T, dir string) (*screen, *database.Database) {
	t.Helper()
	db, values, err := openPreferences(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	initial, err := loadPreferences(t.Context(), values)
	if err != nil {
		t.Fatal(err)
	}
	s := &screen{prefs: state.NewCell(initial), jobs: jobs.New(t.Context()), db: db}
	s.saver = state.Autosave(s.prefs, time.Hour, savePreferences(values, s.markSaved))
	t.Cleanup(func() { _ = s.saver.Close(context.Background()) })
	return s, db
}

// walSize returns the size of the write-ahead log, or zero if it does not exist.
func walSize(t *testing.T, path string) int64 {
	t.Helper()
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return 0
	}
	if err != nil {
		t.Fatalf("stat write-ahead log: %v", err)
	}
	return info.Size()
}

func TestLoginLaunchShowDecision(t *testing.T) {
	if shouldShowAtLaunch(func() bool { return true }, false) {
		t.Fatal("a login launch must stay hidden")
	}
	if !shouldShowAtLaunch(func() bool { return false }, false) {
		t.Fatal("an ordinary launch must show the panel")
	}
	if !shouldShowAtLaunch(func() bool { return true }, true) {
		t.Fatal("a login launch must show the panel when the hotkey is unavailable")
	}
}

func TestOpenPreferencesMigratesAndPersists(t *testing.T) {
	ctx := context.Background()
	dir := filepath.Join(t.TempDir(), "data")

	db, values, err := openPreferences(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	var applied int
	if err := db.SQL.QueryRowContext(ctx, "SELECT COUNT(*) FROM goose_db_version WHERE version_id = 1 AND is_applied").Scan(&applied); err != nil || applied != 1 {
		t.Fatalf("settings migration applied = %d, %v", applied, err)
	}
	defaults, err := loadPreferences(ctx, values)
	if err != nil {
		t.Fatal(err)
	}
	if !defaults.ErrorReports || defaults.WordWrap || len(defaults.Tabs) != 1 || defaults.Tabs[0].Content != "" || defaults.ActiveTab != defaults.Tabs[0].ID {
		t.Fatalf("defaults = %+v", defaults)
	}
	changed := defaults
	changed.ErrorReports = false
	changed.Hotkey = "Ctrl+Alt+Space"
	changed.Pinned = true
	changed.WordWrap = true
	changed.Tabs = []tab{{ID: 1, Content: "x", Language: "Python"}}
	if err := changed.save(ctx, values); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, values, err = openPreferences(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	got, err := loadPreferences(ctx, values)
	if err != nil || got.ErrorReports || got.Hotkey != "Ctrl+Alt+Space" || !got.Pinned || !got.WordWrap || got.Tabs[0].Language != "Python" || got.Theme != themeScratchyDark {
		t.Fatalf("reloaded = %+v, %v", got, err)
	}
}

func TestSaveFailureBlocksClose(t *testing.T) {
	s, db := persistentScreen(t, t.TempDir())
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	s.change(func(p *preferences) { p.ErrorReports = !p.ErrorReports })
	var event mygo.CloseEvent
	s.beforeClose(&event)
	if !event.DefaultPrevented() {
		t.Fatal("a failed save must keep the panel open")
	}
}

func TestSuspendSavesPreferencesAndCheckpoints(t *testing.T) {
	dir := t.TempDir()
	s, db := persistentScreen(t, dir)
	t.Cleanup(func() { _ = db.Close() })
	s.change(func(p *preferences) { p.ErrorReports = false })

	s.suspend()

	if got := walSize(t, filepath.Join(dir, "app.db-wal")); got != 0 {
		t.Fatalf("write-ahead log size after suspend = %d, want 0", got)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	restarted, reopened := persistentScreen(t, dir)
	t.Cleanup(func() { _ = reopened.Close() })
	if restarted.prefs.Get().ErrorReports {
		t.Fatal("preferences after suspend lost the change")
	}
}

func TestOpenPreferencesAcceptsRelativeDataDirectories(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "launch"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(root, "launch"))

	db, _, err := openPreferences(t.Context(), filepath.Join("..", "..", filepath.Base(root), "data"))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "data", "app.db")); err != nil {
		t.Fatalf("database is not in the directory relative to the working directory: %v", err)
	}
}

// requestCounter stands in for an update server and counts what reaches it.
type requestCounter struct{ requests atomic.Int32 }

func (r *requestCounter) Manifest(context.Context, bool) (io.ReadCloser, error) {
	r.requests.Add(1)
	return nil, errors.New("unexpected update request")
}

func (r *requestCounter) Open(context.Context, string) (io.ReadCloser, error) {
	r.requests.Add(1)
	return nil, errors.New("unexpected update request")
}

func TestUpdatesAreOffUnlessTheBuildConfiguresThem(t *testing.T) {
	server := &requestCounter{}
	mygo.Updater.SetSource(server)
	t.Cleanup(func() { mygo.Updater.SetSource(nil) })
	s := newScreen(t, preferences{})

	s.checkForUpdates()

	if _, started := s.jobs.Status(updateCheckJob); started {
		t.Fatal("an update check started in a build without updates")
	}
	if server.requests.Load() != 0 {
		t.Fatal("the update source was contacted")
	}
	if _, err := mygo.Updater.Check(t.Context()); !errors.Is(err, mygo.ErrUpdatesDisabled) {
		t.Fatalf("Check = %v, want ErrUpdatesDisabled", err)
	}
}

func TestFoundUpdateOffersInstallAndReportsFailure(t *testing.T) {
	s := newScreen(t, preferences{})
	s.update = &mygo.Update{Version: "2.0.0"}
	finished := make(chan jobs.Status, 8)
	s.jobs.Subscribe(func(st jobs.Status) {
		if st.State != jobs.Running {
			finished <- st
		}
	})
	s.settings.open = true
	tt := newTester(s)
	tt.Frame()
	if !tt.HasText("Version 2.0.0 is available.") {
		t.Fatalf("view = %q", tt.Texts())
	}
	// An update that was not made by Check has no signed manifest, so it cannot install.
	if err := tt.Click("Install update"); err != nil {
		t.Fatal(err)
	}
	if st := <-finished; st.State != jobs.Failed {
		t.Fatalf("final = %+v", st)
	}
	tt.Frame()
	if !tt.HasText("The update could not be installed.") {
		t.Fatalf("failed view = %q", tt.Texts())
	}
}
