package model

import "time"

type TroubleshootRequest struct {
	StartTime    time.Time         `json:"start_time" binding:"required"`
	EndTime      time.Time         `json:"end_time" binding:"required"`
	DeviceID     string            `json:"device_id"`
	Query        string            `json:"query"`
	Labels       map[string]string `json:"labels"`
	AutoAnalyze  bool              `json:"auto_analyze"`
}

type TroubleshootResult struct {
	ProblemDetected bool                `json:"problem_detected"`
	ProblemType     string              `json:"problem_type"`
	Severity        string              `json:"severity"`
	Metrics         []MetricAnalysis    `json:"metrics"`
	Logs            []LogAnalysis       `json:"logs"`
	Topology        []TopologyAnalysis  `json:"topology"`
	RootCause       *RootCause          `json:"root_cause"`
	Recommendations []Recommendation    `json:"recommendations"`
	GeneratedAt     time.Time           `json:"generated_at"`
}

type MetricAnalysis struct {
	Query      string            `json:"query"`
	Anomaly    bool              `json:"anomaly"`
	Value      float64           `json:"value"`
	Threshold  float64           `json:"threshold"`
	Trend      string            `json:"trend"`
	Labels     map[string]string `json:"labels"`
}

type LogAnalysis struct {
	Query      string            `json:"query"`
	ErrorCount int               `json:"error_count"`
	WarnCount  int               `json:"warn_count"`
	TopErrors  []string          `json:"top_errors"`
	Labels     map[string]string `json:"labels"`
}

type TopologyAnalysis struct {
	DeviceID    string   `json:"device_id"`
	DeviceName  string   `json:"device_name"`
	DeviceType  string   `json:"device_type"`
	ConnectedTo []string `json:"connected_to"`
	Downstream  []string `json:"downstream"`
	Impact      string   `json:"impact"`
}

type RootCause struct {
	DeviceID      string   `json:"device_id"`
	DeviceName    string   `json:"device_name"`
	Problem       string   `json:"problem"`
	Evidence      []string `json:"evidence"`
	Confidence    float64  `json:"confidence"`
	AffectedCount int      `json:"affected_count"`
}

type Recommendation struct {
	Type        string   `json:"type"` // fix, investigate, ignore
	Priority    string   `json:"priority"` // high, medium, low
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Steps       []string `json:"steps"`
	AutoFixable bool     `json:"auto_fixable"`
}

type AutoFixRequest struct {
	RootCauseID string `json:"root_cause_id" binding:"required"`
	Confirm     bool   `json:"confirm"`
}

type AutoFixResult struct {
	Success      bool      `json:"success"`
	Message      string    `json:"message"`
	ActionsTaken []string  `json:"actions_taken"`
	Duration     time.Duration `json:"duration"`
	Verified     bool      `json:"verified"`
}