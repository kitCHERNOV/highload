package api

import "net/http"

func NewRouter() http.Handler {
	h := &Handler{}
	mux := http.NewServeMux()

	mux.HandleFunc("/api/v1/stats", h.HandleStats)

	return mux
}