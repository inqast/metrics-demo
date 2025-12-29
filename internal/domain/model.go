package domain

import "time"

type Stats struct {
	RollingAverage    float64
	CurrentZScore     float64
	IsAnomaly         bool
	TotalMetrics      int64
	AnomaliesDetected int64
}

type Metric struct {
	Timestamp time.Time
	Value     float64
	CPU       float64
	Metadata  map[string]interface{}
}
