package service

import (
	"math"
	"sort"
	"sync"

	"github.com/nchernov/highload/internal/model"
)

var floatPool = sync.Pool{
	New: func() any {
		s := make([]float64, 0, 1024)
		return &s
	},
}

// ComputeStats — optimized: sync.Pool for temp slice, sort.Float64s (no closure), no fmt.Sprintf.
func ComputeStats(req model.StatsRequest) model.StatsResponse {
	if len(req.Numbers) == 0 {
		return model.StatsResponse{}
	}

	ptr := floatPool.Get().(*[]float64)
	nums := append((*ptr)[:0], req.Numbers...)
	defer func() {
		*ptr = nums[:0]
		floatPool.Put(ptr)
	}()

	sort.Float64s(nums)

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
		Label:    req.Label + " stats",
		Count:    len(nums),
		Sum:      sum,
		Mean:     mean,
		Variance: variance,
		StdDev:   math.Sqrt(variance),
		Min:      nums[0],
		Max:      nums[len(nums)-1],
		P50:      percentile(nums, 0.50),
		P90:      percentile(nums, 0.90),
		P99:      percentile(nums, 0.99),
	}
}

func percentile(sorted []float64, p float64) float64 {
	idx := int(math.Ceil(p*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	return sorted[idx]
}
