package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPerfDiagFlushWritesSummaryAndSlowSamples(t *testing.T) {
	path := filepath.Join(t.TempDir(), "perf.log")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	d := &perfDiag{file: f, lastFrame: time.Now()}
	d.view = []time.Duration{time.Millisecond, 2 * time.Millisecond, 20 * time.Millisecond}
	d.frameSync = []time.Duration{time.Millisecond, time.Millisecond, 3 * time.Millisecond}
	d.gap = []time.Duration{16 * time.Millisecond, 17 * time.Millisecond, 80 * time.Millisecond}
	d.slowCount = 1
	d.lastTabs, d.lastWatches = 3, 2
	d.slow = []perfSlowSample{{
		at:         time.Now(),
		view:       20 * time.Millisecond,
		gap:        80 * time.Millisecond,
		frameSync:  3 * time.Millisecond,
		tabs:       3,
		watches:    2,
		goroutines: 42,
	}}
	d.flush()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	for _, want := range []string{
		"T=", "frames=3", "view_avg=", "view_p50=", "view_p95=", "view_max=20.00",
		"sync_max=3.00", "gap_max=80.00", "slow=1", "tabs=3", "watches=2",
		"SLOW t=", "view=20.00", "gap=80.00", "goroutines=42",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("log missing %q:\n%s", want, got)
		}
	}
	if strings.Count(got, "\n") != 2 {
		t.Fatalf("expected exactly one summary and one slow line, got:\n%s", got)
	}
	// take() must clear the bucket so intervals do not double count.
	b := d.take()
	if len(b.view) != 0 || len(b.gap) != 0 || b.slowCount != 0 || len(b.slow) != 0 {
		t.Fatalf("take() did not reset the bucket: %+v", b)
	}
}

func TestPerfDiagDisabledWithoutOptIn(t *testing.T) {
	if perfDiagState.Load() != nil {
		t.Skip("diagnostics enabled elsewhere in this test binary")
	}
	// The default (disabled) path must stay cheap and panic-free.
	noteUpdateLive()
}
