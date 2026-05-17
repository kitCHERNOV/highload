package model

type StatsRequest struct {
	Numbers []float64 `json:"numbers"`
	Label   string    `json:"label"`
}

type StatsResponse struct {
	Label    string  `json:"label"`
	Count    int     `json:"count"`
	Sum      float64 `json:"sum"`
	Mean     float64 `json:"mean"`
	Variance float64 `json:"variance"`
	StdDev   float64 `json:"std_dev"`
	Min      float64 `json:"min"`
	Max      float64 `json:"max"`
	P50      float64 `json:"p50"`
	P90      float64 `json:"p90"`
	P99      float64 `json:"p99"`
}
