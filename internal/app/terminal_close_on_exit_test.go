package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTermExitedCloseOnExit(t *testing.T) {
	// Default: a shell exit closes the session without a key press.
	w := New(Options{})
	if !w.set.TerminalCloseOnExit {
		t.Fatal("TerminalCloseOnExit should default to true")
	}
	s := &termSession{id: 1, dir: "/tmp"}
	w.term.sessions = []*termSession{s}
	w.term.active = 1
	w.termExited(s, 0)
	if len(w.term.sessions) != 0 {
		t.Fatal("termExited did not close the session with closeOnExit on")
	}
	if !s.closed || !s.exited {
		t.Fatalf("session state = closed %v, exited %v; want both", s.closed, s.exited)
	}
}

func TestTermExitedKeepsSessionWhenDisabled(t *testing.T) {
	w := New(Options{})
	w.set.TerminalCloseOnExit = false
	s := &termSession{id: 1, dir: "/tmp"}
	w.term.sessions = []*termSession{s}
	w.term.active = 1
	w.bottomOpen = true
	w.section = sectionTerminal
	w.termHasFocus = true
	w.termExited(s, 3)
	if len(w.term.sessions) != 1 {
		t.Fatal("termExited closed the session with closeOnExit off")
	}
	if !s.exited || s.code != 3 || s.closed {
		t.Fatalf("session state = exited %v, code %d, closed %v; want exited code 3, open", s.exited, s.code, s.closed)
	}
	// Any key still closes it when the setting is off.
	if !w.termKey(s, 0, ui.KeyEnter) {
		t.Fatal("Enter on exited session was not consumed")
	}
	if len(w.term.sessions) != 0 {
		t.Fatal("Enter did not close the exited session")
	}
}

func TestTermExitedIdempotent(t *testing.T) {
	w := New(Options{})
	s := &termSession{id: 1, dir: "/tmp"}
	w.term.sessions = []*termSession{s}
	w.term.active = 1
	w.termExited(s, 0)
	w.termExited(s, 1) // A second exit callback must not re-close or change code.
	if s.code != 0 {
		t.Fatalf("second termExited changed code to %d", s.code)
	}
	if len(w.term.sessions) != 0 {
		t.Fatal("second termExited left sessions inconsistent")
	}
}
