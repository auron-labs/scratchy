package main

import (
	"context"
	"fmt"

	"github.com/auron-labs/mygo-framework/v2/settings"
)

// errorReportsKey only matters to builds with a Sentry DSN.
var errorReportsKey = settings.NewKey("native.error_reports", true, nil)

// preferences is the typed set of values persisted by the application.
type preferences struct {
	ErrorReports bool
}

func loadPreferences(ctx context.Context, values *settings.Values) (preferences, error) {
	var p preferences
	var err error
	if p.ErrorReports, err = settings.Get(ctx, values, errorReportsKey); err != nil {
		return p, fmt.Errorf("read error reports setting: %w", err)
	}
	return p, nil
}

func (p preferences) save(ctx context.Context, values *settings.Values) error {
	if err := settings.Set(ctx, values, errorReportsKey, p.ErrorReports); err != nil {
		return fmt.Errorf("write error reports setting: %w", err)
	}
	return nil
}
