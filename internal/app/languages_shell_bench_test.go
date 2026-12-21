package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

// BenchmarkShellTokenizer compares the app's shell tokenizer with MyGo's
// own shell lexer, as the editor highlights a line at a time.
func BenchmarkShellTokenizer(b *testing.B) {
	lines := []string{
		`pkgname=huncrow-git`,
		`pkgver=$(git describe --tags --always 2>/dev/null | sed 's/-[0-9]\+$//')`,
		`pkgrel=1`,
		`arch=('x86_64' 'aarch64')`,
		`depends=('gtk4' 'libadwaita' 'vte3.91' 'jsoncpp')`,
		`makedepends=('cmake' 'ninja' 'pkgconf' 'gobject-introspection')`,
		`source=("huncrow-$pkgver.tar.gz")`,
		`build() {`,
		`  cmake -B build -S . -DCMAKE_BUILD_TYPE=None -DCMAKE_INSTALL_PREFIX=/usr -G Ninja`,
		`  cmake --build build`,
		`}`,
		`package() {`,
		`  cd "$srcdir/$pkgname-$pkgver"`,
		`  install -Dm755 "build/huncrow" "$pkgdir/usr/bin/huncrow"`,
		`  install -Dm644 "README.md" "$pkgdir/usr/share/doc/$pkgname/README.md"`,
		`}`,
		`.PHONY: check`,
		`check() {`,
		`  go test ./...`,
		`}`,
	}
	shell := shellLanguage()
	base := editor.LanguageFor("PKGBUILD")
	if shell == nil || base == nil || base.Tokenizer == nil {
		b.Fatal("no shell language")
	}
	for _, tc := range []struct {
		name string
		tok  editor.Tokenizer
	}{
		{"huncrow", shell.Tokenizer},
		{"mygo", base.Tokenizer},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				state := uint64(0)
				for _, line := range lines {
					var toks []editor.Token
					toks, state = tc.tok.Tokenize(line, state, toks)
				}
			}
		})
	}
}

// BenchmarkShellTokenizerLongLine times a long line, as a generated file
// has.
func BenchmarkShellTokenizerLongLine(b *testing.B) {
	line := strings.Repeat("install -Dm755 \"$srcdir/huncrow\" -Dm644 README.md \"$pkgdir/usr/share/doc/$pkgname/README.md\" ", 20)
	shell := shellLanguage()
	base := editor.LanguageFor("PKGBUILD")
	for _, tc := range []struct {
		name string
		tok  editor.Tokenizer
	}{
		{"huncrow", shell.Tokenizer},
		{"mygo", base.Tokenizer},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				var toks []editor.Token
				tc.tok.Tokenize(line, 0, toks)
			}
		})
	}
}
