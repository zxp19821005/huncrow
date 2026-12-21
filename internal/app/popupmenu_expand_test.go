package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Licoy/huncrow/internal/theme"
)

// buildLongContextEntries returns enough ordinary rows to overflow
// theme.MenuMaxHeight, with a marker row at the very bottom.
func buildLongContextEntries(bottomLabel string) []menuEntry {
	entries := make([]menuEntry, 0, 20)
	for i := 0; i < 18; i++ {
		entries = append(entries, menuEntry{Label: "Row " + string(rune('A'+i))})
	}
	entries = append(entries, menuEntry{Sep: true}, menuEntry{Label: bottomLabel})
	return entries
}

// TestContextMenuExpandAllVisible verifies that a fully expanded context menu
// sizes to its content and exposes bottom entries (e.g. tab "Copy Path" /
// "Copy Relative Path") without any scrolling. The regular context menu must
// keep clamping to theme.MenuMaxHeight.
func TestContextMenuExpandAllVisible(t *testing.T) {
	const bottom = "Copy Relative Path"
	const winH = 900

	tests := []struct {
		name   string
		expand bool
	}{
		{name: "expanded", expand: true},
		{name: "regular", expand: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := New(Options{})
			entries := buildLongContextEntries(bottom)

			view := func(c *ui.Context) {
				p := theme.Apply(c, theme.ModeLight)
				ui.Column(c).Fill().Children(func() {
					ui.Box(c).Fill()
				})
				w.contextMenuView(c, p)
			}

			tt := ui.NewTester(view, 600, winH)
			w.openContextMenuMode(40, 40, entries, tc.expand)
			tt.Frame()

			menus := findMenuBounds(tt)
			if len(menus) != 1 {
				t.Fatalf("expected 1 open menu, got %d", len(menus))
			}
			panel := menus[0]
			if panel.Y < 0 || panel.Y+panel.H > winH {
				t.Fatalf("menu overflows window: panel=%+v winH=%d", panel, winH)
			}

			// Full content height must exceed the normal cap, else the test
			// would not distinguish expansion from the regular menu.
			contentH := menuContentHeight(entries)
			if contentH <= theme.MenuMaxHeight {
				t.Fatalf("test fixture too short: contentH=%v cap=%v", contentH, theme.MenuMaxHeight)
			}

			if tc.expand {
				// Fully expanded: panel grows past the cap and the bottom
				// entry is visible without scrolling.
				if panel.H <= theme.MenuMaxHeight {
					t.Fatalf("expanded menu height %v should exceed cap %v", panel.H, theme.MenuMaxHeight)
				}
				if _, bottomVisible := tt.Find(bottom); !bottomVisible {
					t.Fatalf("bottom entry not visible in expanded menu: panel=%+v texts=%v", panel, tt.Texts())
				}
			} else {
				// Regular context menu still clamps to the cap (regression
				// guard: other right-click menus must not change behavior).
				maxExpectedH := theme.MenuMaxHeight + 2*theme.Space4 + 2*theme.Hairline + 1
				if panel.H > maxExpectedH {
					t.Fatalf("regular menu height %v exceeds cap %v", panel.H, maxExpectedH)
				}
			}
		})
	}
}

// TestContextMenuExpandedClampsToWindow verifies that even a fully expanded
// menu stays inside a short viewport (degrades to scrolling rather than
// overflowing the window).
func TestContextMenuExpandedClampsToWindow(t *testing.T) {
	const winH = 240
	w := New(Options{})
	entries := buildLongContextEntries("Copy Relative Path")

	view := func(c *ui.Context) {
		p := theme.Apply(c, theme.ModeLight)
		ui.Column(c).Fill().Children(func() {
			ui.Box(c).Fill()
		})
		w.contextMenuView(c, p)
	}

	tt := ui.NewTester(view, 600, winH)
	w.openContextMenuFull(40, 40, entries)
	tt.Frame()

	menus := findMenuBounds(tt)
	if len(menus) != 1 {
		t.Fatalf("expected 1 open menu, got %d", len(menus))
	}
	panel := menus[0]
	if panel.Y < 0 || panel.Y+panel.H > winH {
		t.Fatalf("expanded menu must clamp inside small window: panel=%+v winH=%d", panel, winH)
	}
}
