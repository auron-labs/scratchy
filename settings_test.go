package main

import (
	"errors"
	"runtime"
	"scratchy/locales"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFormatAccelerator(t *testing.T) {
	const mac, other = ui.Super, ui.Ctrl
	for _, tc := range []struct {
		name string
		mods ui.Modifiers
		key  ui.Key
		cmd  ui.Modifiers
		want string
		err  error
	}{
		{"command on macOS is portable", ui.Super, ui.KeyL, mac, "CmdOrCtrl+L", nil},
		{"control on macOS stays control", ui.Ctrl | ui.Alt, ui.KeySpace, mac, "Ctrl+Alt+Space", nil},
		{"control elsewhere is the shortcut modifier", ui.Ctrl | ui.Shift, ui.KeyK, other, "CmdOrCtrl+Shift+K", nil},
		{"super elsewhere stays super", ui.Super, ui.Key1, other, "Super+1", nil},
		{"all modifiers", ui.Super | ui.Ctrl | ui.Alt | ui.Shift, ui.KeyF5, mac, "Ctrl+CmdOrCtrl+Alt+Shift+F5", nil},
		{"punctuation", ui.Alt, ui.KeyBackquote, other, "Alt+`", nil},
		{"shift alone is a modifier", ui.Shift, ui.KeyA, other, "Shift+A", nil},
		{"no modifier is rejected", 0, ui.KeyL, other, "", errNeedsModifier},
		{"unnamed key is rejected", ui.Ctrl, ui.KeyContextMenu, other, "", errUnsupportedKey},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := formatAccelerator(tc.mods, tc.key, tc.cmd)
			if got != tc.want || !errors.Is(err, tc.err) {
				t.Fatalf("formatAccelerator = %q, %v; want %q, %v", got, err, tc.want, tc.err)
			}
		})
	}
}

