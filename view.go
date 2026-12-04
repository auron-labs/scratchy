package main

import (
	"runtime"
	"scratchy/locales"
	"strings"
	"unicode/utf8"

	"github.com/auron-labs/mygo-framework/v2/onevra/components"
	"github.com/auron-labs/mygo-framework/v2/onevra/icons/lucide"
	"github.com/auron-labs/mygo-framework/v2/onevra/shells/plain"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// tabEditor is a tab's editor and the buffer version last copied into the
// preferences.
type tabEditor struct {
	state   *editor.State
	version uint64
	// words is the word count at version, kept so the status bar need not
	// scan the text every frame.
	words int
}

// shortcut is a key the panel handles while it has the keyboard.
type shortcut struct {
	mods ui.Modifiers
	key  ui.Key
	run  func()
}

func (s *screen) shortcuts() []shortcut {
	return []shortcut{
		{ui.Cmd, ui.KeyT, s.addTab},
		{ui.Cmd, ui.KeyW, s.closeActiveTab},
		{ui.Cmd, ui.KeyS, s.saveActiveTab},
		{ui.Cmd, ui.KeyP, s.togglePinned},
		{ui.Ctrl, ui.KeyTab, s.nextTab},
		{0, ui.KeyEscape, s.hide},
	}
}

// editorBindings frees the keys of the panel's shortcuts from the editor,
// which binds some of them, such as Ctrl+W, on Windows and Linux. The
// editor's delete-to-line-start key deletes the whole line instead.
func (s *screen) editorBindings() []editor.Binding {
	deleteLine := ui.Ctrl | ui.Shift
	if runtime.GOOS == "darwin" {
		deleteLine = ui.Cmd
	}
	bindings := []editor.Binding{{Mods: deleteLine, Key: ui.KeyBackspace, Command: editor.DeleteLine}}
	for _, sc := range s.shortcuts() {
		if sc.key != ui.KeyEscape {
			bindings = append(bindings, editor.Binding{Mods: sc.mods, Key: sc.key, Command: editor.NoCommand})
		}
	}
	return bindings
}

// hide hides the panel. A hotkey being recorded is given back first: the
// panel can no longer take the new one.
func (s *screen) hide() {
	s.cancelRecording()
	if s.win != nil {
		s.win.Hide()
	}
}

func (s *screen) addTab() { s.change((*preferences).addTab) }

func (s *screen) togglePinned() { s.change(func(p *preferences) { p.Pinned = !p.Pinned }) }

func (s *screen) toggleWordWrap() { s.change(func(p *preferences) { p.WordWrap = !p.WordWrap }) }

func (s *screen) nextTab() { s.change((*preferences).nextTab) }

func (s *screen) closeActiveTab() { s.closeTab(s.prefs.Get().ActiveTab) }

// closeTab closes a tab, asking first when it holds text.
func (s *screen) closeTab(id int) {
	p := s.prefs.Get()
	i := p.tabIndex(id)
	if i < 0 {
		return
	}
	// The buffer can be ahead of the preferences until the next frame syncs it.
	text := p.Tabs[i].Content
	if te, ok := s.editors[id]; ok {
		text = te.state.Buffer.String()
	}
	if strings.TrimSpace(text) != "" {
		s.confirmClose = id
		return
	}
	s.removeTab(id)
}

// removeTab closes a tab. The last tab is replaced by an empty one and the
// panel hides.
func (s *screen) removeTab(id int) {
	last := len(s.prefs.Get().Tabs) == 1
	delete(s.editors, id)
	s.change(func(p *preferences) { p.closeTab(id) })
	if last {
		s.hide()
	}
}

func (s *screen) confirmCloseView(c *ui.Context) {
	open := s.confirmClose != 0
	result := components.AlertDialog(c, &open, components.AlertDialogOptions{
		Title:        locales.CloseNoteTitle(),
		Message:      locales.CloseNoteMessage(),
		ConfirmLabel: locales.CloseNote(),
		CancelLabel:  locales.Cancel(),
	})
	if result == components.DialogConfirmed {
		s.removeTab(s.confirmClose)
	}
	if !open {
		s.confirmClose = 0
	}
}

// editorFor returns the editor of t, creating it from the stored text on first use.
func (s *screen) editorFor(t tab) *tabEditor {
	if te, ok := s.editors[t.ID]; ok {
		return te
	}
	if s.editors == nil {
		s.editors = map[int]*tabEditor{}
	}
	buffer := editor.NewBuffer(t.Content)
	buffer.SetLanguage(tabLanguage(t))
	te := &tabEditor{
		state: &editor.State{
			Buffer:      buffer,
			Placeholder: locales.EditorPlaceholder(),
			Label:       locales.EditorLabel(),
			Font:        ui.Font{Family: monoFont, Size: editorFontSize},
			Theme:       editorTheme(),
			Bindings:    s.editorBindings(),
		},
		version: buffer.Version(),
		words:   len(strings.Fields(t.Content)),
	}
	s.editors[t.ID] = te
	return te
}

// syncContent copies the text into the preferences when an edit changed it, so
// the saver persists every edit without the view polling for text.
func (s *screen) syncContent(id int, te *tabEditor) {
	buffer := te.state.Buffer
	if v := buffer.Version(); v != te.version {
		te.version = v
		text := buffer.String()
		te.words = len(strings.Fields(text))
		s.change(func(p *preferences) { p.setContent(id, text) })
	}
}

// view is the panel's content, which extends behind the shell's header: a
// chrome bar there carries the tab bar the shell draws over it.
func (s *screen) view(c *ui.Context) {
	for _, sc := range s.shortcuts() {
		c.OnWindowShortcut(sc.mods, sc.key, sc.run)
	}
	p := s.prefs.Get()
	active := p.Tabs[p.activeIndex()]
	te := s.editorFor(active)
	te.state.SoftWrap = p.WordWrap
	header := plain.HeaderHeight(c)
	ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(header).Background(colorChrome)
	ui.Column(c).Fill().Padding(header, 0, 0, 0).Children(func() {
		ui.Box(c).FillWidth().Height(1).Background(colorSubtle)
		ui.Box(c).Grow(1).FillWidth().Children(func() {
			editor.View(c.Key(active.ID), te.state).Fill().AutoFocus()
			if te.state.Buffer.Len() == 0 {
				emptyHints(c, p.Hotkey)
			}
		})
		s.statusBar(c, p, te)
	})
	s.syncContent(active.ID, te)
	s.settingsView(c, p)
	s.confirmCloseView(c)
	s.languagePickerView(c)
}

// tabBar is the shell's leading header content: one tab per note, with a close
// button on the active one.
func (s *screen) tabBar(c *ui.Context) {
	p := s.prefs.Get()
	titles := make([]string, len(p.Tabs))
	for i, t := range p.Tabs {
		titles[i] = tabTitle(t)
	}
	selected := p.activeIndex()
	tabs := components.TabsWith(c, &selected, components.TabsOptions{
		Variant: components.TabsHighlight,
		Leading: func(c *ui.Context, i int, size float32) {
			icon := components.Icon(c, lucide.FileText()).Size(size, size)
			if i == selected {
				icon.TextColor(colorAccent)
			}
		},
		Trailing: func(c *ui.Context, i int, _ float32) {
			if i != p.activeIndex() {
				return
			}
			id := p.Tabs[i].ID
			components.IconButton(c.Key(id), lucide.X(), locales.CloseTab(), components.IconButtonCompact).
				OnClick(func() { s.closeTab(id) })
		},
	}, titles...)
	tabs.List.Label(locales.TabListLabel())
	if selected != p.activeIndex() {
		id := p.Tabs[selected].ID
		s.change(func(p *preferences) { p.selectTab(id) })
	}
}

// tabActions is the shell's trailing header content: new tab, pin and the menu.
func (s *screen) tabActions(c *ui.Context) {
	components.IconButton(c, lucide.Plus(), locales.NewTab(), components.IconButtonPlain).
		Size(28, 28).Background(colorAccent).TextColor(colorOnAccent).OnClick(s.addTab)
	pinned := s.prefs.Get().Pinned
	icon, label, color := lucide.Pin(), locales.KeepOnTop(), colorSecondary
	if pinned {
		icon, label, color = lucide.PinOff(), locales.StopKeepingOnTop(), colorAccent
	}
	components.IconButton(c, icon, label, components.IconButtonPlain).TextColor(color).OnClick(s.togglePinned)
	more := components.IconButton(c, lucide.Ellipsis(), locales.MoreActions(), components.IconButtonPlain)
	components.MenuButton(c, more, func(m *components.Menu) {
		if m.Item(locales.Settings()).Chosen() {
			s.settings.open = true
		}
		if m.Item(locales.Quit()).Chosen() {
			mygo.App.Quit()
		}
	})
}

// statusBar reports whether the notes are saved, or why they are not, then
// where the caret is, with the hotkey that hides the panel at the right.
func (s *screen) statusBar(c *ui.Context, p preferences, te *tabEditor) {
	ui.Box(c).FillWidth().Height(1).Background(colorSubtle)
	ui.Row(c).FillWidth().Background(colorChrome).Padding(6, 12).Gap(16).AlignItems(ui.Center).
		TextColor(colorSecondary).FontSize(captionFontSize).Children(func() {
		s.saveStatus(c, p)
		s.hotkeyStatus(c)
		language := locales.PlainText()
		if l := te.state.Buffer.Language(); l != nil {
			language = l.Name
		}
		if statusButton(c.Key("language"), language, locales.ChangeLanguage()).Clicked() {
			s.openLanguagePicker()
		}
		wrap, wrapColor := locales.WrapLines(), colorSecondary
		if p.WordWrap {
			wrap, wrapColor = locales.StopWrappingLines(), colorAccent
		}
		components.IconButton(c.Key("wordWrap"), lucide.TextWrap(), wrap, components.IconButtonCompact).
			TextColor(wrapColor).OnClick(s.toggleWordWrap)
		pos := te.state.CursorPos()
		column := utf8.RuneCountInString(te.state.Buffer.Line(pos.Line)[:pos.Col]) + 1
		caption(c, locales.CursorPosition(pos.Line+1, column))
		caption(c, locales.WordCount(te.words))
		ui.Spacer(c)
		caption(c, locales.Hide())
		keycap(c, keycapLabel(p.Hotkey, runtime.GOOS))
	})
}

func caption(c *ui.Context, text string) ui.Element {
	return components.Text(c, text).SingleLine().FontSize(captionFontSize)
}

// statusButton is a caption that can be clicked, with label its accessible name.
func statusButton(c *ui.Context, text, label string) ui.Element {
	b := components.Button(c, "", components.ButtonGhost).Padding(0, 4).TextColor(colorSecondary).Label(label)
	b.Children(func() { caption(c, text) })
	return b
}

// hotkeyStatus says when the hotkey is unavailable, and offers the settings
// where it can be changed.
func (s *screen) hotkeyStatus(c *ui.Context) {
	if s.settings.hotkeyUnavailable == "" {
		return
	}
	caption(c, s.settings.hotkeyUnavailable).TextColor(colorError)
	if components.Button(c, locales.Change(), components.ButtonLink).Clicked() {
		s.settings.open = true
	}
}

// saveStatus shows ✓ Saved, Saving…, or what went wrong.
func (s *screen) saveStatus(c *ui.Context, p preferences) {
	switch {
	case s.saveErr != nil:
		caption(c, locales.SaveFailed(failureReason(s.saveErr))).TextColor(colorError)
	case s.saver.Err().Get() != nil:
		caption(c, locales.AutosaveFailed()).TextColor(colorError)
	case p.Rev != s.savedRev.Load():
		caption(c, locales.StatusSaving())
	default:
		ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
			components.Icon(c, lucide.Check()).Size(12, 12).TextColor(colorSuccess)
			caption(c, locales.StatusSaved())
		})
	}
}

