package app

import (
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/Licoy/huncrow/internal/theme"
	"github.com/Licoy/huncrow/locales"
)

// renderFindBar builds the editor's find bar into bar: the query with the
// options of the search, the count of the matches and the buttons going
// through them, and the replacement below it while replacing.
//
// It is the bar MyGo draws, drawn with the app's own colors and texts, so
// that the replacement field takes the focus when the bar replaces, and
// its text is selected, as a paste then replaces it: MyGo's bar always
// gives the focus to the query, which cannot be told otherwise.
func (w *Workbench) renderFindBar(c *ui.Context, bar ui.Element, f *editor.FindBar, t *docTab, p *theme.Palette) {
	t.findBarSeen = true
	bar.Bind(&t.findBarHandle)
	// The focus is in the bar, which the double shift search must not take.
	w.pendingFocus = t.findBarHandle
	if !t.findBarWasOpen {
		t.findBarWasOpen = true
		w.cancelVimPromptForTab(t)
		if t.vim != nil {
			t.vim.clearTransientMessage()
		}
	}
	// field is a field of the bar: the text, the options inside it, and
	// what to do with it once it is built.
	field := func(value *string, placeholder string, invalid bool, input func(ui.Element) ui.Element, inside func(), after func(ui.Element)) {
		box := ui.Row(c).AlignItems(ui.Center).MaxWidth(theme.FindBarFieldWidth).
			Padding(0, theme.Space4, 0, 0).Background(p.Base).Radius(theme.RadiusS)
		var in ui.Element
		box.Children(func() {
			in = input(ui.TextInputBase(c, value).Grow(1).MinWidth(0).Placeholder(placeholder).
				Label(placeholder).
				Padding(theme.Space3, theme.Space8).FontSize(theme.FontSmall).FocusRing(false).Invalid(invalid))
			if inside != nil {
				inside()
			}
		})
		if after != nil {
			after(in)
		}
		// The border tells an invalid query, as the fields of the app do.
		border := p.Line
		switch {
		case invalid:
			border = p.Deleted
		case in.Focused():
			border = p.Accent
		}
		box.Border(theme.Hairline, border)
	}
	button := func(label, tip string) ui.Element {
		b := ui.ButtonBase(c).Padding(theme.Space4, theme.Space8).Radius(theme.RadiusS).
			Label(tip).Tooltip(tip).KeepFocus()
		b.Children(func() { ui.Text(c, label).FontSize(theme.FontSmall) })
		return b
	}
	toggle := func(on *bool, label, tip string) {
		b := ui.ToggleBase(c, on).Padding(theme.Space4, theme.Space8).Radius(theme.RadiusS).
			Label(tip).Tooltip(tip).KeepFocus()
		if *on {
			b.Background(p.Accent.Alpha(0.2)).TextColor(p.Accent)
		}
		b.Children(func() { ui.Text(c, label).FontSize(theme.FontCaption) })
	}
	row := func(children func()) {
		ui.Row(c).Gap(theme.Space4).AlignItems(ui.Center).Children(children)
	}
	bar.Gap(theme.Space4).Padding(theme.Space6).Background(p.Elev).
		Border(theme.Hairline, p.Line).Radius(theme.RadiusM)
	theme.ShadowPopover.On(bar, p)
	// The fields in the first column, as wide as each other, their buttons
	// in the second.
	bar.Grid().ColumnTracks(ui.Fr(1), ui.FitContent()).Children(func() {
		field(f.Query(), locales.FindBarFind(), f.Err() != nil, f.QueryInput, func() {
			toggle(f.CaseSensitive(), "Aa", locales.FindBarMatchCase())
			toggle(f.WholeWord(), "ab", locales.FindBarMatchWholeWord())
			toggle(f.Regexp(), ".*", locales.FindBarUseRegexp())
			toggle(f.InSelection(), "[ ]", locales.FindBarInSelection())
		}, nil)
		row(func() {
			ui.Text(c, f.Status()).FontSize(theme.FontCaption).TextColor(p.Text3).
				FontFeatures("tnum").MinWidth(theme.Space16).Role(ui.RoleStatus)
			if button("↑", locales.FindBarPreviousMatch()).Clicked() {
				f.Previous()
			}
			if button("↓", locales.FindBarNextMatch()).Clicked() {
				f.Next()
			}
			if f.CanReplace() && button("⇄", locales.FindBarReplace()).Clicked() {
				f.SetReplacing(!f.Replacing())
			}
			if button("✕", locales.FindBarClose()).Clicked() {
				f.Close()
			}
		})
		if f.Replacing() {
			field(f.Replacement(), locales.FindBarReplace(), false, f.ReplacementInput, nil, func(in ui.Element) {
				if !t.findBarFocusReplace {
					return
				}
				// The replacement takes the focus, its text selected, so
				// that a paste goes over what it holds.
				t.findBarFocusReplace = false
				in.Focus().SetTextSelection(0, utf8.RuneCountInString(*f.Replacement()))
			})
			row(func() {
				if ui.Button(c, locales.FindBarReplace()).Padding(theme.Space4, theme.Space8).
					FontSize(theme.FontSmall).Clicked() {
					f.Replace()
				}
				if ui.Button(c, locales.FindBarReplaceAll()).Padding(theme.Space4, theme.Space8).
					FontSize(theme.FontSmall).Clicked() {
					f.ReplaceAll()
				}
			})
		} else {
			// There is no replacement field to take the focus.
			t.findBarFocusReplace = false
		}
	})
}
