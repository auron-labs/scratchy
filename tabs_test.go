package main

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func tabIDs(p preferences) []int {
	ids := make([]int, len(p.Tabs))
	for i, t := range p.Tabs {
		ids[i] = t.ID
	}
	return ids
}

func TestTabsAndActiveTabSurviveARestart(t *testing.T) {
	dir := t.TempDir()
	s, db := persistentScreen(t, dir)
	tt := newTester(s)
	tt.Frame()
	tt.Type("first")
	s.addTab()
	tt.Frame()
	tt.Type("second\nline")
	tt.Frame()
	s.change((*preferences).nextTab)
	if err := s.saver.Flush(t.Context()); err != nil {
		t.Fatal(err)
	}
	want := s.prefs.Get()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	restarted, reopened := persistentScreen(t, dir)
	t.Cleanup(func() { _ = reopened.Close() })
	got := restarted.prefs.Get()
	if !slices.Equal(got.Tabs, want.Tabs) || got.ActiveTab != want.ActiveTab {
		t.Fatalf("restarted tabs = %+v active %d, want %+v active %d", got.Tabs, got.ActiveTab, want.Tabs, want.ActiveTab)
	}
	if len(got.Tabs) != 2 || got.Tabs[0].Content != "first" || got.Tabs[1].Content != "second\nline" || got.ActiveTab != got.Tabs[0].ID {
		t.Fatalf("restarted preferences = %+v", got)
	}
	// The restored editor shows the stored text.
	rt := newTester(restarted)
	rt.Frame()
	if !rt.HasText("first") {
		t.Fatalf("restored view = %q", rt.Texts())
	}
}

func TestClosingTabs(t *testing.T) {
	three := func(active int) preferences {
		return preferences{Tabs: []tab{{ID: 1}, {ID: 2}, {ID: 3}}, ActiveTab: active}
	}
	for _, tc := range []struct {
		name       string
		start      preferences
		closeID    int
		wantIDs    []int
		wantActive int
	}{
		{"inactive tab keeps the active one", three(1), 3, []int{1, 2}, 1},
		{"active tab hands over to its neighbour", three(2), 2, []int{1, 3}, 3},
		{"last active tab hands over to the one before", three(3), 3, []int{1, 2}, 2},
		{"unknown tab is ignored", three(2), 9, []int{1, 2, 3}, 2},
		{"last remaining tab becomes an empty tab", preferences{Tabs: []tab{{ID: 1, Content: "x"}}, ActiveTab: 1}, 1, []int{1}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := tc.start
			p.closeTab(tc.closeID)
			if !slices.Equal(tabIDs(p), tc.wantIDs) || p.ActiveTab != tc.wantActive {
				t.Fatalf("tabs %v active %d, want %v active %d", tabIDs(p), p.ActiveTab, tc.wantIDs, tc.wantActive)
			}
			if len(p.Tabs) == 1 && tc.closeID == 1 && p.Tabs[0].Content != "" {
				t.Fatalf("remaining tab = %+v, want empty", p.Tabs[0])
			}
		})
	}
}

func TestClosingLeavesTheOriginalTabsUntouched(t *testing.T) {
	// Cell.Update requires replacing slices: the saver may still hold the old value.
	p := preferences{Tabs: []tab{{ID: 1, Content: "a"}, {ID: 2, Content: "b"}}, ActiveTab: 1}
	before := p.Tabs
	q := p
	q.closeTab(1)
	q.setContent(2, "changed")
	if before[0].Content != "a" || before[1].Content != "b" || len(before) != 2 {
		t.Fatalf("original tabs changed: %+v", before)
	}
}

func TestNewTabIsActiveAndNextTabWraps(t *testing.T) {
	p := preferences{Tabs: []tab{{ID: 1}, {ID: 4}}, ActiveTab: 1}
	p.addTab()
	if p.ActiveTab != 5 || len(p.Tabs) != 3 {
		t.Fatalf("after add: %v active %d", tabIDs(p), p.ActiveTab)
	}
	p.nextTab()
	if p.ActiveTab != 1 {
		t.Fatalf("next from the last tab = %d, want 1", p.ActiveTab)
	}
}

