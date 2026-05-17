package api

import (
	"net/http"
	_ "net/http/pprof"
)

func NewRouter() http.Handler {
	h := &Handler{}
	mux := http.NewServeMux()

	mux.HandleFunc("/api/v1/stats", h.HandleStats)
	mux.HandleFunc("/api/v1/stats/naive", h.HandleStatsNaive)

	// pprof endpoints mounted automatically via blank import
	mux.Handle("/debug/pprof/", http.DefaultServeMux)

	return mux
}
