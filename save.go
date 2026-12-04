package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"scratchy/locales"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"
)

// invalidFilenameChars cannot appear in a file name on at least one platform.
const invalidFilenameChars = `/\:*?"<>|`

// defaultSavePath is where the save dialog starts: the file the note was
// saved to before, else a name taken from its title.
func defaultSavePath(t tab) string {
	if t.Path != "" {
		return t.Path
	}
	title := tabTitle(t)
	// A Markdown heading's marker is not part of a sensible file name.
	if trimmed := strings.TrimLeft(title, "# "); trimmed != "" {
		title = trimmed
	}
	name := strings.Map(func(r rune) rune {
		if strings.ContainsRune(invalidFilenameChars, r) || r < ' ' {
			return '-'
		}
		return r
	}, title)
	return name + ".txt"
}

// saveActiveTab asks where to save the active note and writes it. The dialog
// blocks until it closes, so it runs off the UI thread.
func (s *screen) saveActiveTab() {
	p := s.prefs.Get()
	go s.saveTab(p.Tabs[p.activeIndex()])
}

// saveTab writes t to a file the user picks. A cancelled dialog changes
// nothing; a failure is shown in the status bar.
func (s *screen) saveTab(t tab) {
	// The dialog takes the focus from the panel, which must not hide for it.
	s.dialogOpen.Store(true)
	path, err := s.saveDialog(mygo.SaveDialogOptions{
		Parent: s.win, Title: locales.SaveDialogTitle(), DefaultPath: defaultSavePath(t),
	})
	s.dialogOpen.Store(false)
	if err == nil && path == "" {
		return
	}
	if err == nil {
		err = writeNote(path, t.Content)
	}
	s.runUI(func() {
		if err != nil {
			s.saveErr = err
			return
		}
		s.change(func(p *preferences) { p.setPath(t.ID, path) })
		if te, ok := s.editors[t.ID]; ok {
			te.state.Buffer.SetLanguage(editor.LanguageFor(path))
		}
	})
}

func writeNote(path, content string) error {
	// The note is an ordinary document the user chose to save, so it keeps the
	// usual file mode rather than a private one.
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil { // #nosec G306
		return fmt.Errorf("write note: %w", err)
	}
	return nil
}

// failureReason is the part of a file error the user can act on, without the
// operation and path Go prepends.
func failureReason(err error) string {
	if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
		return pathErr.Err.Error()
	}
	return err.Error()
}
