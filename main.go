// Scratchy is a scratchpad that a global hotkey summons as a floating panel.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"scratchy/database/migrations"
	"sync/atomic"
	"time"

	"github.com/auron-labs/mygo-framework/v2/database"
	"github.com/auron-labs/mygo-framework/v2/datadir"
	"github.com/auron-labs/mygo-framework/v2/errorreport"
	"github.com/auron-labs/mygo-framework/v2/jobs"
	"github.com/auron-labs/mygo-framework/v2/logging"
	"github.com/auron-labs/mygo-framework/v2/settings"
	sqlitesettings "github.com/auron-labs/mygo-framework/v2/settings/sqlite"
	"github.com/auron-labs/mygo-framework/v2/state"

	mygomcp "github.com/auron-labs/mygo-framework/v2/mygomcp"
	"github.com/auron-labs/mygo-framework/v2/onevra/shells/plain"
	"github.com/egoist/mygo"
)

const (
	// shutdownTimeout bounds how long quitting waits for background jobs to stop.
	shutdownTimeout = 5 * time.Second
	// saveDelay is how long preferences must stay unchanged before they are saved.
	saveDelay = 300 * time.Millisecond
	// saveTimeout bounds how long closing waits for unsaved preferences.
	saveTimeout = 2 * time.Second
	// suspendTimeout bounds how long a suspend waits for pending state.
	suspendTimeout = 2 * time.Second
	// logDirectory is where the rotating logs live, inside an explicit data directory.
	logDirectory = "logs"
)

const (
	appName     = "Scratchy"
	profileName = "scratchy"
	// panelWidth and panelHeight are the panel's size in DIPs.
	panelWidth, panelHeight = 720, 440
)

// defaultHotkey summons and hides the panel.
var defaultHotkey = hotkeyFor(runtime.GOOS)

// hotkeyFor is the default hotkey on goos: Cmd+L on macOS, Ctrl+L on Linux,
// and Win+Shift+L on Windows, where Win+L locks the screen.
func hotkeyFor(goos string) string {
	if goos == "windows" {
		return "Super+Shift+L"
	}
	return "CmdOrCtrl+L"
}

// screen owns the panel's state and the lifecycle around it.
type screen struct {
	prefs *state.Cell[preferences]
	saver *state.Saver[preferences]
	// jobs runs the update check and install.
	jobs *jobs.Manager
	// win is set once the window exists.
	win *mygo.Window
	// dialogOpen is set while a native dialog is open: the panel loses focus to
	// it, and must not hide as if the user had clicked elsewhere.
	dialogOpen atomic.Bool
	// savedRev is the Rev of the preferences the saver last wrote.
	savedRev atomic.Uint64
	// editors holds the open editor of each tab, on the UI thread only.
	editors map[int]*tabEditor
	// saveDialog is Dialog.Save; tests replace it.
	saveDialog func(mygo.SaveDialogOptions) (string, error)
	// runUI applies a change from another goroutine on the UI thread, as
	// Window.Update does once the window exists.
	runUI func(func())
	// saveErr is why the last save to a file failed, until the next change.
	saveErr error
	// confirmClose is the tab whose closing awaits confirmation, or 0.
	confirmClose int
	// hotkeys registers the global hotkey.
	hotkeys globalShortcuts
	// settings is the settings dialog's state, on the UI thread only.
	settings settingsState
	// languages is the language picker's state, on the UI thread only.
	languages languagePicker
	// update is the newer version found at launch, if the build checks for updates.
	update *mygo.Update
	// db is checkpointed when the system suspends the app.
	db *database.Database
}

// savePreferences returns the autosave function for values. It reports each
// failure once; callers that receive the error from Flush must not report it
// again. saved is called after each successful save.
func savePreferences(values *settings.Values, saved func(preferences)) func(context.Context, preferences) error {
	return func(ctx context.Context, p preferences) error {
		if err := p.save(ctx, values); err != nil {
			err = fmt.Errorf("save preferences: %w", err)
			log.Print(err)
			errorreport.Capture(err, "preferences.save", "ui")
			return err
		}
		saved(p)
		return nil
	}
}

// markSaved records that p reached the database and redraws the status.
func (s *screen) markSaved(p preferences) {
	s.savedRev.Store(p.Rev)
	if s.win != nil {
		s.win.Invalidate()
	}
}

// change updates the preferences and counts the change.
func (s *screen) change(change func(*preferences)) {
	s.saveErr = nil
	s.prefs.Update(func(p *preferences) {
		change(p)
		p.Rev++
	})
}

// beforeClose saves pending preferences and keeps the window open, showing the
// error, when that fails.
func (s *screen) beforeClose(event *mygo.CloseEvent) {
	ctx, cancel := context.WithTimeout(context.Background(), saveTimeout)
	defer cancel()
	if err := s.saver.Flush(ctx); err != nil {
		event.PreventDefault()
		if s.win != nil {
			s.win.Invalidate()
		}
	}
}

// suspend saves state the system may end the app before it can: pending
// preferences, the SQLite write-ahead log and queued error reports. Nothing is
// released, so the app keeps working after a resume.
func (s *screen) suspend() {
	flushCtx, cancelFlush := context.WithTimeout(context.Background(), saveTimeout)
	if err := s.saver.Flush(flushCtx); err != nil && s.win != nil {
		s.win.Invalidate()
	}
	cancelFlush()
	checkpointCtx, cancelCheckpoint := context.WithTimeout(context.Background(), suspendTimeout)
	defer cancelCheckpoint()
	if err := s.db.Checkpoint(checkpointCtx); err != nil {
		log.Print(err)
		errorreport.Capture(err, "database.checkpoint", "runtime")
	}
	errorreport.Flush()
}

// openPreferences opens the SQLite database in dir, applies pending
// migrations, and binds the typed preferences to it.
func openPreferences(ctx context.Context, dir string) (*database.Database, *settings.Values, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, nil, fmt.Errorf("create data directory: %w", err)
	}
	db, err := database.Open(ctx, filepath.Join(dir, "app.db"), migrations.FS())
	if err != nil {
		return nil, nil, fmt.Errorf("open database: %w", err)
	}
	store, err := sqlitesettings.New(db.SQL)
	if err != nil {
		return nil, nil, errors.Join(fmt.Errorf("open preferences: %w", err), db.Close())
	}
	values, err := settings.New(store, tabsKey, activeTabKey, hotkeyKey, themeKey, errorReportsKey, pinnedKey, wordWrapKey)
	if err != nil {
		return nil, nil, errors.Join(fmt.Errorf("register preferences: %w", err), db.Close())
	}
	return db, values, nil
}

func main() {
	if err := errorreport.Init(mygo.App.Version()); err != nil {
		log.Print(err)
	}
	if err := start(); err != nil {
		log.Fatal(err)
	}
}

func start() error {
	defer errorreport.Flush()
	defer errorreport.RecoverAndRepanic()
	mcpAddress := flag.String("mcp", "", "Serve an isolated headless UI over MCP at a loopback IP:port instead of opening a window")
	dataDir := flag.String("data-dir", "", "Directory for the database; defaults to the platform application data directory")
	flag.Parse()
	if *mcpAddress != "" {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		err := mygomcp.Run(ctx, *mcpAddress, []mygomcp.Fixture{nativeFixture()})
		stop()
		if err != nil {
			return fmt.Errorf("serve MCP: %w", err)
		}
		return nil
	}
	err := run(*dataDir)
	if err != nil {
		errorreport.Capture(err, "run", "runtime")
	}
	return err
}

