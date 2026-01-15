package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"
)

// CorrelationAnalyzer 关联分析器
type CorrelationAnalyzer struct {
	kbV2          *KnowledgeBaseV2
	datasourceMgr *DatasourceManager
}

// NewCorrelationAnalyzer 创建关联分析器
func NewCorrelationAnalyzer(kbV2 *KnowledgeBaseV2, datasourceMgr *DatasourceManager) *CorrelationAnalyzer {
	return &CorrelationAnalyzer{
		kbV2:          kbV2,
		datasourceMgr: datasourceMgr,
	}
}

// CorrelationResult 关联分析结果
type CorrelationResult struct {
	Metrics     []*MetricCorrelation     `json:"metrics"`
	Logs        []*LogCorrelation        `json:"logs"`
	Traces      []*TraceCorrelation      `json:"traces"`
	Relations   []*CorrelationRelation   `json:"relations"`
	Summary     string                   `json:"summary"`
	Confidence  float64                  `json:"confidence"`
	GeneratedAt time.Time                `json:"generated_at"`
}

// MetricCorrelation 指标关联
type MetricCorrelation struct {
	DataSource  string                 `json:"datasource"`
	Query       string                 `json:"query"`
	Values      []float64              `json:"values"`
	Anomaly     bool                   `json:"anomaly"`
	Trend       string                 `json:"trend"`
	Labels      map[string]string      `json:"labels"`
	RelatedLogs []string               `json:"related_logs"`    // 关联的日志
	RelatedTraces []string              `json:"related_traces"`  // 关联的追踪
}

// LogCorrelation 日志关联
type LogCorrelation struct {
	DataSource   string                 `json:"datasource"`
	Query        string                 `json:"query"`
	ErrorCount   int                    `json:"error_count"`
	WarnCount    int                    `json:"warn_count"`
	TopErrors    []string               `json:"top_errors"`
	RelatedMetrics []string             `json:"related_metrics"` // 关联的指标
	RelatedTraces []string              `json:"related_traces"`  // 关联的追踪
}

// TraceCorrelation 追踪关联
type TraceCorrelation struct {
	DataSource     string                 `json:"datasource"`
	TraceID        string                 `json:"trace_id"`
	ServiceName    string                 `json:"service_name"`
	Duration       float64                `json:"duration"`
	SpanCount      int                    `json:"span_count"`
	ErrorSpans     []string               `json:"error_spans"`
	RelatedMetrics []string               `json:"related_metrics"` // 关联的指标
	RelatedLogs    []string               `json:"related_logs"`    // 关联的日志
}

// CorrelationRelation 关联关系
type CorrelationRelation struct {
	Type         string   `json:"type"`         // metrics-logs, logs-traces, etc.
	FromID       string   `json:"from_id"`      // 源数据 ID
	ToID         string   `json:"to_id"`        // 目标数据 ID
	JoinBy       []string `json:"join_by"`      // 关联字段
	Confidence   float64  `json:"confidence"`   // 关联置信度
	Description  string   `json:"description"`
}

