package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
)

// fakeDialog answers Dialog.Save with path and err, recording the options and
// whether the panel was guarded against hiding while it was open.
type fakeDialog struct {
	path        string
	err         error
	options     mygo.SaveDialogOptions
	openGuarded bool
}

func (f *fakeDialog) save(s *screen) func(mygo.SaveDialogOptions) (string, error) {
	return func(o mygo.SaveDialogOptions) (string, error) {
		f.options = o
		f.openGuarded = s.dialogOpen.Load()
		return f.path, f.err
	}
}

func TestSavingATabWritesTheFileAndRenamesTheTab(t *testing.T) {
	file := filepath.Join(t.TempDir(), "groceries.md")
	s := newScreen(t, preferences{Tabs: []tab{{ID: 1, Content: "# Milk\neggs"}}, ActiveTab: 1})
	dialog := &fakeDialog{path: file}
	s.saveDialog = dialog.save(s)

	s.saveTab(s.prefs.Get().Tabs[0])

	got, err := os.ReadFile(file) // #nosec G304 -- a path the test created.
	if err != nil || string(got) != "# Milk\neggs" {
		t.Fatalf("file = %q, %v", got, err)
	}
	if !dialog.openGuarded || s.dialogOpen.Load() {
		t.Fatalf("panel guarded during dialog = %v, after = %v; want true, false", dialog.openGuarded, s.dialogOpen.Load())
	}
	if dialog.options.DefaultPath != "Milk.txt" {
		t.Fatalf("first default path = %q, want one from the title", dialog.options.DefaultPath)
	}
	if got := s.prefs.Get().Tabs[0]; got.Path != file || tabTitle(got) != "groceries.md" {
		t.Fatalf("saved tab = %+v, titled %q", got, tabTitle(got))
	}

	s.saveTab(s.prefs.Get().Tabs[0])
	if dialog.options.DefaultPath != file {
		t.Fatalf("second default path = %q, want the saved file %q", dialog.options.DefaultPath, file)
	}
}

func TestCancelledSaveChangesNothing(t *testing.T) {
	s := newScreen(t, preferences{Tabs: []tab{{ID: 1, Content: "text"}}, ActiveTab: 1})
	s.saveDialog = (&fakeDialog{}).save(s)

	s.saveTab(s.prefs.Get().Tabs[0])

	if got := s.prefs.Get(); got.Tabs[0].Path != "" || got.Rev != 0 || s.saveErr != nil {
		t.Fatalf("cancelled save changed state: %+v, %v", got, s.saveErr)
	}
}

func TestFailedSaveIsShownAndKeepsTheTabUnsaved(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "no-such-folder", "note.txt")
	s := newScreen(t, preferences{Tabs: []tab{{ID: 1, Content: "text"}}, ActiveTab: 1})
	s.saveDialog = (&fakeDialog{path: missing}).save(s)
	tt := newTester(s)

	s.saveTab(s.prefs.Get().Tabs[0])
	tt.Frame()

	if got := s.prefs.Get().Tabs[0].Path; got != "" {
		t.Fatalf("failed save remembered %q", got)
	}
	if !tt.HasText("Couldn't save the file: no such file or directory") {
		t.Fatalf("view = %q", tt.Texts())
	}
}

func TestDefaultSavePathAvoidsInvalidFilenameCharacters(t *testing.T) {
	if got := defaultSavePath(tab{Content: "a/b: c?"}); got != "a-b- c-.txt" {
		t.Fatalf("defaultSavePath = %q", got)
	}
}
