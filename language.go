package main

import (
	"scratchy/locales"
	"slices"
	"strings"

	"github.com/auron-labs/mygo-framework/v2/onevra/components"
	"github.com/auron-labs/mygo-framework/v2/onevra/components/command"
	"github.com/auron-labs/mygo-framework/v2/onevra/icons/lucide"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// plainTextID is the language of a note shown as plain text, whatever its
// file name.
const plainTextID = "plaintext"

// tabLanguage is the language chosen for t, else the one its file name gives.
func tabLanguage(t tab) *editor.Language {
	if t.Language != "" {
		return editor.LanguageNamed(t.Language)
	}
	return editor.LanguageFor(t.Path)
}

// languagePicker is the searchable list of languages the active note can
// be shown as.
type languagePicker struct {
	open  bool
	state command.State
	items []command.Item
}

// openLanguagePicker lists Plain text, then every language by name, with
// the active note's marked and active.
func (s *screen) openLanguagePicker() {
	p := s.prefs.Get()
	current := plainTextID
	if l := tabLanguage(p.Tabs[p.activeIndex()]); l != nil {
		current = l.Name
	}
	languages := slices.SortedFunc(slices.Values(editor.Languages()), func(a, b *editor.Language) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	items := make([]command.Item, 1, 1+len(languages))
	items[0] = command.Item{ID: plainTextID, Title: locales.PlainText(), Keywords: []string{"txt"}}
	for _, l := range languages {
		keywords := make([]string, len(l.Extensions))
		for i, ext := range l.Extensions {
			keywords[i] = strings.TrimPrefix(ext, ".")
		}
		items = append(items, command.Item{ID: l.Name, Title: l.Name, Keywords: keywords})
	}
	for i := range items {
		if items[i].ID == current {
			items[i].Trailing = func(c *ui.Context) {
				components.Icon(c, lucide.Check()).Size(14, 14).TextColor(colorAccent)
			}
		}
	}
	s.languages.items = items
	s.languages.state.Query, s.languages.state.ActiveID = "", current
	s.languages.open = true
}

func (s *screen) languagePickerView(c *ui.Context) {
	command.CommandDialog(c, &s.languages.open, &s.languages.state, s.languages.items, command.Options{
		SearchLabel: locales.SearchLanguages(),
		Placeholder: locales.SearchLanguages(),
		OnActivate:  s.chooseLanguage,
	}, components.DialogOptions{Label: locales.ChangeLanguage()})
}

// chooseLanguage shows the active note as language, a language's name or
// plainTextID.
func (s *screen) chooseLanguage(language string) {
	s.languages.open = false
	id := s.prefs.Get().ActiveTab
	s.change(func(p *preferences) { p.setLanguage(id, language) })
	if te, ok := s.editors[id]; ok {
		te.state.Buffer.SetLanguage(editor.LanguageNamed(language))
	}
}