// AnalyzeCorrelation 执行关联分析
func (ca *CorrelationAnalyzer) AnalyzeCorrelation(ctx context.Context, plan *QueryPlan) (*CorrelationResult, error) {
	zap.L().Info("Analyzing correlation", zap.String("plan_id", plan.ID))

	result := &CorrelationResult{
		GeneratedAt: time.Now(),
	}

	// 1. 并发执行所有查询
	var wg sync.WaitGroup
	var mu sync.Mutex

	// 执行指标查询
	for _, step := range plan.Queries {
		if step.Datasource == "vm" || step.Datasource == "mimir" {
			wg.Add(1)
			go func(s *QueryStep) {
				defer wg.Done()
				corr, err := ca.analyzeMetricQuery(ctx, s, plan.Context)
				if err == nil {
					mu.Lock()
					result.Metrics = append(result.Metrics, corr)
					mu.Unlock()
				}
			}(step)
		}
	}

	// 执行日志查询
	for _, step := range plan.Queries {
		if step.Datasource == "loki" {
			wg.Add(1)
			go func(s *QueryStep) {
				defer wg.Done()
				corr, err := ca.analyzeLogQuery(ctx, s, plan.Context)
				if err == nil {
					mu.Lock()
					result.Logs = append(result.Logs, corr)
					mu.Unlock()
				}
			}(step)
		}
	}

	// 执行追踪查询
	for _, step := range plan.Queries {
		if step.Datasource == "tempo" {
			wg.Add(1)
			go func(s *QueryStep) {
				defer wg.Done()
				corr, err := ca.analyzeTraceQuery(ctx, s, plan.Context)
				if err == nil {
					mu.Lock()
					result.Traces = append(result.Traces, corr)
					mu.Unlock()
				}
			}(step)
		}
	}

	wg.Wait()

	// 2. 执行关联分析
	relations := ca.buildCorrelations(result.Metrics, result.Logs, result.Traces, plan.Relations)
	result.Relations = relations

	// 3. 生成摘要
	result.Summary = ca.generateSummary(result)

	// 4. 计算置信度
	result.Confidence = ca.calculateConfidence(result)

	zap.L().Info("Correlation analysis completed",
		zap.Int("metrics", len(result.Metrics)),
		zap.Int("logs", len(result.Logs)),
		zap.Int("traces", len(result.Traces)),
		zap.Int("relations", len(result.Relations)),
	)

	return result, nil
}

// analyzeMetricQuery 分析指标查询
func (ca *CorrelationAnalyzer) analyzeMetricQuery(ctx context.Context, step *QueryStep, queryCtx *QueryContext) (*MetricCorrelation, error) {
	// 构建查询请求
	req := &QueryRequest{
		Datasource: step.Datasource,
		Query:      step.Query,
		Type:       step.QueryType,
		StartTime:  "-" + queryCtx.TimeRange,
		EndTime:    "now",
	}

	// 执行查询
	queryResult, err := ca.datasourceMgr.Query(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to query metrics: %w", err)
	}

	// 分析结果
	corr := &MetricCorrelation{
		DataSource: step.Datasource,
		Query:      step.Query,
		Labels:     make(map[string]string),
	}

	if queryResult.Success && queryResult.Data != nil {
		// 解析查询结果
		if data, ok := queryResult.Data.([]map[string]interface{}); ok {
			for _, item := range data {
				if value, ok := item["value"].(float64); ok {
					corr.Values = append(corr.Values, value)
				}
				if labels, ok := item["labels"].(map[string]interface{}); ok {
					for k, v := range labels {
						if str, ok := v.(string); ok {
							corr.Labels[k] = str
						}
					}
				}
			}
		}

		// 检测异常
		corr.Anomaly = ca.detectAnomaly(corr.Values)

		// 判断趋势
		corr.Trend = ca.detectTrend(corr.Values)
	}

	// 查找关联的日志
	if queryCtx.ServiceName != "" {
		corr.RelatedLogs = ca.findRelatedLogs(ctx, queryCtx)
	}

	// 查找关联的追踪
	if queryCtx.TraceID != "" {
		corr.RelatedTraces = []string{queryCtx.TraceID}
	}

	return corr, nil
}

// analyzeLogQuery 分析日志查询
func (ca *CorrelationAnalyzer) analyzeLogQuery(ctx context.Context, step *QueryStep, queryCtx *QueryContext) (*LogCorrelation, error) {
	// 构建查询请求
	req := &QueryRequest{
		Datasource: step.Datasource,
		Query:      step.Query,
		Type:       step.QueryType,
		StartTime:  "-" + queryCtx.TimeRange,
		EndTime:    "now",
	}

	// 执行查询
	queryResult, err := ca.datasourceMgr.Query(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to query logs: %w", err)
	}

	// 分析结果
	corr := &LogCorrelation{
		DataSource: step.Datasource,
		Query:      step.Query,
	}

	if queryResult.Success && queryResult.Data != nil {
		// 解析查询结果
		if data, ok := queryResult.Data.([]map[string]interface{}); ok {
			errorCount := 0
			warnCount := 0
			errors := make(map[string]int)

			for _, item := range data {
				if level, ok := item["level"].(string); ok {
					if level == "error" {
						errorCount++
					} else if level == "warn" {
						warnCount++
					}
				}
				if message, ok := item["message"].(string); ok {
					errors[message]++
				}
			}

			corr.ErrorCount = errorCount
			corr.WarnCount = warnCount

			// 获取 Top 错误
			for msg, count := range errors {
				corr.TopErrors = append(corr.TopErrors, fmt.Sprintf("%s (%d)", msg, count))
			}
		}
	}

	// 查找关联的指标
	if queryCtx.ServiceName != "" {
		corr.RelatedMetrics = ca.findRelatedMetrics(ctx, queryCtx)
	}

	// 查找关联的追踪
	if queryCtx.TraceID != "" {
		corr.RelatedTraces = []string{queryCtx.TraceID}
	}

	return corr, nil
}

