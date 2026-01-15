package model

import "time"

type MetricQuery struct {
	Query     string            `json:"query" binding:"required"`
	Start     time.Time         `json:"start" binding:"required"`
	End       time.Time         `json:"end" binding:"required"`
	Step      time.Duration     `json:"step"`
	Timeout   time.Duration     `json:"timeout"`
	Labels    map[string]string `json:"labels"`
}

type MetricResult struct {
	Metric map[string]string `json:"metric"`
	Values [][]interface{}   `json:"values"`
}

type MetricData struct {
	Status string         `json:"status"`
	Data   []*MetricResult `json:"data"`
}

type LabelResponse struct {
	Status string   `json:"status"`
	Data   []string `json:"data"`
}

type SeriesResponse struct {
	Status string                     `json:"status"`
	Data   []map[string]interface{}   `json:"data"`
}

type MetricAnalysisRequest struct {
	Query      string    `json:"query" binding:"required"`
	StartTime  time.Time `json:"start_time" binding:"required"`
	EndTime    time.Time `json:"end_time" binding:"required"`
	Threshold  float64   `json:"threshold"`
	Aggregation string   `json:"aggregation"` // avg, max, min, sum
}

type MetricAnalysisResult struct {
	AnomalyDetected bool      `json:"anomaly_detected"`
	AnomalyPoints   []Anomaly `json:"anomaly_points"`
	Summary         Summary   `json:"summary"`
}

type Anomaly struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
	Severity  string    `json:"severity"` // critical, warning, info
	Labels    map[string]string `json:"labels"`
}

type Summary struct {
	Average    float64 `json:"average"`
	Maximum    float64 `json:"maximum"`
	Minimum    float64 `json:"minimum"`
	Count      int     `json:"count"`
	Trend      string  `json:"trend"` // up, down, stable
	ChangeRate float64 `json:"change_rate"`
}