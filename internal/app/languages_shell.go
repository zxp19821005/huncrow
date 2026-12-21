package app

import (
	"strings"
	"sync"

	"github.com/egoist/mygo/ui/editor"
)

var (
	shellOnce sync.Once
	shellLang *editor.Language
)

// shellLanguage is the language of shell scripts and PKGBUILDs, with the
// tokenizer below in place of MyGo's own shell lexer. MyGo's lexer colors
// every word it does not know as a variable, so a PKGBUILD reads as one
// long run of variable names, where VSCode's shell grammar colors the word
// a command names as a function, a word that is a variable as a variable,
// an assignment's name as a variable, and every other word as plain text.
func shellLanguage() *editor.Language {
	shellOnce.Do(func() {
		base := editor.LanguageFor("PKGBUILD")
		if base == nil {
			base = editor.LanguageFor("sh")
		}
		if base == nil {
			return
		}
		lang := *base
		lang.Tokenizer = shellTokenizer{}
		shellLang = &lang
	})
	return shellLang
}

// isShellLanguage reports whether lang is the language of shell scripts.
func isShellLanguage(lang *editor.Language) bool {
	return lang != nil && lang.Name == "Shell"
}

// The modes a shell script is lexed in: code, and the three kinds of
// string, which a line may end in and the next go on in.
const (
	shellModeCode = iota
	shellModeDouble
	shellModeSingle
	shellModeBacktick
)

// shellContinued marks a line that ends with a backslash, whose next line
// goes on in the same command.
const shellContinued = uint64(1) << 8

// shellTokenizer highlights a shell script as VSCode's shell grammar does.
type shellTokenizer struct{}

type shellTokenOut struct {
	toks []editor.Token
	base int
}

func (o *shellTokenOut) add(end int, kind editor.TokenKind) {
	if n := len(o.toks); n > o.base {
		last := &o.toks[n-1]
		if last.End >= end {
			return
		}
		if last.Kind == kind {
			last.End = end
			return
		}
	}
	o.toks = append(o.toks, editor.Token{End: end, Kind: kind})
}

// Tokenize splits a line of a shell script into tokens.
func (t shellTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	out := shellTokenOut{toks: tokens, base: len(tokens)}
	mode := state & 0xff
	// A command's name is the first word of a line, or of what follows a
	// separator, as VSCode's shell grammar takes it.
	cmdStart := mode == shellModeCode && state&shellContinued == 0
	n := len(line)
	for i := 0; i < n; {
		switch mode {
		case shellModeSingle:
			i = t.lexSingle(&out, line, i, &mode)
		case shellModeDouble:
			i = t.lexDouble(&out, line, i, &mode)
		case shellModeBacktick:
			i = t.lexBacktick(&out, line, i, &mode)
		default:
			i = t.lexCode(&out, line, i, &mode, &cmdStart)
		}
	}
	next := uint64(mode)
	if shellLineContinues(line) {
		next |= shellContinued
	}
	return out.toks, next
}

// lexCode lexes the code of a line from i, and returns where it ends.
func (t shellTokenizer) lexCode(out *shellTokenOut, line string, i int, mode *uint64, cmdStart *bool) int {
	n := len(line)
	c := line[i]
	switch {
	case c == ' ' || c == '\t' || c == '\r':
		j := i + 1
		for j < n && (line[j] == ' ' || line[j] == '\t' || line[j] == '\r') {
			j++
		}
		out.add(j, editor.TokenText)
		return j
	case c == '#':
		// A # starts a comment only where a word could start.
		if i > 0 && !shellWordBoundary(line[i-1]) {
			out.add(i+1, editor.TokenText)
			return i + 1
		}
		out.add(n, editor.TokenComment)
		*cmdStart = false
		return n
	case c == '"':
		out.add(i+1, editor.TokenString)
		*mode = shellModeDouble
		*cmdStart = false
		return i + 1
	case c == '\'':
		out.add(i+1, editor.TokenString)
		*mode = shellModeSingle
		*cmdStart = false
		return i + 1
	case c == '`':
		out.add(i+1, editor.TokenString)
		*mode = shellModeBacktick
		*cmdStart = false
		return i + 1
	case c == '$':
		if i+1 < n && line[i+1] == '(' {
			// A command substitution holds a command of its own.
			out.add(i+2, editor.TokenPunctuation)
			*cmdStart = true
			return i + 2
		}
		if end, ok := scanShellVar(line, i); ok {
			out.add(end, editor.TokenVariable)
			*cmdStart = false
			return end
		}
		out.add(i+1, editor.TokenText)
		*cmdStart = false
		return i + 1
	case c == '(' || c == ')' || c == '[' || c == ']' || c == '{' || c == '}':
		out.add(i+1, editor.TokenPunctuation)
		*cmdStart = true
		return i + 1
	case c == '|':
		out.add(i+1, editor.TokenOperator)
		*cmdStart = true
		return i + 1
	case c == '&':
		out.add(i+1, editor.TokenOperator)
		*cmdStart = true
		return i + 1
	case c == ';':
		out.add(i+1, editor.TokenOperator)
		*cmdStart = true
		return i + 1
	case c == '<' || c == '>':
		out.add(i+1, editor.TokenOperator)
		*cmdStart = true
		return i + 1
	case c == '=':
		out.add(i+1, editor.TokenOperator)
		*cmdStart = false
		return i + 1
	case c == '!':
		out.add(i+1, editor.TokenOperator)
		*cmdStart = true
		return i + 1
	case c == '\\':
		// A backslash goes on the next character.
		out.add(i+1, editor.TokenOperator)
		*cmdStart = false
		return i + 1
	case c == '*' || c == '?' || c == '~':
		out.add(i+1, editor.TokenPunctuation)
		*cmdStart = false
		return i + 1
	case c >= '0' && c <= '9':
		j := i
		for j < n && line[j] >= '0' && line[j] <= '9' {
			j++
		}
		out.add(j, editor.TokenNumber)
		*cmdStart = false
		return j
	case isShellIdentStart(c):
		j := i + 1
		for j < n && isShellIdentPart(line[j]) {
			j++
		}
		word := line[i:j]
		kind := editor.TokenText
		switch {
		case shellKeywords[word]:
			kind = editor.TokenKeyword
		case word == "true" || word == "false":
			kind = editor.TokenConstant
		case j < n && line[j] == '=':
			// The name an assignment gives its value.
			kind = editor.TokenVariable
		case *cmdStart:
			// The name of the command the word stands for.
			kind = editor.TokenFunction
		}
		out.add(j, kind)
		*cmdStart = shellCommandAfter[word]
		return j
	}
	out.add(i+1, editor.TokenText)
	*cmdStart = false
	return i + 1
}

