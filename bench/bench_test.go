package bench

import (
	"bytes"
	"encoding/json"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nchernov/highload/internal/api"
	"github.com/nchernov/highload/internal/model"
	"github.com/nchernov/highload/internal/service"
)

var (
	smallNumbers = generateNumbers(100)
	largeNumbers = generateNumbers(10_000)
)

func generateNumbers(n int) []float64 {
	nums := make([]float64, n)
	for i := range nums {
		nums[i] = rand.Float64() * 1000
	}
	return nums
}

// --- service-level benchmarks ---

func BenchmarkStatsNaive_100(b *testing.B) {
	req := model.StatsRequest{Numbers: smallNumbers, Label: "test"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.ComputeStatsNaive(req)
	}
}

func BenchmarkStats_100(b *testing.B) {
	req := model.StatsRequest{Numbers: smallNumbers, Label: "test"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.ComputeStats(req)
	}
}

func BenchmarkStatsNaive_10000(b *testing.B) {
	req := model.StatsRequest{Numbers: largeNumbers, Label: "test"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.ComputeStatsNaive(req)
	}
}

func BenchmarkStats_10000(b *testing.B) {
	req := model.StatsRequest{Numbers: largeNumbers, Label: "test"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.ComputeStats(req)
	}
}

// --- HTTP-level benchmarks ---

func BenchmarkHTTPNaive(b *testing.B) {
	srv := httptest.NewServer(api.NewRouter())
	defer srv.Close()

	payload, _ := json.Marshal(model.StatsRequest{Numbers: largeNumbers, Label: "bench"})

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp, err := http.Post(srv.URL+"/api/v1/stats/naive", "application/json", bytes.NewReader(payload))
		if err != nil {
			b.Fatal(err)
		}
		resp.Body.Close()
	}
}

func BenchmarkHTTPOptimized(b *testing.B) {
	srv := httptest.NewServer(api.NewRouter())
	defer srv.Close()

	payload, _ := json.Marshal(model.StatsRequest{Numbers: largeNumbers, Label: "bench"})

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp, err := http.Post(srv.URL+"/api/v1/stats", "application/json", bytes.NewReader(payload))
		if err != nil {
			b.Fatal(err)
		}
		resp.Body.Close()
	}
}