// analyzeTraceQuery 分析追踪查询
func (ca *CorrelationAnalyzer) analyzeTraceQuery(ctx context.Context, step *QueryStep, queryCtx *QueryContext) (*TraceCorrelation, error) {
	// 构建查询请求
	req := &QueryRequest{
		Datasource: step.Datasource,
		Query:      step.Query,
		Type:       step.QueryType,
		StartTime:  "-" + queryCtx.TimeRange,
		EndTime:    "now",
	}

	// 执行查询
	queryResult, err := ca.datasourceMgr.Query(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to query traces: %w", err)
	}

	// 分析结果
	corr := &TraceCorrelation{
		DataSource: step.Datasource,
	}

	if queryResult.Success && queryResult.Data != nil {
		// 解析查询结果
		if data, ok := queryResult.Data.([]map[string]interface{}); ok {
			for _, item := range data {
				if traceID, ok := item["trace_id"].(string); ok {
					corr.TraceID = traceID
				}
				if serviceName, ok := item["service_name"].(string); ok {
					corr.ServiceName = serviceName
				}
				if duration, ok := item["duration"].(float64); ok {
					corr.Duration = duration
				}
				if spanCount, ok := item["span_count"].(int); ok {
					corr.SpanCount = spanCount
				}
			}
		}
	}

	// 查找关联的指标
	if queryCtx.ServiceName != "" {
		corr.RelatedMetrics = ca.findRelatedMetrics(ctx, queryCtx)
	}

	// 查找关联的日志
	if corr.TraceID != "" {
		corr.RelatedLogs = ca.findRelatedLogsByTraceID(ctx, corr.TraceID)
	}

	return corr, nil
}

// buildCorrelations 构建关联关系
func (ca *CorrelationAnalyzer) buildCorrelations(
	metrics []*MetricCorrelation,
	logs []*LogCorrelation,
	traces []*TraceCorrelation,
	relations []*RelationStep,
) []*CorrelationRelation {
	result := make([]*CorrelationRelation, 0)

	// Metrics → Logs 关联
	for _, metric := range metrics {
		for _, log := range logs {
			if len(metric.RelatedLogs) > 0 {
				result = append(result, &CorrelationRelation{
					Type:        "metrics-logs",
					FromID:      metric.Query,
					ToID:        log.Query,
					JoinBy:      []string{"trace_id", "service_name"},
					Confidence:  0.8,
					Description: "Metrics 和 Logs 通过 trace_id 或 service_name 关联",
				})
			}
		}
	}

	// Logs → Traces 关联
	for _, log := range logs {
		for _, trace := range traces {
			if len(log.RelatedTraces) > 0 {
				result = append(result, &CorrelationRelation{
					Type:        "logs-traces",
					FromID:      log.Query,
					ToID:        trace.TraceID,
					JoinBy:      []string{"trace_id"},
					Confidence:  0.9,
					Description: "Logs 和 Traces 通过 trace_id 关联",
				})
			}
		}
	}

	// Metrics → Traces 关联
	for _, metric := range metrics {
		for _, trace := range traces {
			if len(metric.RelatedTraces) > 0 {
				result = append(result, &CorrelationRelation{
					Type:        "metrics-traces",
					FromID:      metric.Query,
					ToID:        trace.TraceID,
					JoinBy:      []string{"service_name"},
					Confidence:  0.7,
					Description: "Metrics 和 Traces 通过 service_name 关联",
				})
			}
		}
	}

	return result
}

