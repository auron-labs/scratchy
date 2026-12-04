package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/auron-labs/mygo-framework/v2/settings"
)

var (
	// tabsKey holds every tab and its text, so that edits survive a restart.
	tabsKey      = settings.NewKey("native.tabs", []tab{{ID: 1}}, validateTabs)
	activeTabKey = settings.NewKey("native.active_tab", 1, nil)
	// errorReportsKey only matters to builds with a Sentry DSN.
	errorReportsKey = settings.NewKey("native.error_reports", true, nil)
)

// preferences is the typed set of values persisted by the application.
type preferences struct {
	Tabs         []tab
	ActiveTab    int
	ErrorReports bool
	// Rev counts changes, so the view can tell whether the saver has caught
	// up. It is not persisted.
	Rev uint64
}

func loadPreferences(ctx context.Context, values *settings.Values) (preferences, error) {
	var p preferences
	var errs [3]error
	p.Tabs, errs[0] = settings.Get(ctx, values, tabsKey)
	p.ActiveTab, errs[1] = settings.Get(ctx, values, activeTabKey)
	p.ErrorReports, errs[2] = settings.Get(ctx, values, errorReportsKey)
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
		settings.Set(ctx, values, errorReportsKey, p.ErrorReports),
	)
	if err != nil {
		return fmt.Errorf("write preferences: %w", err)
	}
	return nil
}
