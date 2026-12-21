package app

import (
	"testing"

	"github.com/Licoy/huncrow/internal/theme"
)

func TestFileTypeColor(t *testing.T) {
	p := &theme.Dark
	cases := []struct {
		name  string
		isDir bool
		want  string
	}{
		{"main.go", false, "type"},
		{"build.rs", false, "type"},
		{"script.py", false, "function"},
		{"app.ts", false, "function"},
		{"index.html", false, "keyword"},
		{"style.css", false, "keyword"},
		{"config.yaml", false, "string"},
		{"Cargo.lock", false, "punct"},
		{"logo.png", false, "number"},
		{"PKGBUILD", false, "function"},
		{"Makefile", false, "function"},
		{"notes.txt", false, "text"},
		{"unknown.weird", false, "text"},
		{"folder", true, "text"},
	}
	for _, tc := range cases {
		got := fileTypeColor(p, tc.name, tc.isDir)
		var want = p.Text
		switch tc.want {
		case "type":
			want = p.Syntax.Type
		case "function":
			want = p.Syntax.Function
		case "keyword":
			want = p.Syntax.Keyword
		case "string":
			want = p.Syntax.String
		case "punct":
			want = p.Syntax.Punct
		case "number":
			want = p.Syntax.Number
		}
		if got != want {
			t.Errorf("fileTypeColor(%q, %v) = %v, want %v (%s)", tc.name, tc.isDir, got, want, tc.want)
		}
	}
	// Distinct groups must actually differ, otherwise the tree looks uniform.
	if p.Syntax.Type == p.Syntax.Function || p.Syntax.Function == p.Syntax.String ||
		p.Syntax.String == p.Syntax.Number || p.Syntax.Number == p.Syntax.Keyword {
		t.Fatal("palette syntax colors are not distinct")
	}
}

func TestTreeMarkLetter(t *testing.T) {
	cases := []struct {
		mark gitMark
		want string
	}{
		{gitMark{markAdded, "U"}, "N"},
		{gitMark{markAdded, "A"}, "N"},
		{gitMark{markModified, "M"}, "M"},
		{gitMark{markModified, "R"}, "M"},
		{gitMark{markDeleted, "D"}, "D"},
		{gitMark{markConflict, "!"}, "!"},
		{gitMark{}, ""},
	}
	for _, tc := range cases {
		if got := treeMarkLetter(tc.mark); got != tc.want {
			t.Errorf("treeMarkLetter(%+v) = %q, want %q", tc.mark, got, tc.want)
		}
	}
}