// findRelatedLogs 查找关联的日志
func (ca *CorrelationAnalyzer) findRelatedLogs(ctx context.Context, queryCtx *QueryContext) []string {
	// 这里应该调用 Loki API 查找相关日志
	// 简化实现，返回示例数据
	return []string{
		fmt.Sprintf("Service: %s, Time: %s", queryCtx.ServiceName, queryCtx.TimeRange),
	}
}

// findRelatedMetrics 查找关联的指标
func (ca *CorrelationAnalyzer) findRelatedMetrics(ctx context.Context, queryCtx *QueryContext) []string {
	// 这里应该调用 VictoriaMetrics API 查找相关指标
	// 简化实现，返回示例数据
	return []string{
		fmt.Sprintf("Service: %s, Metric: cpu_usage", queryCtx.ServiceName),
	}
}

// findRelatedLogsByTraceID 通过 trace_id 查找关联的日志
func (ca *CorrelationAnalyzer) findRelatedLogsByTraceID(ctx context.Context, traceID string) []string {
	// 这里应该调用 Loki API 查找相关日志
	// 简化实现，返回示例数据
	return []string{
		fmt.Sprintf("TraceID: %s", traceID),
	}
}

// detectAnomaly 检测异常
func (ca *CorrelationAnalyzer) detectAnomaly(values []float64) bool {
	if len(values) < 2 {
		return false
	}

	// 计算均值
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	mean := sum / float64(len(values))

	// 计算标准差
	variance := 0.0
	for _, v := range values {
		diff := v - mean
		variance += diff * diff
	}
	variance /= float64(len(values))
	stdDev := variance

	// 检测最后一个值是否异常
	if len(values) > 0 {
		lastValue := values[len(values)-1]
		zScore := (lastValue - mean) / stdDev
		return zScore > 2.0
	}

	return false
}

// detectTrend 检测趋势
func (ca *CorrelationAnalyzer) detectTrend(values []float64) string {
	if len(values) < 2 {
		return "stable"
	}

	// 计算趋势
	first := values[0]
	last := values[len(values)-1]
	change := (last - first) / first * 100

	if change > 10 {
		return "up"
	} else if change < -10 {
		return "down"
	}

	return "stable"
}

// generateSummary 生成摘要
func (ca *CorrelationAnalyzer) generateSummary(result *CorrelationResult) string {
	summary := "关联分析结果："

	if len(result.Metrics) > 0 {
		anomalyCount := 0
		for _, m := range result.Metrics {
			if m.Anomaly {
				anomalyCount++
			}
		}
		summary += fmt.Sprintf(" 检测到 %d 个指标查询，其中 %d 个异常；", len(result.Metrics), anomalyCount)
	}

	if len(result.Logs) > 0 {
		totalErrors := 0
		for _, l := range result.Logs {
			totalErrors += l.ErrorCount
		}
		summary += fmt.Sprintf(" 检测到 %d 个日志查询，共 %d 个错误；", len(result.Logs), totalErrors)
	}

	if len(result.Traces) > 0 {
		summary += fmt.Sprintf(" 检测到 %d 个追踪；", len(result.Traces))
	}

	if len(result.Relations) > 0 {
		summary += fmt.Sprintf(" 发现 %d 个关联关系。", len(result.Relations))
	}

	return summary
}

// calculateConfidence 计算置信度
func (ca *CorrelationAnalyzer) calculateConfidence(result *CorrelationResult) float64 {
	confidence := 0.0

	if len(result.Metrics) > 0 {
		confidence += 0.3
	}
	if len(result.Logs) > 0 {
		confidence += 0.3
	}
	if len(result.Traces) > 0 {
		confidence += 0.2
	}
	if len(result.Relations) > 0 {
		confidence += 0.2
	}

	return confidence
}