package app

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/Licoy/huncrow/internal/session"
	"github.com/Licoy/huncrow/internal/workspace"
)

// TestSyncSessionFrameThrottles verifies that the render-loop session sync is
// throttled: repeated calls inside the interval do not rebuild the snapshot,
// while a direct syncSession (used by flush/shutdown/discrete events) is never
// delayed. Building the snapshot walks every expanded directory, so calling it
// on every frame is what burned a core on large workspaces.
func TestSyncSessionFrameThrottles(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dir := t.TempDir()
		ws, err := workspace.Open(t.TempDir(), workspace.Options{})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = ws.Close() })

		w := New(Options{SkipOnboarding: true})
		w.ws, w.sessionReady, w.saver = ws, true, session.NewSaver(dir, time.Hour)

		// Baseline: establish lastSession and lastSessionSync.
		w.leftWidth = 300
		w.syncSession()
		if got := w.lastSession.SidebarW; got != 300 {
			t.Fatalf("baseline SidebarW = %v; want 300", got)
		}

		// Change state and call the frame variant repeatedly inside the window.
		w.leftWidth = 420
		for range 5 {
			w.syncSessionFrame()
		}
		if got := w.lastSession.SidebarW; got != 300 {
			t.Fatalf("throttled sync updated snapshot to %v; want 300 (unchanged)", got)
		}

		// Advance past the interval: the frame sync must now run.
		synctest.Sleep(sessionSyncFrameInterval + time.Millisecond)
		w.syncSessionFrame()
		if got := w.lastSession.SidebarW; got != 420 {
			t.Fatalf("frame sync after interval SidebarW = %v; want 420", got)
		}

		// A direct sync is never throttled.
		w.leftWidth = 360
		w.syncSession()
		if got := w.lastSession.SidebarW; got != 360 {
			t.Fatalf("direct sync SidebarW = %v; want 360", got)
		}
	})
}
