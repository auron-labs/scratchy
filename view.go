package main

import (
	"scratchy/locales"

	"github.com/auron-labs/mygo-framework/v2/onevra/components"
	"github.com/auron-labs/mygo-framework/v2/onevra/icons/lucide"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// tabEditor is a tab's editor and the buffer version last copied into the
// preferences.
type tabEditor struct {
	state   *editor.State
	version uint64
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
		{ui.Ctrl, ui.KeyTab, s.nextTab},
		{0, ui.KeyEscape, s.hide},
	}
}

// editorBindings frees the keys of the panel's shortcuts from the editor,
// which binds some of them, such as Ctrl+W, on Windows and Linux.
func (s *screen) editorBindings() []editor.Binding {
	var bindings []editor.Binding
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

func (s *screen) nextTab() { s.change((*preferences).nextTab) }

func (s *screen) closeActiveTab() { s.closeTab(s.prefs.Get().ActiveTab) }

func (s *screen) closeTab(id int) {
	delete(s.editors, id)
	s.change(func(p *preferences) { p.closeTab(id) })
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
	buffer.SetLanguage(editor.LanguageFor(t.Path))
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
		s.change(func(p *preferences) { p.setContent(id, text) })
	}
}

// view is the panel's content: the active tab's editor below the tab bar,
// which the shell draws in its header.
func (s *screen) view(c *ui.Context) {
	for _, sc := range s.shortcuts() {
		c.OnWindowShortcut(sc.mods, sc.key, sc.run)
	}
	p := s.prefs.Get()
	active := p.Tabs[p.activeIndex()]
	te := s.editorFor(active)
	ui.Column(c).Fill().Children(func() {
		editor.View(c.Key(active.ID), te.state).Grow(1).AutoFocus()
		s.statusBar(c, p)
	})
	s.syncContent(active.ID, te)
	s.settingsView(c, p)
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
		Leading: func(c *ui.Context, _ int, size float32) {
			components.Icon(c, lucide.FileText()).Size(size, size)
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

// tabActions is the shell's trailing header content: new tab and the menu.
func (s *screen) tabActions(c *ui.Context) {
	components.IconButton(c, lucide.Plus(), locales.NewTab(), components.IconButtonPlain).
		OnClick(s.addTab)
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

// statusBar reports whether the notes are saved, or why they are not.
func (s *screen) statusBar(c *ui.Context, p preferences) {
	ui.Row(c).FillWidth().Padding(6, 12).Gap(12).AlignItems(ui.Center).Children(func() {
		switch {
		case s.saveErr != nil:
			components.Text(c, locales.SaveFailed(failureReason(s.saveErr))).SingleLine().TextColor(c.Theme().Danger)
		case s.saver.Err().Get() != nil:
			components.Text(c, locales.AutosaveFailed()).SingleLine().TextColor(c.Theme().Danger)
		case p.Rev != s.savedRev.Load():
			components.Text(c, locales.StatusSaving()).SingleLine()
		default:
			components.Text(c, locales.StatusSaved()).SingleLine()
		}
	})
}
