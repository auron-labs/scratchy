package main

import (
	"errors"
	"log"
	"runtime"
	"scratchy/locales"

	"github.com/auron-labs/mygo-framework/v2/errorreport"
	"github.com/auron-labs/mygo-framework/v2/onevra/components"
	"github.com/egoist/mygo/ui"
)

// globalShortcuts is mygo.GlobalShortcut; tests replace it.
type globalShortcuts interface {
	Register(accelerator string, fn func()) error
	Unregister(accelerator string)
}

// settingsState is the settings dialog's UI-only state.
type settingsState struct {
	open bool
	// recording is set while the hotkey recorder waits for a combination. The
	// current hotkey is unregistered meanwhile, or pressing it would summon the
	// panel instead of being recorded.
	recording bool
	hotkeyErr string
	// hotkeyUnavailable says the saved hotkey could not be registered, and is
	// empty while it works.
	hotkeyUnavailable string
}

// startRecording lets the recorder capture the next combination.
func (s *screen) startRecording() {
	if s.settings.recording {
		return
	}
	s.hotkeys.Unregister(s.prefs.Get().Hotkey)
	s.settings.recording = true
	s.settings.hotkeyErr = ""
}

// cancelRecording leaves the hotkey as it was.
func (s *screen) cancelRecording() {
	if !s.settings.recording {
		return
	}
	s.settings.recording = false
	s.registerHotkey(s.prefs.Get().Hotkey)
}

// registerHotkey makes accelerator summon the panel. The hotkey may be taken
// by another app: the failure is logged and shown, and the panel stays
// reachable from the tray. Run it on the UI thread.
func (s *screen) registerHotkey(accelerator string) {
	if err := s.hotkeys.Register(accelerator, s.toggle); err != nil {
		log.Printf("register hotkey %s: %v", accelerator, err)
		s.settings.hotkeyUnavailable = locales.HotkeyUnavailable(keycapLabel(accelerator, runtime.GOOS))
		return
	}
	s.settings.hotkeyUnavailable = ""
}

// recordKey takes the key presses of the focused recorder. A valid combination
// becomes the hotkey; if it cannot be registered the previous hotkey stays and
// the error is shown.
func (s *screen) recordKey(ev ui.InputEvent) bool {
	if !s.settings.recording || ev.Kind != ui.InputKeyDown {
		return false
	}
	accelerator, err := acceleratorFromEvent(ev)
	switch {
	case errors.Is(err, errModifierOnly):
	case errors.Is(err, errNeedsModifier):
		s.settings.hotkeyErr = locales.HotkeyNeedsModifier()
	case err != nil:
		s.settings.hotkeyErr = locales.HotkeyUnsupported()
	default:
		s.applyHotkey(accelerator)
	}
	return true
}

func (s *screen) applyHotkey(accelerator string) {
	s.settings.recording = false
	if err := s.hotkeys.Register(accelerator, s.toggle); err != nil {
		s.settings.hotkeyErr = locales.HotkeyFailed(err.Error())
		s.registerHotkey(s.prefs.Get().Hotkey)
		return
	}
	s.settings.hotkeyErr = ""
	s.settings.hotkeyUnavailable = ""
	s.change(func(p *preferences) { p.Hotkey = accelerator })
}

// settingsView is the settings dialog, drawn inside the panel: a native
// window would take the focus and hide the panel.
func (s *screen) settingsView(c *ui.Context, p preferences) {
	wasOpen := s.settings.open
	components.Dialog(c, &s.settings.open, components.DialogOptions{Label: locales.Settings()}, func(ui.Element) {
		components.Text(c, locales.Settings()).FontSize(16).Bold()
		s.hotkeyRow(c, p)
		s.themeRow(c, p)
		if errorreport.Configured() {
			reports := p.ErrorReports
			components.Checkbox(c, &reports, locales.ErrorReports()).Label(locales.ErrorReportsLabel()).OnChange(func() {
				s.change(func(p *preferences) { p.ErrorReports = reports })
			})
		}
		s.updateView(c)
		ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
			if components.Button(c, locales.Done(), components.ButtonPrimary).Clicked() {
				s.settings.open = false
			}
		})
	})
	if wasOpen && !s.settings.open {
		s.cancelRecording()
	}
}

func (s *screen) hotkeyRow(c *ui.Context, p preferences) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
		components.Text(c, locales.HotkeyLabel()).Grow(1)
		label := keycapLabel(p.Hotkey, runtime.GOOS)
		if s.settings.recording {
			label = locales.HotkeyPrompt()
		}
		recorder := components.Button(c, label, components.ButtonSecondary).Label(locales.HotkeyRecorderLabel())
		recorder.HandleInput(s.recordKey)
		if recorder.Clicked() {
			s.startRecording()
		}
		if s.settings.recording && !recorder.Focused() {
			s.cancelRecording()
		}
	})
	for _, reason := range []string{s.settings.hotkeyErr, s.settings.hotkeyUnavailable} {
		if reason != "" {
			components.Text(c, reason).Wrap().TextColor(c.Theme().Danger)
		}
	}
}

func (s *screen) themeRow(c *ui.Context, p preferences) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
		components.Text(c, locales.ThemeLabel()).Grow(1)
		selected := p.Theme
		choice := components.Select(c, &selected)
		choice.Trigger.Label(locales.ThemeLabel()).Children(func() {
			components.Text(c, locales.ThemeScratchyDark()).SingleLine()
		})
		choice.Popup(func(ui.Element) {
			choice.Item(themeScratchyDark).Children(func() {
				components.Text(c, locales.ThemeScratchyDark()).SingleLine()
			})
		})
		if choice.Trigger.Changed() {
			s.change(func(p *preferences) { p.Theme = selected })
		}
	})
}
