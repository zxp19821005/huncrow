package main

import (
	"log"
	"net/http"
	_ "net/http/pprof" // Registers /debug/pprof/ handlers on http.DefaultServeMux.
	"os"
	"path/filepath"
	"strings"

	"github.com/Licoy/huncrow/internal/app"
)

// startProfiling exposes Go's pprof endpoints when HUNCROW_PPROF is set to a
// listen address (for example HUNCROW_PPROF=127.0.0.1:18080). It is a
// diagnostic-only hook, completely disabled when the variable is unset, which
// is the default.
//
// Once enabled, capture a CPU profile from a running instance with:
//
//	curl -s -o /tmp/huncrow-cpu.pprof \
//	  'http://127.0.0.1:18080/debug/pprof/profile?seconds=15'
//	go tool pprof -top -nodecount=40 /tmp/huncrow-cpu.pprof
//
// Dump every goroutine's current stack with:
//
//	curl -s 'http://127.0.0.1:18080/debug/pprof/goroutine?debug=2'
func startProfiling() {
	addr := os.Getenv("HUNCROW_PPROF")
	if addr == "" {
		return
	}
	go func() {
		log.Printf("huncrow: pprof listening on http://%s/debug/pprof/", addr)
		if err := http.ListenAndServe(addr, nil); err != nil {
			log.Printf("huncrow: pprof server stopped: %v", err)
		}
	}()
}

// startPerfDiag enables the in-app frame timing recorder. It is completely
// disabled unless one of these opt-ins is present:
//
//   - HUNCROW_PERF_LOG=<path>   write to a specific file
//   - HUNCROW_PERF_LOG=1        write to the default path below
//   - <config>/huncrow/state/perf.enabled exists (for menu/desktop launches)
//
// Default log: ~/.config/huncrow/state/perf.log. It writes one aggregated
// summary line every 5s (plus up to 12 slow-frame samples) and rotates at
// 8MB. Remove the marker (or unset the variable) and restart to disable.
//
// After a laggy session, inspect it with:
//
//	grep -E '^T=|^  SLOW' ~/.config/huncrow/state/perf.log | tail -100
func startPerfDiag() {
	v := os.Getenv("HUNCROW_PERF_LOG")
	dir, dirErr := os.UserConfigDir()
	defaultPath := ""
	if dirErr == nil {
		defaultPath = filepath.Join(dir, "huncrow", "state", "perf.log")
	}
	path := ""
	switch {
	case v == "":
		if defaultPath != "" {
			if _, err := os.Stat(filepath.Join(filepath.Dir(defaultPath), "perf.enabled")); err == nil {
				path = defaultPath
			}
		}
	case v == "1" || strings.EqualFold(v, "true"):
		path = defaultPath
	default:
		path = v
	}
	if path == "" {
		return
	}
	if err := app.StartPerfDiag(path); err != nil {
		log.Printf("huncrow: perf diag disabled: %v", err)
		return
	}
	log.Printf("huncrow: perf diag writing to %s", path)
}