func run(dataDir string) (err error) {
	useDefaultDir := dataDir == ""
	if useDefaultDir {
		defaultDir, err := datadir.Default(profileName)
		if err != nil {
			return fmt.Errorf("locate data directory: %w", err)
		}
		dataDir = defaultDir
	}
	// A second launch with the same data directory would open the database
	// twice; -data-dir runs a separate instance on purpose.
	if useDefaultDir && !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	logDir := filepath.Join(dataDir, logDirectory)
	if useDefaultDir {
		defaultLogDir, err := datadir.Logs(profileName)
		if err != nil {
			return fmt.Errorf("locate log directory: %w", err)
		}
		logDir = defaultLogDir
	}
	logger, closeLogs, err := logging.New(logging.DefaultOptions(mygo.IsDev(), logDir))
	if err != nil {
		return fmt.Errorf("open logs: %w", err)
	}
	defer func() { err = errors.Join(err, closeLogs.Close()) }()
	// The standard log package writes through the default logger, so the
	// existing log calls reach the rotating file.
	slog.SetDefault(logger)
	// MyGo writes crash.log, the panic that ends a packaged app, here too, so
	// the support bundle holds it.
	mygo.App.SetPath(mygo.PathLogs, logDir)
	ctx := context.Background()
	db, values, err := openPreferences(ctx, dataDir)
	if err != nil {
		return err
	}
	prefs, err := loadPreferences(ctx, values)
	if err != nil {
		return errors.Join(fmt.Errorf("load preferences: %w", err), db.Close())
	}
	cell := state.NewCell(prefs)
	jobManager := jobs.New(ctx)
	s := &screen{prefs: cell, jobs: jobManager, db: db, saveDialog: mygo.Dialog.Save, hotkeys: mygo.GlobalShortcut}
	saver := state.Autosave(cell, saveDelay, savePreferences(values, s.markSaved))
	s.saver = saver
	shutdown := newShutdownOwner(jobManager, saver, db)
	defer func() { err = errors.Join(err, shutdown(context.Background())) }()
	lifecycleHelper, err := s.newLifecycleHelper(shutdown)
	if err != nil {
		return err
	}
	defer mygo.Power.OnSuspend(s.suspend)()
	errorreport.SetEnabled(prefs.ErrorReports)
	defer state.Select(cell, func(p preferences) bool { return p.ErrorReports }).Subscribe(errorreport.SetEnabled)()
	mygo.App.OnSecondInstance(func([]string, string) { s.show() })
	mygo.App.SetName(appName)
	// Scratchy has one theme, a dark one, so native chrome follows it.
	mygo.Theme.SetSource(mygo.ThemeDark)
	// No Dock icon: the panel is summoned by the hotkey or the tray.
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.WhenReady(func() {
		shell := plain.NewShell(plain.ShellOptions{
			Title: appName, Width: panelWidth, Height: panelHeight, MinWidth: panelWidth, MinHeight: panelHeight,
			Panel: true, Hidden: true, Theme: scratchyTheme, Content: s.view,
			HeaderLeading: s.tabBar, HeaderActions: s.tabActions, ContentBehindHeader: true,
		})
		win := shell.Window()
		s.win = win
		s.runUI = win.Update
		win.OnClosed(cell.Subscribe(func(preferences) { win.Invalidate() }))
		win.OnClosed(saver.Err().Subscribe(func(error) { win.Invalidate() }))
		// MyGo also calls OnClose during application quit, before destroying the window.
		// The saver flush runs first; only a close it allows can become a hide.
		win.OnClose(s.beforeClose)
		lifecycleHelper.AttachWindow(win)
		win.OnClosed(func() { mygo.App.Quit() })
		win.OnBlur(s.hideOnBlur)
		mygo.App.SetMenu(s.menu())
		s.registerHotkey(prefs.Hotkey)
		win.OnReadyToShow(func() {
			if shouldShowAtLaunch(mygo.App.WasOpenedAtLogin, s.settings.hotkeyUnavailable != "") {
				s.show()
			}
		})
		s.checkForUpdates()
	})
	if err := mygo.App.Run(); err != nil {
		return fmt.Errorf("run native app: %w", err)
	}
	return nil
}
