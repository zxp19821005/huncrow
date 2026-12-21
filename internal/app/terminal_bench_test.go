package app

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"

	"github.com/Licoy/huncrow/internal/theme"
)

// BenchmarkTerminalFrame measures a frame of the terminal, as the window
// repaints it whenever a program writes or the cursor blinks.
func BenchmarkTerminalFrame(b *testing.B) {
	if err := terminal.Load(); err != nil {
		b.Skipf("terminal library: %v", err)
	}
	conn, other, err := os.Pipe()
	if err != nil {
		b.Fatal(err)
	}
	defer conn.Close()
	defer other.Close()
	term, err := terminal.New(terminal.Options{
		Conn: conn,
		Font: terminal.Font{Family: theme.TerminalFont, Size: 13},
	})
	if err != nil {
		b.Fatal(err)
	}
	defer term.Close()
	tt := ui.NewTester(func(c *ui.Context) { terminal.View(c, term).Fill() }, 1600, 1000)
	tt.SetScale(2)
	i := 0
	for b.Loop() {
		i++
		other.Write([]byte(fmt.Sprintf("\x1b[32m%6d\x1b[0m  the quick brown fox jumps over the lazy dog \x1b[1;34m%x\x1b[0m %s\r\n",
			i, i*7919, strings.Repeat("=", i%100))))
		for range 60 {
			other.Write([]byte("line " + strings.Repeat("abc ", i%40) + "\r\n"))
		}
		tt.Frame()
	}
}
