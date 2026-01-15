package model

import "time"

type LogQuery struct {
	Query   string            `json:"query" binding:"required"`
	Start   time.Time         `json:"start" binding:"required"`
	End     time.Time         `json:"end" binding:"required"`
	Limit   int               `json:"limit"`
	Labels  map[string]string `json:"labels"`
	Regex   string            `json:"regex"`
}

type LogEntry struct {
	Timestamp time.Time `json:"ts"`
	Line      string    `json:"line"`
	Labels    map[string]string `json:"labels"`
	Stream    map[string]string `json:"stream"`
}

type LogQueryResult struct {
	Status string      `json:"status"`
	Data   []LogEntry `json:"data"`
	Total  int        `json:"total"`
}

type LogStream struct {
	Stream map[string]string `json:"stream"`
	Values []string          `json:"values"`
}

type LogStreamsResult struct {
	Status string       `json:"status"`
	Data   []LogStream  `json:"data"`
}

type LogLabelResult struct {
	Status string   `json:"status"`
	Data   []string `json:"data"`
}