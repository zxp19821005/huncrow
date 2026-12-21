package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// benchWorkbench builds a workbench with a file tree and a PKGBUILD open,
// as the app is used while a package is built.
func benchWorkbench(tb testing.TB) *Workbench {
	tb.Helper()
	root := tb.TempDir()
	for i := range 40 {
		name := filepath.Join(root, "file"+string(rune('a'+i%26))+string(rune('a'+i/26))+".go")
		body := strings.Repeat("package main\n\nfunc main() {}\n", 200)
		if err := os.WriteFile(name, []byte(body), 0o600); err != nil {
			tb.Fatal(err)
		}
	}
	pkg := "pkgname=huncrow-git\npkgver=1.0.0\n\npackage() {\n  cd \"$srcdir\"\n  install -Dm755 huncrow \"$pkgdir/usr/bin/huncrow\"\n}\n"
	tab := makeEditorTab(1, filepath.Join(root, "PKGBUILD"), strings.Repeat(pkg, 40))
	w := New(Options{})
	tb.Cleanup(w.shutdown)
	w.tabs = []*docTab{tab}
	w.nextID = 2
	w.active = 1
	w.groupActive[0] = 1
	w.leftOpen = true
	w.view = viewFiles
	return w
}

// BenchmarkWorkbenchFrame times a frame of the workbench, as the terminal's
// blinking cursor and every repaint of the window costs.
func BenchmarkWorkbenchFrame(b *testing.B) {
	w := benchWorkbench(b)
	tt := ui.NewTester(func(c *ui.Context) { w.View(c) }, 1600, 900)
	tt.Frame()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}

// BenchmarkEditorFrame times a frame of the editor alone, to tell the
// editor's cost from the workbench's.
func BenchmarkEditorFrame(b *testing.B) {
	w := benchWorkbench(b)
	tab := w.tabs[0]
	tt := ui.NewTester(func(c *ui.Context) {
		editor.View(c.Key("editor"), tab.st).Grow(1).MinHeight(0).MinWidth(0)
	}, 1600, 900)
	tt.Frame()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}

// BenchmarkEditorFrameWhitespace measures a frame of the editor with every
// space shown as a dot, as the setting editor.renderWhitespace = all does.
func BenchmarkEditorFrameWhitespace(b *testing.B) {
	w := benchWorkbench(b)
	tab := w.tabs[0]
	for _, tc := range []struct {
		name string
		ws   editor.Whitespace
	}{
		{"none", editor.WhitespaceNone},
		{"all", editor.WhitespaceAll},
	} {
		b.Run(tc.name, func(b *testing.B) {
			tab.st.Whitespace = tc.ws
			tt := ui.NewTester(func(c *ui.Context) {
				editor.View(c.Key("editor"), tab.st).Grow(1).MinHeight(0).MinWidth(0)
			}, 1600, 900)
			tt.Frame()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}
