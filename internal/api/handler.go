package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"sync"

	"github.com/nchernov/highload/internal/model"
	"github.com/nchernov/highload/internal/service"
)

var bufPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

type Handler struct{}

// HandleStatsNaive — baseline endpoint, allocates heavily.
func (h *Handler) HandleStatsNaive(w http.ResponseWriter, r *http.Request) {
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

// HandleStats — optimized endpoint: pooled buffer + streaming encoder.
func (h *Handler) HandleStats(w http.ResponseWriter, r *http.Request) {
	var req model.StatsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if len(req.Numbers) == 0 {
		http.Error(w, "numbers required", http.StatusBadRequest)
		return
	}

	resp := service.ComputeStats(req)

	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer bufPool.Put(buf)

	if err := json.NewEncoder(buf).Encode(resp); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(buf.Bytes())
}
