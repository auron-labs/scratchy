package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

// MyGo's accelerator parser is internal, so the recorder writes the accelerator
// syntax itself: "+"-joined modifiers then a key, as "CmdOrCtrl+Shift+Space".

var (
	// errModifierOnly marks a press of a modifier alone, which the recorder
	// ignores while it waits for the key.
	errModifierOnly = errors.New("modifier only")
	// errNeedsModifier rejects a key pressed without Ctrl, Alt, Shift or Cmd:
	// as a global shortcut it would take that key from every app.
	errNeedsModifier = errors.New("a hotkey needs a modifier")
	// errUnsupportedKey rejects keys MyGo's accelerators have no name for.
	errUnsupportedKey = errors.New("unsupported key")
)

// acceleratorKeys names the keys a hotkey can use, as MyGo's accelerators do.
var acceleratorKeys = map[ui.Key]string{
	ui.KeyA:            "A",
	ui.KeyB:            "B",
	ui.KeyC:            "C",
	ui.KeyD:            "D",
	ui.KeyE:            "E",
	ui.KeyF:            "F",
	ui.KeyG:            "G",
	ui.KeyH:            "H",
	ui.KeyI:            "I",
	ui.KeyJ:            "J",
	ui.KeyK:            "K",
	ui.KeyL:            "L",
	ui.KeyM:            "M",
	ui.KeyN:            "N",
	ui.KeyO:            "O",
	ui.KeyP:            "P",
	ui.KeyQ:            "Q",
	ui.KeyR:            "R",
	ui.KeyS:            "S",
	ui.KeyT:            "T",
	ui.KeyU:            "U",
	ui.KeyV:            "V",
	ui.KeyW:            "W",
	ui.KeyX:            "X",
	ui.KeyY:            "Y",
	ui.KeyZ:            "Z",
	ui.Key0:            "0",
	ui.Key1:            "1",
	ui.Key2:            "2",
	ui.Key3:            "3",
	ui.Key4:            "4",
	ui.Key5:            "5",
	ui.Key6:            "6",
	ui.Key7:            "7",
	ui.Key8:            "8",
	ui.Key9:            "9",
	ui.KeyF1:           "F1",
	ui.KeyF2:           "F2",
	ui.KeyF3:           "F3",
	ui.KeyF4:           "F4",
	ui.KeyF5:           "F5",
	ui.KeyF6:           "F6",
	ui.KeyF7:           "F7",
	ui.KeyF8:           "F8",
	ui.KeyF9:           "F9",
	ui.KeyF10:          "F10",
	ui.KeyF11:          "F11",
	ui.KeyF12:          "F12",
	ui.KeySpace:        "Space",
	ui.KeyTab:          "Tab",
	ui.KeyEnter:        "Enter",
	ui.KeyBackspace:    "Backspace",
	ui.KeyDelete:       "Delete",
	ui.KeyInsert:       "Insert",
	ui.KeyHome:         "Home",
	ui.KeyEnd:          "End",
	ui.KeyPageUp:       "PageUp",
	ui.KeyPageDown:     "PageDown",
	ui.KeyUp:           "Up",
	ui.KeyDown:         "Down",
	ui.KeyLeft:         "Left",
	ui.KeyRight:        "Right",
	ui.KeyEscape:       "Escape",
	ui.KeyMinus:        "-",
	ui.KeyEqual:        "=",
	ui.KeyComma:        ",",
	ui.KeyPeriod:       ".",
	ui.KeySlash:        "/",
	ui.KeySemicolon:    ";",
	ui.KeyQuote:        "'",
	ui.KeyBracketLeft:  "[",
	ui.KeyBracketRight: "]",
	ui.KeyBackslash:    "\\",
	ui.KeyBackquote:    "`",
}

var acceleratorModifiers = []string{"CmdOrCtrl", "Ctrl", "Alt", "Shift", "Super"}

// formatAccelerator writes mods and key as an accelerator. cmd is the
// platform's shortcut modifier (ui.Cmd), written portably as CmdOrCtrl.
func formatAccelerator(mods ui.Modifiers, key ui.Key, cmd ui.Modifiers) (string, error) {
	name, ok := acceleratorKeys[key]
	if !ok {
		return "", errUnsupportedKey
	}
	if mods&(ui.Shift|ui.Ctrl|ui.Alt|ui.Super) == 0 {
		return "", errNeedsModifier
	}
	var parts []string
	for _, m := range []struct {
		mod  ui.Modifiers
		name string
	}{{ui.Ctrl, "Ctrl"}, {ui.Super, "Super"}} {
		switch {
		case m.mod == cmd && mods&m.mod != 0:
			parts = append(parts, "CmdOrCtrl")
		case mods&m.mod != 0:
			parts = append(parts, m.name)
		}
	}
	if mods&ui.Alt != 0 {
		parts = append(parts, "Alt")
	}
	if mods&ui.Shift != 0 {
		parts = append(parts, "Shift")
	}
	return strings.Join(append(parts, name), "+"), nil
}

// acceleratorFromEvent is the accelerator a key press spells. A modifier
// pressed alone gives errModifierOnly.
func acceleratorFromEvent(ev ui.InputEvent) (string, error) {
	key := ev.Key
	if key == ui.KeyUnknown {
		key = ev.PhysicalKey
	}
	if key == ui.KeyUnknown {
		return "", errModifierOnly
	}
	return formatAccelerator(ev.Mods, key, ui.Cmd)
}

// validateHotkey accepts what formatAccelerator writes: modifiers, then a key.
func validateHotkey(accelerator string) error {
	parts := strings.Split(accelerator, "+")
	if len(parts) < 2 || parts[len(parts)-1] == "" {
		return errors.New("a hotkey is modifiers and a key, as CmdOrCtrl+L")
	}
	for _, mod := range parts[:len(parts)-1] {
		if !slices.Contains(acceleratorModifiers, mod) {
			return fmt.Errorf("unknown modifier %q", mod)
		}
	}
	return nil
}

// keycapLabel writes an accelerator as a keycap shows it: macOS glyphs
// ("⌘ L"), else names ("Ctrl + L").
func keycapLabel(accelerator, goos string) string {
	parts := strings.Split(accelerator, "+")
	mac := goos == "darwin"
	glyphs := map[string]string{"CmdOrCtrl": "Ctrl", "Ctrl": "Ctrl", "Alt": "Alt", "Shift": "Shift", "Super": "Super"}
	if mac {
		glyphs = map[string]string{"CmdOrCtrl": "⌘", "Super": "⌘", "Ctrl": "⌃", "Alt": "⌥", "Shift": "⇧"}
	} else if goos == "windows" {
		glyphs["Super"] = "Win"
	}
	for i, part := range parts[:len(parts)-1] {
		parts[i] = glyphs[part]
	}
	if mac {
		return strings.Join(parts, " ")
	}
	return strings.Join(parts, " + ")
}
