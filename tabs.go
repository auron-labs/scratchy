package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"scratchy/locales"
	"slices"
	"strings"
)

// titleMax is the longest tab title, in runes, before it is cut with an ellipsis.
const titleMax = 24

// tab is one note. Its fields are persisted as JSON.
type tab struct {
	ID      int    `json:"id"`
	Content string `json:"content"`
	// Path is the file the note was last saved to.
	Path string `json:"path,omitempty"`
	// Language is the name of the language chosen for the note, or
	// plainTextID; empty takes it from Path.
	Language string `json:"language,omitempty"`
}

func validateTabs(tabs []tab) error {
	if len(tabs) == 0 {
		return errors.New("at least one tab is required")
	}
	seen := make(map[int]bool, len(tabs))
	for _, t := range tabs {
		if seen[t.ID] {
			return fmt.Errorf("duplicate tab id %d", t.ID)
		}
		seen[t.ID] = true
	}
	return nil
}

func (p preferences) tabIndex(id int) int {
	return slices.IndexFunc(p.Tabs, func(t tab) bool { return t.ID == id })
}

// activeIndex is the position of the active tab; load guarantees it exists.
func (p preferences) activeIndex() int { return max(p.tabIndex(p.ActiveTab), 0) }

// The methods below run inside Cell.Update, which requires replacing rather
// than mutating the slice reachable from the previous value.

func (p *preferences) addTab() {
	id := 1
	for _, t := range p.Tabs {
		id = max(id, t.ID+1)
	}
	p.Tabs = append(slices.Clone(p.Tabs), tab{ID: id})
	p.ActiveTab = id
}

// closeTab removes a tab and activates its neighbour. The last tab is
// replaced by an empty one.
func (p *preferences) closeTab(id int) {
	i := p.tabIndex(id)
	if i < 0 {
		return
	}
	wasActive := id == p.ActiveTab
	p.Tabs = slices.Delete(slices.Clone(p.Tabs), i, i+1)
	if len(p.Tabs) == 0 {
		p.addTab()
		return
	}
	if wasActive {
		p.ActiveTab = p.Tabs[min(i, len(p.Tabs)-1)].ID
	}
}

func (p *preferences) selectTab(id int) {
	if p.tabIndex(id) >= 0 {
		p.ActiveTab = id
	}
}

// nextTab activates the following tab, wrapping around.
func (p *preferences) nextTab() {
	p.ActiveTab = p.Tabs[(p.activeIndex()+1)%len(p.Tabs)].ID
}

func (p *preferences) setPath(id int, path string) {
	i := p.tabIndex(id)
	if i < 0 {
		return
	}
	p.Tabs = slices.Clone(p.Tabs)
	p.Tabs[i].Path = path
}

func (p *preferences) setLanguage(id int, language string) {
	i := p.tabIndex(id)
	if i < 0 {
		return
	}
	p.Tabs = slices.Clone(p.Tabs)
	p.Tabs[i].Language = language
}

func (p *preferences) setContent(id int, content string) {
	i := p.tabIndex(id)
	if i < 0 {
		return
	}
	p.Tabs = slices.Clone(p.Tabs)
	p.Tabs[i].Content = content
}

// tabTitle is the name of the file the note was saved to, else its first
// non-empty line, shortened, or "Untitled".
func tabTitle(t tab) string {
	if t.Path != "" {
		return filepath.Base(t.Path)
	}
	for line := range strings.Lines(t.Content) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if runes := []rune(line); len(runes) > titleMax {
			return string(runes[:titleMax-1]) + "…"
		}
		return line
	}
	return locales.Untitled()
}
