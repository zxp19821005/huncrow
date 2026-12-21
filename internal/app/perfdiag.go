package app

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// perfdiag is a diagnostic-only, opt-in frame timing recorder. It is enabled
// by app.StartPerfDiag (driven by HUNCROW_PERF_LOG) and is entirely inert when
// disabled: View pays one atomic load, nothing else.
//
// The frame path only appends durations to in-memory slices under a short
// mutex. A background goroutine swaps those slices out every perfDiagInterval,
// formats one summary line plus a bounded set of slow-frame samples, and writes
// them to disk. No formatting or file IO happens on the UI thread, so the
// recorder cannot itself become a source of the lag it is measuring.

const (
	perfDiagInterval   = 5 * time.Second
	perfDiagSlowFrame  = 16 * time.Millisecond // one 60 Hz frame budget
	perfDiagSlowGap    = 50 * time.Millisecond
	perfDiagIdleGap    = 200 * time.Millisecond // longer gap = idle, not a stall
	perfDiagMaxSamples = 12
	perfDiagMaxBytes   = 8 << 20
)

var perfDiagState atomic.Pointer[perfDiag]

type perfSlowSample struct {
	at                        time.Time
	view, gap, frameSync      time.Duration
	tabs, watches, goroutines int
}

type perfDiag struct {
	mu   sync.Mutex
	file *os.File

	started   time.Time
	lastFrame time.Time

	view                  []time.Duration
	gap                   []time.Duration
	frameSync             []time.Duration
	slow                  []perfSlowSample
	slowCount             int
	idleBreaks            int
	lastTabs, lastWatches int
	updateLive            atomic.Int64
}

// StartPerfDiag enables frame diagnostics and appends to path. A rotate to
// path+".1" happens once the log grows past perfDiagMaxBytes, so a long
// running instance cannot fill the disk.
func StartPerfDiag(path string) error {
	if perfDiagState.Load() != nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if st, err := os.Stat(path); err == nil && st.Size() > perfDiagMaxBytes {
		_ = os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	now := time.Now()
	d := &perfDiag{file: f, started: now, lastFrame: now}
	if _, err := fmt.Fprintf(f, "# huncrow perfdiag v1 pid=%d started=%s interval=%s slow=%s\n",
		os.Getpid(), now.Format(time.RFC3339), perfDiagInterval, perfDiagSlowFrame); err != nil {
		_ = f.Close()
		return err
	}
	perfDiagState.Store(d)
	go d.loop()
	return nil
}

// noteUpdateLive counts updateLive calls, i.e. requests to run work on the
// UI thread (mostly from watcher/background goroutines). A spike here
// alongside a slow-frame spike points at an event storm.
func noteUpdateLive() {
	if d := perfDiagState.Load(); d != nil {
		d.updateLive.Add(1)
	}
}

// record is called once at the end of a View pass, on the UI thread.
func (d *perfDiag) record(start, syncStart time.Time, w *Workbench) {
	view := time.Since(start)
	frameSync := time.Since(syncStart)

	d.mu.Lock()
	gap := start.Sub(d.lastFrame)
	d.lastFrame = start
	d.view = append(d.view, view)
	d.frameSync = append(d.frameSync, frameSync)
	d.lastTabs, d.lastWatches = len(w.tabs), len(w.fileWatches)
	if gap >= perfDiagIdleGap {
		d.idleBreaks++
	} else {
		d.gap = append(d.gap, gap)
	}
	slow := view >= perfDiagSlowFrame || (gap < perfDiagIdleGap && gap >= perfDiagSlowGap)
	if slow {
		d.slowCount++
		if len(d.slow) < perfDiagMaxSamples {
			d.slow = append(d.slow, perfSlowSample{
				at:         start,
				view:       view,
				gap:        gap,
				frameSync:  frameSync,
				tabs:       len(w.tabs),
				watches:    len(w.fileWatches),
				goroutines: runtime.NumGoroutine(),
			})
		}
	}
	d.mu.Unlock()
}

func (d *perfDiag) loop() {
	t := time.NewTicker(perfDiagInterval)
	defer t.Stop()
	for range t.C {
		d.flush()
	}
}

type perfBucket struct {
	view, gap, frameSync  []time.Duration
	slow                  []perfSlowSample
	slowCount, idleBreaks int
	lastTabs, lastWatches int
	live                  int64
}

func (d *perfDiag) take() perfBucket {
	d.mu.Lock()
	defer d.mu.Unlock()
	b := perfBucket{
		view:        d.view,
		gap:         d.gap,
		frameSync:   d.frameSync,
		slow:        d.slow,
		slowCount:   d.slowCount,
		idleBreaks:  d.idleBreaks,
		lastTabs:    d.lastTabs,
		lastWatches: d.lastWatches,
		live:        d.updateLive.Swap(0),
	}
	d.view, d.gap, d.frameSync, d.slow = nil, nil, nil, nil
	d.slowCount, d.idleBreaks = 0, 0
	return b
}

func (d *perfDiag) flush() {
	b := d.take()
	now := time.Now()
	p := func(v []time.Duration, q float64) float64 {
		if len(v) == 0 {
			return 0
		}
		slices.Sort(v)
		i := int(float64(len(v)-1) * q)
		return ms(v[i])
	}
	avg := func(v []time.Duration) float64 {
		if len(v) == 0 {
			return 0
		}
		var sum time.Duration
		for _, x := range v {
			sum += x
		}
		return ms(sum / time.Duration(len(v)))
	}
	maxOf := func(v []time.Duration) float64 {
		var m time.Duration
		for _, x := range v {
			if x > m {
				m = x
			}
		}
		return ms(m)
	}

	var sb strings.Builder
	fmt.Fprintf(&sb,
		"T=%s frames=%d view_avg=%.2f view_p50=%.2f view_p95=%.2f view_max=%.2f sync_avg=%.2f sync_max=%.2f gap_avg=%.2f gap_p95=%.2f gap_max=%.2f slow=%d idle_breaks=%d update_live=%d tabs=%d watches=%d goroutines=%d\n",
		now.Format(time.RFC3339), len(b.view),
		avg(b.view), p(b.view, 0.5), p(b.view, 0.95), maxOf(b.view),
		avg(b.frameSync), maxOf(b.frameSync),
		avg(b.gap), p(b.gap, 0.95), maxOf(b.gap),
		b.slowCount, b.idleBreaks, b.live, b.lastTabs, b.lastWatches, runtime.NumGoroutine())
	for _, s := range b.slow {
		fmt.Fprintf(&sb,
			"  SLOW t=%s view=%.2f gap=%.2f sync=%.2f tabs=%d watches=%d goroutines=%d\n",
			s.at.Format("15:04:05.000"), ms(s.view), ms(s.gap), ms(s.frameSync),
			s.tabs, s.watches, s.goroutines)
	}
	if b.slowCount > len(b.slow) {
		fmt.Fprintf(&sb, "  ... %d more slow frames\n", b.slowCount-len(b.slow))
	}
	if d.file == nil {
		return
	}
	if _, err := d.file.WriteString(sb.String()); err == nil {
		_ = d.file.Sync()
	}
	if st, err := d.file.Stat(); err == nil && st.Size() > perfDiagMaxBytes {
		_ = d.file.Close()
		_ = os.Rename(d.file.Name(), d.file.Name()+".1")
		if f, err := os.OpenFile(d.file.Name(), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644); err == nil {
			d.file = f
			_, _ = fmt.Fprintf(f, "# rotated at %s\n", now.Format(time.RFC3339))
		}
	}
}

func ms(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }
