package api

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/nchernov/highload/internal/model"
	"github.com/nchernov/highload/internal/service"
)

type Handler struct{}

// HandleStats - baseline endpoint, allocates heavily.
func (h *Handler) HandleStats(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read error", http.StatusBadRequest)
		return
	}

	var req model.StatsRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if len(req.Numbers) == 0 {
		http.Error(w, "numbers required", http.StatusBadRequest)
		return
	}

	resp := service.ComputeStatsNaive(req)

	data, err := json.Marshal(resp)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}