package app

import (
	"testing"

	"github.com/egoist/mygo/plugins/terminal"
)

// TestTerminalCopyOnSelect checks that the terminal copies what the pointer
// selects to the clipboard as the selection ends, when the setting says so.
func TestTerminalCopyOnSelect(t *testing.T) {
	w := New(Options{})
	t.Cleanup(w.shutdown)

	if !w.set.TerminalCopyOnSelect {
		t.Fatal("copy on select is off by default")
	}
	o := terminal.Options{}
	w.termCopyOptions(&o)
	if o.CopyOnSelect != terminal.CopyOnSelectClipboard {
		t.Fatalf("CopyOnSelect = %v, want the clipboard", o.CopyOnSelect)
	}
	if o.RightClick != terminal.RightClickContextMenu {
		t.Fatalf("RightClick = %v, want the context menu", o.RightClick)
	}

	w.set.TerminalCopyOnSelect = false
	w.termCopyOptions(&o)
	if o.CopyOnSelect != terminal.CopyOnSelectNone {
		t.Fatalf("CopyOnSelect = %v, want none", o.CopyOnSelect)
	}
}
