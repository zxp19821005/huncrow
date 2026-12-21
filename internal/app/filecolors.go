package app

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Licoy/huncrow/internal/theme"
)

// fileTypeColor tints a file's name by its type, the way a VSCode icon theme
// distinguishes files: code, scripts, markup, data, assets and documents each
// take a different hue from the palette's syntax colors, so both light and
// dark themes stay readable. Directories and unknown types keep the normal
// text color, which leaves Git status, selection and unsaved changes to take
// precedence as they already do.
func fileTypeColor(p *theme.Palette, name string, isDir bool) ui.Color {
	if isDir {
		return p.Text
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".go", ".rs", ".c", ".h", ".cc", ".cpp", ".hpp", ".java", ".kt", ".kts", ".zig", ".nim", ".cs", ".scala", ".swift":
		return p.Syntax.Type
	case ".py", ".pyw", ".js", ".mjs", ".cjs", ".ts", ".rb", ".php", ".lua", ".pl", ".sh", ".bash", ".zsh", ".fish", ".ps1":
		return p.Syntax.Function
	case ".html", ".htm", ".css", ".scss", ".sass", ".less", ".vue", ".svelte", ".jsx", ".tsx":
		return p.Syntax.Keyword
	case ".json", ".jsonc", ".yaml", ".yml", ".toml", ".ini", ".xml", ".csv", ".sql", ".db":
		return p.Syntax.String
	case ".png", ".jpg", ".jpeg", ".gif", ".svg", ".webp", ".bmp", ".ico", ".pdf", ".zip", ".tar", ".gz", ".bz2", ".xz", ".7z", ".woff", ".woff2", ".ttf", ".otf", ".mp3", ".mp4", ".webm":
		return p.Syntax.Number
	case ".lock", ".sum", ".mod", ".gitignore", ".gitattributes":
		return p.Syntax.Punct
	}
	switch strings.ToUpper(name) {
	case "PKGBUILD", "MAKEFILE", "DOCKERFILE", "CMAKELISTS.TXT", "JUSTFILE", "VAGRANTFILE", "GEMFILE", "RUSTFILE.TOML":
		return p.Syntax.Function
	}
	return p.Text
}

// treeMarkLetter is the badge of a file in the tree and in tabs. New files
// read N (new) and changed ones M (modified); the Git view keeps Git's own
// letters, where A and U carry a staging meaning this badge does not have.
func treeMarkLetter(m gitMark) string {
	switch m.kind {
	case markAdded:
		return "N"
	case markModified:
		return "M"
	}
	return m.letter
}