// lexSingle lexes the text of a single quoted string, where nothing is
// expanded, from i, and returns where it ends.
func (t shellTokenizer) lexSingle(out *shellTokenOut, line string, i int, mode *uint64) int {
	n := len(line)
	for j := i; j < n; j++ {
		if line[j] == '\'' {
			out.add(j+1, editor.TokenString)
			*mode = shellModeCode
			return j + 1
		}
	}
	out.add(n, editor.TokenString)
	return n
}

// lexDouble lexes the text of a double quoted string, where a variable is
// expanded, from i, and returns where it ends.
func (t shellTokenizer) lexDouble(out *shellTokenOut, line string, i int, mode *uint64) int {
	n := len(line)
	for j := i; j < n; j++ {
		c := line[j]
		switch c {
		case '\\':
			if j+1 < n {
				out.add(j, editor.TokenString)
				out.add(j+2, editor.TokenEscape)
				j++
				continue
			}
		case '"':
			out.add(j+1, editor.TokenString)
			*mode = shellModeCode
			return j + 1
		case '$':
			if end, ok := scanShellVar(line, j); ok {
				out.add(j, editor.TokenString)
				out.add(end, editor.TokenVariable)
				j = end - 1
				continue
			}
		}
	}
	out.add(n, editor.TokenString)
	return n
}

// lexBacktick lexes the text of a back quoted string, where a command is
// run, from i, and returns where it ends.
func (t shellTokenizer) lexBacktick(out *shellTokenOut, line string, i int, mode *uint64) int {
	n := len(line)
	for j := i; j < n; j++ {
		c := line[j]
		switch c {
		case '\\':
			if j+1 < n {
				out.add(j, editor.TokenString)
				out.add(j+2, editor.TokenEscape)
				j++
				continue
			}
		case '`':
			out.add(j+1, editor.TokenString)
			*mode = shellModeCode
			return j + 1
		case '$':
			if end, ok := scanShellVar(line, j); ok {
				out.add(j, editor.TokenString)
				out.add(end, editor.TokenVariable)
				j = end - 1
				continue
			}
		}
	}
	out.add(n, editor.TokenString)
	return n
}

// scanShellVar returns where the variable at i ends, and whether there is
// one: a $name, a ${name}, or a $1.
func scanShellVar(line string, i int) (int, bool) {
	n := len(line)
	if i >= n || line[i] != '$' || i+1 >= n {
		return 0, false
	}
	j := i + 1
	if line[j] == '{' {
		for j < n && line[j] != '}' {
			j++
		}
		if j >= n {
			return 0, false
		}
		return j + 1, true
	}
	if strings.IndexByte("@*#?$!-0123456789", line[j]) >= 0 {
		return j + 1, true
	}
	if isShellIdentStart(line[j]) {
		j++
		for j < n && isShellVarPart(line[j]) {
			j++
		}
		return j, true
	}
	return 0, false
}

// shellLineContinues reports whether line ends with a backslash, which
// goes on the next line.
func shellLineContinues(line string) bool {
	n := 0
	for i := len(line) - 1; i >= 0 && line[i] == '\\'; i-- {
		n++
	}
	return n%2 == 1
}

// shellWordBoundary reports whether a word could start after c.
func shellWordBoundary(c byte) bool {
	switch c {
	case ' ', '\t', '\r', ';', '&', '|', '(', ')', '{', '}', '[', ']':
		return true
	}
	return false
}

func isShellIdentStart(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isShellIdentPart(c byte) bool {
	return isShellIdentStart(c) || c >= '0' && c <= '9' || c == '-'
}

func isShellVarPart(c byte) bool {
	return isShellIdentStart(c) || c >= '0' && c <= '9'
}

// shellKeywords are the words of a shell script that VSCode's shell
// grammar colors as keywords or storage modifiers.
var shellKeywords = map[string]bool{
	"if": true, "then": true, "else": true, "elif": true, "fi": true,
	"case": true, "esac": true, "for": true, "select": true,
	"while": true, "until": true, "do": true, "done": true, "in": true,
	"function": true, "time": true, "coproc": true,
	"return": true, "exit": true, "break": true, "continue": true,
	"local": true, "export": true, "declare": true, "typeset": true,
	"readonly": true, "unset": true, "shift": true, "source": true,
	"alias": true, "eval": true, "exec": true, "set": true, "trap": true,
}

// shellCommandAfter are the keywords a command follows, so that the word
// after one names a command.
var shellCommandAfter = map[string]bool{
	"then": true, "else": true, "elif": true, "do": true,
	"time": true, "coproc": true,
}