func TestEveryFormattedAcceleratorPassesValidation(t *testing.T) {
	for key := range acceleratorKeys {
		for _, cmd := range []ui.Modifiers{ui.Super, ui.Ctrl} {
			accelerator, err := formatAccelerator(ui.Ctrl|ui.Super|ui.Alt|ui.Shift, key, cmd)
			if err != nil {
				t.Fatal(err)
			}
			if err := validateHotkey(accelerator); err != nil {
				t.Fatalf("%q: %v", accelerator, err)
			}
		}
	}
	for _, bad := range []string{"", "L", "Ctrl+", "Hyper+L"} {
		if validateHotkey(bad) == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

func TestAcceleratorFromEventIgnoresModifierPresses(t *testing.T) {
	if _, err := acceleratorFromEvent(ui.InputEvent{Kind: ui.InputKeyDown, Mods: ui.Shift}); !errors.Is(err, errModifierOnly) {
		t.Fatalf("a modifier alone gave %v, want errModifierOnly", err)
	}
	got, err := acceleratorFromEvent(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyJ, Mods: ui.Cmd | ui.Alt})
	if err != nil || got != "CmdOrCtrl+Alt+J" {
		t.Fatalf("acceleratorFromEvent = %q, %v", got, err)
	}
}

func TestKeycapLabel(t *testing.T) {
	for _, tc := range []struct{ accelerator, goos, want string }{
		{"CmdOrCtrl+L", "darwin", "⌘ L"},
		{"Ctrl+Alt+Space", "darwin", "⌃ ⌥ Space"},
		{"CmdOrCtrl+Shift+K", "darwin", "⌘ ⇧ K"},
		{"CmdOrCtrl+L", "linux", "Ctrl + L"},
		{"Ctrl+Alt+Space", "windows", "Ctrl + Alt + Space"},
		{"Super+1", "windows", "Win + 1"},
		{"Super+1", "linux", "Super + 1"},
	} {
		if got := keycapLabel(tc.accelerator, tc.goos); got != tc.want {
			t.Errorf("keycapLabel(%q, %q) = %q, want %q", tc.accelerator, tc.goos, got, tc.want)
		}
	}
}

func TestDefaultHotkeyPerPlatform(t *testing.T) {
	for _, tc := range []struct{ goos, want, label string }{
		{"darwin", "CmdOrCtrl+L", "⌘ L"},
		{"linux", "CmdOrCtrl+L", "Ctrl + L"},
		{"windows", "Super+Shift+L", "Win + Shift + L"},
	} {
		got := hotkeyFor(tc.goos)
		if got != tc.want {
			t.Errorf("hotkeyFor(%q) = %q, want %q", tc.goos, got, tc.want)
		}
		if err := validateHotkey(got); err != nil {
			t.Errorf("%q: %v", got, err)
		}
		if label := keycapLabel(got, tc.goos); label != tc.label {
			t.Errorf("keycapLabel(%q, %q) = %q, want %q", got, tc.goos, label, tc.label)
		}
	}
}

// fakeHotkeys behaves like mygo.GlobalShortcut: an accelerator registers once,
// and some may be refused, as when another app owns them.
type fakeHotkeys struct {
	registered map[string]bool
	refuse     string
}

func (f *fakeHotkeys) Register(accelerator string, _ func()) error {
	if accelerator == f.refuse || f.registered[accelerator] {
		return errors.New("already in use")
	}
	f.registered[accelerator] = true
	return nil
}

func (f *fakeHotkeys) Unregister(accelerator string) { delete(f.registered, accelerator) }

func recorderScreen(t *testing.T) (*screen, *fakeHotkeys, *ui.Tester) {
	t.Helper()
	s := newScreen(t, preferences{})
	hotkeys := &fakeHotkeys{registered: map[string]bool{defaultHotkey: true}}
	s.hotkeys = hotkeys
	s.settings.open = true
	tt := newTester(s)
	tt.Frame()
	if err := tt.Click("Record a new hotkey"); err != nil {
		t.Fatal(err)
	}
	return s, hotkeys, tt
}

func TestRecordingReplacesTheHotkey(t *testing.T) {
	s, hotkeys, tt := recorderScreen(t)
	if hotkeys.registered[defaultHotkey] {
		t.Fatal("the current hotkey stayed registered while recording, so pressing it would hide the panel")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyK)
	tt.Frame()

	if got := s.prefs.Get().Hotkey; got != "CmdOrCtrl+Shift+K" {
		t.Fatalf("hotkey = %q", got)
	}
	if !hotkeys.registered["CmdOrCtrl+Shift+K"] || hotkeys.registered[defaultHotkey] || s.settings.recording {
		t.Fatalf("registered = %v, recording = %v", hotkeys.registered, s.settings.recording)
	}
}

func TestRecordingRequiresAModifierAndKeepsWaiting(t *testing.T) {
	s, hotkeys, tt := recorderScreen(t)
	tt.Key(ui.Shift, ui.KeyUnknown)
	tt.Key(0, ui.KeyL)
	tt.Frame()
	if !s.settings.recording || s.settings.hotkeyErr == "" || !tt.HasText("Include Ctrl, Alt, Shift or Cmd.") {
		t.Fatalf("recording = %v, error = %q, view = %q", s.settings.recording, s.settings.hotkeyErr, tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyJ)
	if got := s.prefs.Get().Hotkey; got != "CmdOrCtrl+J" || !hotkeys.registered["CmdOrCtrl+J"] {
		t.Fatalf("hotkey = %q, registered = %v", got, hotkeys.registered)
	}
}

func TestRefusedHotkeyKeepsTheOldBindingAndShowsWhy(t *testing.T) {
	s, hotkeys, tt := recorderScreen(t)
	hotkeys.refuse = "CmdOrCtrl+K"
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()

	if got := s.prefs.Get().Hotkey; got != defaultHotkey || !hotkeys.registered[defaultHotkey] {
		t.Fatalf("hotkey = %q, registered = %v; want the old one kept", got, hotkeys.registered)
	}
	if !tt.HasText("Couldn't use that hotkey: already in use") {
		t.Fatalf("view = %q", tt.Texts())
	}
}

func TestLeavingTheRecorderGivesTheHotkeyBack(t *testing.T) {
	t.Run("closing the dialog", func(t *testing.T) {
		s, hotkeys, tt := recorderScreen(t)
		if err := tt.Click("Done"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !hotkeys.registered[defaultHotkey] || s.settings.recording {
			t.Fatalf("registered = %v, recording = %v", hotkeys.registered, s.settings.recording)
		}
	})
	t.Run("hiding the panel", func(t *testing.T) {
		s, hotkeys, _ := recorderScreen(t)
		s.hide()
		if !hotkeys.registered[defaultHotkey] || s.settings.recording {
			t.Fatalf("registered = %v, recording = %v", hotkeys.registered, s.settings.recording)
		}
	})
}

func TestHotkeyAndThemeSurviveARestart(t *testing.T) {
	dir := t.TempDir()
	s, db := persistentScreen(t, dir)
	s.change(func(p *preferences) { p.Hotkey = "Ctrl+Alt+Space" })
	if err := s.saver.Flush(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	restarted, reopened := persistentScreen(t, dir)
	t.Cleanup(func() { _ = reopened.Close() })
	if got := restarted.prefs.Get(); got.Hotkey != "Ctrl+Alt+Space" || got.Theme != themeScratchyDark {
		t.Fatalf("restarted preferences = %+v", got)
	}
}

func TestPinnedPanelStaysOpenOnBlur(t *testing.T) {
	s := newScreen(t, preferences{})
	s.settings.recording = true // hide ends a recording, which shows whether it ran
	s.hotkeys = &fakeHotkeys{registered: map[string]bool{}}

	s.togglePinned()
	s.hideOnBlur()
	if !s.settings.recording {
		t.Fatal("a pinned panel hid on blur")
	}

	s.togglePinned()
	s.hideOnBlur()
	if s.settings.recording {
		t.Fatal("an unpinned panel stayed open on blur")
	}
}

func TestUnavailableHotkeyIsShownUntilRegistered(t *testing.T) {
	s := newScreen(t, preferences{})
	hotkeys := &fakeHotkeys{registered: map[string]bool{}, refuse: defaultHotkey}
	s.hotkeys = hotkeys
	s.registerHotkey(defaultHotkey)
	tt := newTester(s)
	tt.Frame()
	want := locales.HotkeyUnavailable(keycapLabel(defaultHotkey, runtime.GOOS))
	if !tt.HasText(want) {
		t.Fatalf("status bar = %q, want %q", tt.Texts(), want)
	}
	if err := tt.Click("Change"); err != nil {
		t.Fatal(err)
	}
	if !s.settings.open {
		t.Fatal("Change did not open the settings")
	}
	if !tt.HasText(want) {
		t.Fatalf("settings = %q, want %q under the hotkey row", tt.Texts(), want)
	}
	hotkeys.refuse = ""
	s.registerHotkey(defaultHotkey)
	tt.Frame()
	if tt.HasText(want) {
		t.Fatalf("the message stayed after registering: %q", tt.Texts())
	}
}