func TestTabTitle(t *testing.T) {
	for content, want := range map[string]string{
		"":                            "Untitled",
		" \n\t\n":                     "Untitled",
		"\n  Groceries \nmilk":        "Groceries",
		"123456789012345678901234567": "12345678901234567890123…",
	} {
		if got := tabTitle(tab{Content: content}); got != want {
			t.Errorf("tabTitle(%q) = %q, want %q", content, got, want)
		}
	}
}

func TestPanelShortcutsAndTabBar(t *testing.T) {
	s := newScreen(t, preferences{Tabs: []tab{{ID: 1, Content: "alpha"}, {ID: 2, Content: "beta"}}, ActiveTab: 1})
	tt := newTester(s)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyT)
	if got := s.prefs.Get(); len(got.Tabs) != 3 || got.ActiveTab != 3 {
		t.Fatalf("after new-tab shortcut: %v active %d", tabIDs(got), got.ActiveTab)
	}
	tt.Key(ui.Ctrl, ui.KeyTab)
	if got := s.prefs.Get().ActiveTab; got != 1 {
		t.Fatalf("Ctrl+Tab from the last tab activated %d, want 1", got)
	}
	if err := tt.Click("beta"); err != nil {
		t.Fatal(err)
	}
	if got := s.prefs.Get().ActiveTab; got != 2 {
		t.Fatalf("clicking a tab activated %d, want 2", got)
	}
	if err := tt.Click("Close tab"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Close note"); err != nil {
		t.Fatal(err)
	}
	if got := s.prefs.Get(); !slices.Equal(tabIDs(got), []int{1, 3}) || got.ActiveTab != 3 {
		t.Fatalf("after the close button: %v active %d", tabIDs(got), got.ActiveTab)
	}
	tt.Key(ui.Cmd, ui.KeyW)
	if got := s.prefs.Get(); !slices.Equal(tabIDs(got), []int{1}) || got.ActiveTab != 1 {
		t.Fatalf("closing an empty tab: %v active %d", tabIDs(got), got.ActiveTab)
	}
}

func TestClosingATabWithTextAsksFirst(t *testing.T) {
	s := newScreen(t, preferences{Tabs: []tab{{ID: 1, Content: "alpha"}, {ID: 2}}, ActiveTab: 2})
	s.hotkeys = &fakeHotkeys{registered: map[string]bool{}}
	tt := newTester(s)
	tt.Frame()
	// Typed text not yet synced to the preferences still counts.
	tt.Type("beta")
	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()
	if err := tt.Click("Cancel"); err != nil {
		t.Fatalf("no confirmation for a typed note: %v %q", err, tt.Texts())
	}
	tt.Frame()
	if got := s.prefs.Get(); !slices.Equal(tabIDs(got), []int{1, 2}) || tt.HasText("Close this note?") {
		t.Fatalf("after cancel: %v, texts %q", tabIDs(got), tt.Texts())
	}

	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()
	if err := tt.Click("Close note"); err != nil {
		t.Fatal(err)
	}
	if got := s.prefs.Get(); !slices.Equal(tabIDs(got), []int{1}) {
		t.Fatalf("after confirming: %v", tabIDs(got))
	}

	// The last tab is replaced by an empty one and the panel hides.
	s.settings.recording = true // hide ends a recording, which shows whether it ran
	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()
	if err := tt.Click("Close note"); err != nil {
		t.Fatal(err)
	}
	got := s.prefs.Get()
	if len(got.Tabs) != 1 || got.Tabs[0].Content != "" || s.settings.recording {
		t.Fatalf("after closing the last tab: %+v, hidden %v", got.Tabs, !s.settings.recording)
	}
}

