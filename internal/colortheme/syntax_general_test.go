package colortheme

import "testing"

// TestTextMateGeneralScopeWins checks that a global syntax bucket takes the
// color of its canonical scope, not of a language- or syntax-specific
// sub-scope that happens to appear later in the theme. One Dark Pro, for
// example, colors "string" green but "string.other.link.title.markdown" blue;
// the string bucket must stay green. The old specificity ranking did the
// opposite and made imported themes color PKGBUILD strings blue.
func TestTextMateGeneralScopeWins(t *testing.T) {
	theme, err := parseVSCode([]byte(`{
		"name":"general wins",
		"colors":{"editor.background":"#282c34"},
		"tokenColors":[
			{"scope":"string","settings":{"foreground":"#98c379"}},
			{"scope":"string.other.link.title.markdown","settings":{"foreground":"#61afef"}},
			{"scope":"string.regexp","settings":{"foreground":"#56b6c2"}},
			{"scope":"support.variable.property","settings":{"foreground":"#e06c75"}},
			{"scope":"support.variable.property.process","settings":{"foreground":"#d19a66"}},
			{"scope":"keyword","settings":{"foreground":"#c678dd"}},
			{"scope":"keyword.control","settings":{"foreground":"#61afef"}}
		]
	}`), "general.json", "fallback", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if theme.Dark == nil {
		t.Fatal("no dark scheme")
	}
	s := theme.Dark.Syntax
	for _, tc := range []struct {
		name string
		got  Color
		want string
	}{
		{"string", s.String, "#98c379"},
		{"field", s.Field, "#e06c75"},
		{"keyword", s.Keyword, "#c678dd"},
	} {
		if tc.got.Hex() != tc.want {
			t.Errorf("%s = %s, want %s", tc.name, tc.got.Hex(), tc.want)
		}
	}
}

// TestTextMateSemanticFallback applies only when no TextMate rule matched a
// bucket. An exact canonical rule scores zero, which must not be mistaken for
// "unset" and replaced by a semantic token color.
func TestTextMateSemanticFallback(t *testing.T) {
	// A bucket with an exact TextMate rule keeps that color even when a
	// semantic rule for the same type exists.
	s := Syntax{}
	applySyntaxColors(&s,
		[]textMateRule{{Scope: textMateScopes{"string"}, Settings: vscodeColorValues{"foreground": "#98c379"}}},
		semanticRules{{selector: "string", color: mustColor("#ff0000")}},
	)
	if s.String.Hex() != "#98c379" {
		t.Errorf("string = %s, want #98c379", s.String.Hex())
	}
	// A bucket with no TextMate rule falls back to the semantic color.
	s = Syntax{}
	applySyntaxColors(&s, nil, semanticRules{{selector: "number", color: mustColor("#d19a66")}})
	if s.Number.Hex() != "#d19a66" {
		t.Errorf("number = %s, want #d19a66", s.Number.Hex())
	}
}

func mustColor(s string) Color {
	c, ok := ParseHex(s)
	if !ok {
		panic("bad color: " + s)
	}
	return c
}
