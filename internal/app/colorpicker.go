package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Licoy/huncrow/internal/colortheme"
	"github.com/Licoy/huncrow/internal/icons"
	"github.com/Licoy/huncrow/internal/theme"
	"github.com/Licoy/huncrow/locales"
)

// colorPicker is the state of a color setting's picker: the setting it
// picks a color for, and the hex the user typed in its own field.
type colorPicker struct {
	// open tells which setting's picker shows, empty for none.
	open string
	// custom is the hex the user typed, kept between the picks so that
	// the field does not lose what was typed while the picker is closed.
	custom string
}

// colorPickerPresets are the colors the picker offers, the ones the
// terminals and editors use most, as VS Code's color picker offers its
// theme's.
var colorPickerPresets = []string{
	"#ffffff", "#f8f8f2", "#d4d4d4", "#9e9e9e", "#6a6a6a", "#3c3c3c", "#1e1e1e", "#000000",
	"#ff5f56", "#ffbd2e", "#27c93f", "#0db9d7", "#007acc", "#7f52ff", "#e6007e", "#a26769",
	"#f14c4c", "#e5c07b", "#98c379", "#56b6c2", "#61afef", "#c678dd", "#d19a66", "#abb2bf",
	"#282c34", "#1b1f23", "#0d1117", "#161b22", "#21262d", "#30363d", "#3d444d", "#484f58",
}

// colorSwatch is one color of the picker, drawn as a square of it.
func colorSwatch(c *ui.Context, hex string, size float32) ui.Element {
	col := ui.Color{A: 255}
	if parsed, ok := colortheme.ParseHex(hex); ok {
		col = ui.Color{R: parsed.R, G: parsed.G, B: parsed.B, A: parsed.A}
	}
	return ui.Box(c).Size(size, size).Radius(theme.RadiusS).Background(col)
}

