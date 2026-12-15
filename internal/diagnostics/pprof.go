// Package diagnostics provides local runtime diagnostics outside the REST API.
package diagnostics

import (
	"net/http"
	"net/http/pprof"
	"time"
)

func NewPprofServer() *http.Server {
	// Keep unrelated handlers on http.DefaultServeMux off the diagnostics port.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /debug/pprof/", pprof.Index)
	mux.HandleFunc("GET /debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("GET /debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("GET /debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("GET /debug/pprof/trace", pprof.Trace)
	return &http.Server{
		Addr:              "127.0.0.1:6060",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
}
