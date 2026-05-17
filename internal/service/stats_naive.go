package service

import (
	"fmt"
	"math"
	"sort"

	"github.com/nchernov/highload/internal/model"
)

// ComputeStatsNaive — baseline: allocates on every call, sort.Slice with closure.
func ComputeStatsNaive(req model.StatsRequest) model.StatsResponse {
	if len(req.Numbers) == 0 {
		return model.StatsResponse{}
	}

	nums := make([]float64, len(req.Numbers))
	copy(nums, req.Numbers)

	sort.Slice(nums, func(i, j int) bool { return nums[i] < nums[j] })

	sum := 0.0
	for _, n := range nums {
		sum += n
	}
	mean := sum / float64(len(nums))

	variance := 0.0
	for _, n := range nums {
		d := n - mean
		variance += d * d
	}
	variance /= float64(len(nums))

	return model.StatsResponse{
		Label:    fmt.Sprintf("stats for %s", req.Label),
		Count:    len(nums),
		Sum:      sum,
		Mean:     mean,
		Variance: variance,
		StdDev:   math.Sqrt(variance),
		Min:      nums[0],
		Max:      nums[len(nums)-1],
		P50:      percentileNaive(nums, 0.50),
		P90:      percentileNaive(nums, 0.90),
		P99:      percentileNaive(nums, 0.99),
	}
}

func percentileNaive(sorted []float64, p float64) float64 {
	idx := int(math.Ceil(p*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	return sorted[idx]
}
