package app

import (
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/Licoy/huncrow/internal/theme"
	"github.com/Licoy/huncrow/locales"
)

// findBarTester draws the workbench's active tab with its editor, so that
// the find bar the editor draws is there to be looked at.
func findBarTester(w *Workbench) *ui.Tester {
	p := theme.For(false)
	return ui.NewTester(func(c *ui.Context) {
		w.services = c.Services()
		w.declareKeys(c)
		ui.Column(c).Fill().AlignItems(ui.Stretch).
			ObserveInput(func(ev ui.InputEvent) { w.observeWindowInput(c, ev) }).
			Children(func() {
				t := w.activeTab()
				if t == nil || t.st == nil {
					return
				}
				tab := t
				tab.st.OnInput = func(ev ui.InputEvent) bool { return w.editorInputFor(tab, ev) }
				w.configure(tab, p)
				editor.View(c.Key("editor-"+strconv.Itoa(tab.id)), tab.st).
					Bind(&tab.editorHandle).Grow(1).MinHeight(0).MinWidth(0).
					Label("Document " + strconv.Itoa(tab.id))
				if tab.focusEditor {
					tab.focusEditor = false
					w.focusControl(c, &tab.editorHandle)
				}
			})
	}, 720, 320)
}

// findBarFocused reports whether the field with the name has the focus.
// The name is of a field, which a button of the bar may share.
func findBarFocused(t *testing.T, tt *ui.Tester, name string) bool {
	t.Helper()
	for _, info := range tt.AccessAll() {
		if info.Name == name && info.Placeholder != "" {
			return info.Focused
		}
	}
	t.Fatalf("no field named %q in the find bar", name)
	return false
}

// findBarValue is what the field with the name holds.
func findBarValue(t *testing.T, tt *ui.Tester, name string) string {
	t.Helper()
	for _, info := range tt.AccessAll() {
		if info.Name == name && info.Placeholder != "" {
			return info.Value
		}
	}
	t.Fatalf("no field named %q in the find bar", name)
	return ""
}

// TestFindBarReplaceFocusesTheReplacement checks that the replace command
// gives the focus to the replacement field, and that what it holds is
// selected, so that a paste goes over it.
func TestFindBarReplaceFocusesTheReplacement(t *testing.T) {
	tab := makeEditorTab(1, "a.txt", "alpha foo\nbeta foo\n")
	w := setupSplitWorkbench(tab)
	t.Cleanup(w.shutdown)
	tt := findBarTester(w)

	w.runEditorCommand(tab, editor.FindReplace)
	tt.Frame()
	if !findBarFocused(t, tt, locales.FindBarReplace()) {
		t.Fatalf("the replacement field has no focus; the query has it: %v",
			findBarFocused(t, tt, locales.FindBarFind()))
	}

	// What the replacement holds is selected, so that typing goes over it.
	tt.Type("old")
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	w.runEditorCommand(tab, editor.FindReplace)
	tt.Frame()
	if !findBarFocused(t, tt, locales.FindBarReplace()) {
		t.Fatal("the replacement field lost the focus when the bar opened again")
	}
	tt.Type("new")
	tt.Frame()
	if got := tab.st.Buffer.String(); got != "alpha foo\nbeta foo\n" {
		t.Fatalf("the text = %q, want it untouched", got)
	}
	if got := findBarValue(t, tt, locales.FindBarReplace()); got != "new" {
		t.Fatalf("the replacement = %q, want %q", got, "new")
	}
}
// TestFindBarFindFocusesTheQuery checks that the find command gives the
// focus to the query, and not to the replacement.
func TestFindBarFindFocusesTheQuery(t *testing.T) {
	tab := makeEditorTab(1, "a.txt", "alpha foo\nbeta foo\n")
	w := setupSplitWorkbench(tab)
	t.Cleanup(w.shutdown)
	tt := findBarTester(w)

	w.runEditorCommand(tab, editor.Find)
	tt.Frame()
	if !findBarFocused(t, tt, locales.FindBarFind()) {
		t.Fatal("the query field has no focus")
	}
}
