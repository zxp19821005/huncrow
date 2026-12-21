package main

import (
	"log"
	"net/http"
	_ "net/http/pprof" // Registers /debug/pprof/ handlers on http.DefaultServeMux.
	"os"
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