// keycap draws a key combination as a small raised key.
func keycap(c *ui.Context, label string) {
	ui.Row(c).Padding(2, 6).Radius(4).Background(colorRaised).Border(1, colorBorder).Children(func() {
		caption(c, label).TextColor(colorText)
	})
}

// emptyHints lists the panel's shortcuts over an empty note. It takes no
// pointer input, so clicks and typing reach the editor beneath.
func emptyHints(c *ui.Context, hotkey string) {
	rows := []struct{ label, accelerator string }{
		{locales.HintNewNote(), "CmdOrCtrl+T"},
		{locales.HintSwitchNote(), "Ctrl+Tab"},
		{locales.KeepOnTop(), "CmdOrCtrl+P"},
		{locales.HintHide(), hotkey},
	}
	ui.Column(c).Absolute().Top(0).Right(0).Bottom(0).Left(0).PassThrough().
		AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		ui.Column(c).Width(260).Gap(8).PassThrough().Children(func() {
			for _, r := range rows {
				ui.Row(c.Key(r.label)).FillWidth().Height(24).AlignItems(ui.Center).PassThrough().Children(func() {
					components.Text(c, r.label).TextColor(colorSecondary)
					ui.Spacer(c)
					keycap(c, keycapLabel(r.accelerator, runtime.GOOS))
				})
			}
		})
	})
}