func TestStatusBarCountsWordsAndCaretColumnInCharacters(t *testing.T) {
	s := newScreen(t, preferences{})
	tt := newTester(s)
	tt.Frame()
	tt.Type("héllo wörld\nab")
	tt.Frame()
	if !tt.HasText("Ln 2, Col 3") || !tt.HasText("3 words") || !tt.HasText("Plain text") {
		t.Fatalf("status = %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyT)
	tt.Frame()
	if !tt.HasText("Ln 1, Col 1") || !tt.HasText("0 words") {
		t.Fatalf("new tab status = %q", tt.Texts())
	}
}

func TestEmptyTabListsShortcutsWithoutBlockingTheEditor(t *testing.T) {
	s := newScreen(t, preferences{})
	tt := newTester(s)
	tt.Frame()
	for _, text := range []string{"New note", "Switch note", "Keep on top", "Hide Scratchy"} {
		if !tt.HasText(text) {
			t.Fatalf("empty tab lacks %q: %q", text, tt.Texts())
		}
	}
	tt.Type("hi")
	tt.Frame()
	if got := s.editors[1].state.Buffer.String(); got != "hi" {
		t.Fatalf("typing over the list reached the editor as %q", got)
	}
	if tt.HasText("Switch note") {
		t.Fatalf("shortcuts remain after typing: %q", tt.Texts())
	}
}

func TestCmdBackspaceDeletesTheLine(t *testing.T) {
	s := newScreen(t, preferences{Tabs: []tab{{ID: 1, Content: "one\ntwo\nthree"}}, ActiveTab: 1})
	tt := newTester(s)
	tt.Frame()
	st := s.editors[1].state
	st.GoTo(editor.Pos{Line: 1, Col: 3})
	tt.Key(ui.Cmd, ui.KeyBackspace)
	tt.Frame()
	if got, pos := st.Buffer.String(), st.CursorPos(); got != "one\nthree" || pos.Line != 1 {
		t.Fatalf("after Cmd+Backspace: %q, caret %+v", got, pos)
	}
}

func TestMiddleDragPutsACaretOnEachNonEmptyLine(t *testing.T) {
	s := newScreen(t, preferences{Tabs: []tab{{ID: 1, Content: "abcd\n\nabcd\nab"}}, ActiveTab: 1})
	tt := newTester(s)
	tt.Frame()
	box, ok := tt.Find("Note")
	if !ok {
		t.Fatal("no editor")
	}
	st := s.editors[1].state
	at := func(off int) (float32, float32) {
		r, _ := st.Rect(off)
		return box.X + r.X, box.Y + r.Y + r.H/2
	}
	x, y0 := at(3) // "abc|d"
	_, y1 := at(len("abcd\n\nabcd\na"))
	tt.PressButton(2, x, y0)
	tt.Move(x, y1)
	tt.ReleaseButton(2, x, y1)
	tt.Frame()
	tt.Type("-")
	tt.Frame()
	if got := st.Buffer.String(); got != "abc-d\n\nabc-d\nab-" {
		t.Fatalf("after a middle drag and typing: %q", got)
	}
}

func TestLanguagePickerChangesTheNotesLanguage(t *testing.T) {
	s := newScreen(t, preferences{Tabs: []tab{{ID: 1, Content: "x", Path: "/notes/a.go"}}, ActiveTab: 1})
	tt := newTester(s)
	tt.Frame()
	pick := func(query string) {
		t.Helper()
		if err := tt.Click("Change language"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Type(query)
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
	}
	if !tt.HasText("Go") {
		t.Fatalf("a .go note is not Go: %q", tt.Texts())
	}
	pick("plain")
	if got := s.prefs.Get().Tabs[0].Language; got != plainTextID || s.editors[1].state.Buffer.Language() != nil || !tt.HasText("Plain text") {
		t.Fatalf("after Plain text: language %q, texts %q", got, tt.Texts())
	}
	pick("py")
	if got := s.editors[1].state.Buffer.Language(); got == nil || got.Name != "Python" || s.prefs.Get().Tabs[0].Language != "Python" {
		t.Fatalf("after Python: %v, texts %q", got, tt.Texts())
	}
	if tt.HasText("Search languages") {
		t.Fatalf("the picker stayed open: %q", tt.Texts())
	}
}

func TestWordWrapToggle(t *testing.T) {
	s := newScreen(t, preferences{})
	tt := newTester(s)
	tt.Frame()
	if s.editors[1].state.SoftWrap {
		t.Fatal("lines wrap by default")
	}
	if err := tt.Click("Wrap lines"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !s.prefs.Get().WordWrap || !s.editors[1].state.SoftWrap {
		t.Fatal("the toggle did not wrap lines")
	}
	if err := tt.Click("Stop wrapping lines"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if s.prefs.Get().WordWrap || s.editors[1].state.SoftWrap {
		t.Fatal("the toggle did not stop wrapping lines")
	}
}
