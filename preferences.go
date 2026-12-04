package main

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/auron-labs/mygo-framework/v2/settings"
)

var (
	// tabsKey holds every tab and its text, so that edits survive a restart.
	tabsKey      = settings.NewKey("native.tabs", []tab{{ID: 1}}, validateTabs)
	activeTabKey = settings.NewKey("native.active_tab", 1, nil)
	hotkeyKey    = settings.NewKey("native.hotkey", defaultHotkey, validateHotkey)
	themeKey     = settings.NewKey("native.theme", themeScratchyDark, oneOf(themeScratchyDark))
	// errorReportsKey only matters to builds with a Sentry DSN.
	errorReportsKey = settings.NewKey("native.error_reports", true, nil)
	// pinnedKey keeps the panel open when the user clicks elsewhere.
	pinnedKey = settings.NewKey("native.pinned", false, nil)
	// wordWrapKey wraps long lines at the panel's edge.
	wordWrapKey = settings.NewKey("native.word_wrap", false, nil)
)

// themeScratchyDark is the only theme so far.
const themeScratchyDark = "scratchy-dark"

func oneOf(allowed ...string) func(string) error {
	return func(value string) error {
		if !slices.Contains(allowed, value) {
			return fmt.Errorf("%q is not one of %v", value, allowed)
		}
		return nil
	}
}

// preferences is the typed set of values persisted by the application.
type preferences struct {
	Tabs         []tab
	ActiveTab    int
	Hotkey       string
	Theme        string
	ErrorReports bool
	Pinned       bool
	WordWrap     bool
	// Rev counts changes, so the view can tell whether the saver has caught
	// up. It is not persisted.
	Rev uint64
}

func loadPreferences(ctx context.Context, values *settings.Values) (preferences, error) {
	var p preferences
	var errs [7]error
	p.Tabs, errs[0] = settings.Get(ctx, values, tabsKey)
	p.ActiveTab, errs[1] = settings.Get(ctx, values, activeTabKey)
	p.Hotkey, errs[2] = settings.Get(ctx, values, hotkeyKey)
	p.Theme, errs[3] = settings.Get(ctx, values, themeKey)
	p.ErrorReports, errs[4] = settings.Get(ctx, values, errorReportsKey)
	p.Pinned, errs[5] = settings.Get(ctx, values, pinnedKey)
	p.WordWrap, errs[6] = settings.Get(ctx, values, wordWrapKey)
	if err := errors.Join(errs[:]...); err != nil {
		return p, fmt.Errorf("read preferences: %w", err)
	}
	// The two keys are saved separately, so one may name a tab the other lacks.
	if p.tabIndex(p.ActiveTab) < 0 {
		p.ActiveTab = p.Tabs[0].ID
	}
	return p, nil
}

func (p preferences) save(ctx context.Context, values *settings.Values) error {
	err := errors.Join(
		settings.Set(ctx, values, tabsKey, p.Tabs),
		settings.Set(ctx, values, activeTabKey, p.ActiveTab),
		settings.Set(ctx, values, hotkeyKey, p.Hotkey),
		settings.Set(ctx, values, themeKey, p.Theme),
		settings.Set(ctx, values, errorReportsKey, p.ErrorReports),
		settings.Set(ctx, values, pinnedKey, p.Pinned),
		settings.Set(ctx, values, wordWrapKey, p.WordWrap),
	)
	if err != nil {
		return fmt.Errorf("write preferences: %w", err)
	}
	return nil
}
