package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

// shellTokenNames names the kinds of tokens, as the tests read them.
var shellTokenNames = map[editor.TokenKind]string{
	editor.TokenText:        "Text",
	editor.TokenKeyword:     "Keyword",
	editor.TokenFunction:    "Function",
	editor.TokenType:        "Type",
	editor.TokenString:      "String",
	editor.TokenEscape:      "Escape",
	editor.TokenNumber:      "Number",
	editor.TokenConstant:    "Constant",
	editor.TokenComment:     "Comment",
	editor.TokenOperator:    "Operator",
	editor.TokenPunctuation: "Punctuation",
	editor.TokenProperty:    "Property",
	editor.TokenVariable:    "Variable",
}

// shellTokens lexes text as a shell script and returns what each token is,
// as "text:kind" pairs.
func shellTokens(t *testing.T, text string) []string {
	t.Helper()
	lang := shellLanguage()
	if lang == nil || lang.Tokenizer == nil {
		t.Fatal("shellLanguage() has no tokenizer")
	}
	var out []string
	state := uint64(0)
	for _, line := range strings.Split(text, "\n") {
		var toks []editor.Token
		toks, state = lang.Tokenizer.Tokenize(line, state, toks)
		start := 0
		for _, tok := range toks {
			if tok.End > len(line) || tok.End < start {
				t.Fatalf("token %+v out of range for line %q", tok, line)
			}
			name, ok := shellTokenNames[tok.Kind]
			if !ok {
				name = "Other"
			}
			out = append(out, line[start:tok.End]+":"+name)
			start = tok.End
		}
		if start < len(line) {
			out = append(out, line[start:]+":Text")
		}
	}
	return out
}

func TestShellLanguageFor(t *testing.T) {
	want := shellLanguage()
	if want == nil || want.Name != "Shell" {
		t.Fatalf("shellLanguage() = %v, want Shell", want)
	}
	for _, path := range []string{"PKGBUILD", "sub/PKGBUILD", "build.sh", ".bashrc", "a.bash"} {
		if got := languageFor(path); got != want {
			t.Errorf("languageFor(%q) = %p (%v), want %p", path, got, got, want)
		}
		if got := languageForText(path, "#!/bin/sh\n"); got != want {
			t.Errorf("languageForText(%q) = %p (%v), want %p", path, got, got, want)
		}
	}
	if got := languageFor("main.go"); got == want {
		t.Error("languageFor(main.go) returned the shell language")
	}
}

// TestShellTokens checks the kinds of a PKGBUILD's tokens, as VSCode's
// shell grammar gives them: the name of a command is a function, a
// variable and an assignment's name are variables, and every other word is
// plain text, where MyGo's own lexer colors them all as variables.
func TestShellTokens(t *testing.T) {
	got := shellTokens(t, `pkgname=huncrow-git
install -Dm755 "$srcdir/huncrow" -Dm644 README.md "$pkgdir/usr/share/doc/$pkgname"
`)
	want := []string{
		"pkgname:Variable", "=:Operator", "huncrow-git:Text",
		"install:Function", " -Dm755 :Text", "\":String", "$srcdir:Variable",
		"/huncrow\":String", " -Dm644 README.md :Text", "\":String",
		"$pkgdir:Variable", "/usr/share/doc/:String", "$pkgname:Variable", "\":String",
	}
	if len(got) != len(want) {
		t.Fatalf("tokens = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("token %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestShellTokensCommandPosition(t *testing.T) {
	got := shellTokens(t, "if [ -f file ]; then\n  echo hi\nfi\n")
	want := []string{
		"if:Keyword", " :Text", "[:Punctuation", " -f file :Text", "]:Punctuation", ";:Operator", " :Text",
		"then:Keyword",
		"  :Text", "echo:Function", " hi:Text",
		"fi:Keyword",
	}
	if len(got) != len(want) {
		t.Fatalf("tokens = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("token %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestShellTokensVariableInString(t *testing.T) {
	got := shellTokens(t, "x=\"$HOME/${name}\"\n")
	want := []string{
		"x:Variable", "=:Operator", "\":String", "$HOME:Variable", "/:String", "${name}:Variable", "\":String",
	}
	if len(got) != len(want) {
		t.Fatalf("tokens = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("token %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestShellTokensComment(t *testing.T) {
	got := shellTokens(t, "# a comment\n")
	if len(got) != 1 || got[0] != "# a comment:Comment" {
		t.Fatalf("tokens = %v, want a comment", got)
	}
	got = shellTokens(t, "echo a#b\n")
	want := []string{"echo:Function", " a#b:Text"}
	if len(got) != len(want) {
		t.Fatalf("tokens = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("token %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestShellTokensCommandSubstitution(t *testing.T) {
	got := shellTokens(t, "pkgver=$(git describe)\n")
	want := []string{
		"pkgver:Variable", "=:Operator", "$(:Punctuation", "git:Function", " describe:Text", "):Punctuation",
	}
	if len(got) != len(want) {
		t.Fatalf("tokens = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("token %d = %q, want %q", i, got[i], want[i])
		}
	}
}
