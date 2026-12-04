package main

import (
	"github.com/auron-labs/mygo-framework/v2/onevra/theme"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Colors of the Scratchy dark theme. Chrome is the tab bar and status bar,
// raised the surfaces above the window, and subtle a quieter border than the
// default one.
var (
	colorWindow    = ui.Hex("#17181C")
	colorChrome    = ui.Hex("#111215")
	colorHover     = ui.Hex("#1C1D22")
	colorRaised    = ui.Hex("#23242B")
	colorBorder    = ui.Hex("#2C2D35")
	colorSubtle    = ui.Hex("#202127")
	colorAccent    = ui.Hex("#F4B740")
	colorOnAccent  = ui.Hex("#1B1405")
	colorSelection = ui.Hex("#F4B74038")
	colorText      = ui.Hex("#E9EAEE")
	colorSecondary = ui.Hex("#A3A5B0")
	colorTertiary  = ui.Hex("#8B8D98")
	colorSuccess   = ui.Hex("#5BD08A")
	colorError     = ui.Hex("#F27171")
)

const (
	// uiFont and monoFont are looked up on the system; MyGo falls back to its
	// own faces where they are not installed.
	uiFont, monoFont = "Inter", "JetBrains Mono"
	uiFontSize       = 13
	editorFontSize   = 13
	// captionFontSize is the status bar's text.
	captionFontSize = 11
)

// scratchyTheme is Onevra's theme with Scratchy's colors, type and radius,
// for the shell's Theme option.
func scratchyTheme(c *ui.Context) *ui.Theme {
	t := theme.Onevra(c)
	styleScratchy(t)
	return t
}

func styleScratchy(t *ui.Theme) {
	t.Dark = true
	t.Background = colorWindow
	t.Surface, t.SurfaceHover, t.SurfacePressed = colorHover, colorRaised, colorBorder
	t.Border = colorBorder
	t.Text, t.TextMuted = colorText, colorSecondary
	t.Accent, t.AccentText = colorAccent, colorOnAccent
	t.AccentHover = colorAccent.Mix(ui.RGB(255, 255, 255), 0.12)
	t.AccentPressed = colorAccent.Mix(ui.RGB(0, 0, 0), 0.12)
	t.Success, t.Danger = colorSuccess, colorError
	t.Selection = colorSelection
	t.Focus = colorAccent.Alpha(0.8)
	t.Radius = 6
	t.Font, t.FontSize = uiFont, uiFontSize
}

// editorTheme colors the editor's text, gutter and syntax.
func editorTheme() *editor.Theme {
	base := theme.DarkPalette()
	styleScratchy(base)
	et := editor.DefaultTheme(base)
	et.Background, et.Text = colorWindow, colorText
	et.LineNumber, et.ActiveLineNumber = colorTertiary, colorText
	et.ActiveLine = colorHover
	et.Selection, et.InactiveSelection = colorSelection, colorSelection.Alpha(0.5)
	et.Cursor = colorAccent
	for kind, color := range map[editor.TokenKind]ui.Color{
		editor.TokenKeyword: ui.Hex("#C7A0F5"), editor.TokenOperator: ui.Hex("#C7A0F5"), editor.TokenTag: ui.Hex("#C7A0F5"),
		editor.TokenFunction: ui.Hex("#82B8F5"), editor.TokenMeta: ui.Hex("#82B8F5"), editor.TokenType: ui.Hex("#82B8F5"),
		editor.TokenProperty: ui.Hex("#82B8F5"), editor.TokenHeading: ui.Hex("#82B8F5"),
		editor.TokenNumber: ui.Hex("#F5A97F"), editor.TokenConstant: ui.Hex("#F5A97F"), editor.TokenEscape: ui.Hex("#F5A97F"),
		editor.TokenAttribute: ui.Hex("#F5A97F"),
		editor.TokenString:    ui.Hex("#93D3A2"), editor.TokenRegexp: ui.Hex("#93D3A2"), editor.TokenCode: ui.Hex("#93D3A2"),
		editor.TokenLink:    ui.Hex("#93D3A2"),
		editor.TokenComment: colorTertiary,
	} {
		et.Tokens[kind].Color = color
	}
	return et
}