// colorPickerControl renders the control of a color setting: a button
// showing the color it holds, which opens a picker of preset colors and a
// field for a color of one's own. An empty value follows the theme, and the
// picker says so.
func (w *Workbench) colorPickerControl(c *ui.Context, p *theme.Palette, key string, value *string) {
	pg := &w.page
	current := strings.TrimSpace(*value)
	label := settingName(key)

	// The button showing the color: a swatch of it and the hex, or the
	// theme's own color when the setting follows the theme.
	trigger := ui.ButtonBase(c).Width(theme.SettingControl).Height(theme.ButtonHeight).
		Padding(0, theme.Space10).Gap(theme.Space8).Radius(theme.RadiusM).
		Background(p.Elev).Border(theme.Hairline, p.Line).Label(label).Cursor(ui.CursorPointer)
	if trigger.Hovered() || trigger.Pressed() {
		trigger.Background(p.Hover.Over(p.Elev))
	}
	trigger.Children(func() {
		if current == "" {
			ui.Icon(c, icons.Palette).FontSize(theme.IconSmall).TextColor(p.Text3).Shrink(0)
			ui.Text(c, locales.SettingColorFollowTheme()).FontSize(theme.FontUI).TextColor(p.Text).
				Grow(1).MinWidth(0).SingleLine()
		} else {
			ui.Box(c).Size(theme.ButtonHeight-12, theme.ButtonHeight-12).Radius(theme.RadiusS).
				Background(paletteColor(current)).Shrink(0)
			ui.Text(c, current).FontSize(theme.FontUI).TextColor(p.Text).
				Grow(1).MinWidth(0).SingleLine()
		}
		ui.Icon(c, icons.ChevronDown).FontSize(theme.IconSmall).TextColor(p.Text3).Shrink(0)
	})

	open := pg.colorPicker.open == key
	if trigger.Clicked() {
		if open {
			pg.colorPicker.open = ""
		} else {
			pg.colorPicker.open = key
			pg.colorPicker.custom = current
		}
		open = !open
	}
	if !open {
		return
	}

	// The picker: the presets, a field for one's own color, and a way
	// back to the theme's own.
	ui.Overlay(c, func() {
		panel := ui.Column(c.Key("color-picker-panel")).
			AttachTo(trigger, ui.AnchorBottomStart, ui.AnchorTopStart).
			AttachEdgeMargin(theme.Space8).
			Width(theme.ColorPickerWidth).Padding(theme.Space10).Gap(theme.Space8).
			Radius(theme.RadiusL).Clip().AlignItems(ui.Stretch).
			Background(p.Elev).Border(theme.Hairline, p.Line).Role(ui.RoleDialog).
			Label(locales.SettingColorPickerTitle())
		theme.ShadowPopover.On(panel, p)

		panel.Children(func() {
			// The presets, in rows of eight.
			rows := (len(colorPickerPresets) + 7) / 8
			for r := range rows {
				ui.Row(c).Gap(theme.Space6).Children(func() {
					for i := range 8 {
						idx := r*8 + i
						if idx >= len(colorPickerPresets) {
							break
						}
						hex := colorPickerPresets[idx]
						cell := ui.ButtonBase(c).Size(theme.ColorSwatchSize, theme.ColorSwatchSize).
							Radius(theme.RadiusS).Label(hex).Cursor(ui.CursorPointer).
							Background(ui.Transparent)
						cell.Children(func() {
							colorSwatch(c, hex, theme.ColorSwatchSize)
						})
						if hex == current {
							cell.Border(2, p.Accent)
						} else if cell.Hovered() {
							cell.Border(1, p.Text3)
						}
						if cell.Clicked() {
							*value = hex
							pg.colorPicker.open = ""
							pg.colorPicker.custom = hex
						}
					}
				})
			}

			// A color of one's own.
			ui.Row(c).Gap(theme.Space6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, locales.SettingColorCustom()).FontSize(theme.FontSmall).
					TextColor(p.Text2).Shrink(0)
				in := ui.TextInputBase(c.Key("color-picker-custom"), &pg.colorPicker.custom).
					Grow(1).MinWidth(0).Height(theme.ButtonHeight-6).
					Placeholder("#rrggbb").Label(locales.SettingColorCustom())
				if in.Submitted() {
					hex := normalizeHexColor(pg.colorPicker.custom)
					if hex != "" {
						*value = hex
						pg.colorPicker.custom = hex
						pg.colorPicker.open = ""
					}
				}
			})

			// Back to the theme's own color.
			ui.Row(c).Gap(theme.Space6).AlignItems(ui.Center).Children(func() {
				follow := ui.ButtonBase(c).Height(theme.ButtonHeight-6).Padding(0, theme.Space10).
					Radius(theme.RadiusS).Label(locales.SettingColorFollowTheme()).
					Cursor(ui.CursorPointer).Background(p.Chrome).
					Border(theme.Hairline, p.Line)
				follow.Children(func() {
					ui.Icon(c, icons.Palette).FontSize(theme.IconSmall).TextColor(p.Text3).Shrink(0)
					ui.Text(c, locales.SettingColorFollowTheme()).FontSize(theme.FontSmall).TextColor(p.Text2)
				})
				if follow.Clicked() {
					*value = ""
					pg.colorPicker.open = ""
					pg.colorPicker.custom = ""
				}
			})
		})

		if panel.PressedOutside() || panel.OverlayShortcut(0, ui.KeyEscape) {
			pg.colorPicker.open = ""
		}
	})
}

// paletteColor is the color hex names, or a gray when it names none.
func paletteColor(hex string) ui.Color {
	parsed, ok := colortheme.ParseHex(hex)
	if !ok {
		return ui.Color{R: 128, G: 128, B: 128, A: 255}
	}
	return ui.Color{R: parsed.R, G: parsed.G, B: parsed.B, A: parsed.A}
}

// normalizeHexColor is hex as #rrggbb, or empty when it names no color.
func normalizeHexColor(hex string) string {
	hex = strings.TrimSpace(hex)
	if hex == "" {
		return ""
	}
	parsed, ok := colortheme.ParseHex(hex)
	if !ok {
		return ""
	}
	return fmt.Sprintf("#%02x%02x%02x", parsed.R, parsed.G, parsed.B)
}
