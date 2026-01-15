package monitor

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// SearchMonitor 检索监控器
type SearchMonitor struct {
	metrics map[string]*SearchMetrics // query_hash -> metrics
	mu      sync.RWMutex
}

// SearchMetrics 检索指标
type SearchMetrics struct {
	QueryHash       string                 `json:"query_hash"`
	Query           string                 `json:"query"`
	TotalSearches   int                    `json:"total_searches"`
	SuccessfulSearches int                 `json:"successful_searches"`
	FailedSearches  int                    `json:"failed_searches"`
	AvgResponseTime float64                `json:"avg_response_time"`
	AvgResultCount  float64                `json:"avg_result_count"`
	ClickThroughRate float64               `json:"click_through_rate"`
	LastSearchTime  time.Time              `json:"last_search_time"`
	Feedback        []SearchFeedback       `json:"feedback"`
	Metadata        map[string]interface{} `json:"metadata"`
}

// SearchFeedback 检索反馈
type SearchFeedback struct {
	ID          string                 `json:"id"`
	Query       string                 `json:"query"`
	ResultID    string                 `json:"result_id"`
	Rating      int                    `json:"rating"` // 1-5
	Helpful     bool                   `json:"helpful"`
	Clicked     bool                   `json:"clicked"`
	Comment     string                 `json:"comment"`
	Timestamp   time.Time              `json:"timestamp"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// SearchEvent 检索事件
type SearchEvent struct {
	Query       string                 `json:"query"`
	QueryHash   string                 `json:"query_hash"`
	Success     bool                   `json:"success"`
	ResultCount int                    `json:"result_count"`
	ResponseTime float64               `json:"response_time"` // 毫秒
	Timestamp   time.Time              `json:"timestamp"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// NewSearchMonitor 创建检索监控器
func NewSearchMonitor() *SearchMonitor {
	return &SearchMonitor{
		metrics: make(map[string]*SearchMetrics),
	}
}

// RecordSearch 记录检索事件
func (sm *SearchMonitor) RecordSearch(event *SearchEvent) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	queryHash := hashQuery(event.Query)

	metrics, exists := sm.metrics[queryHash]
	if !exists {
		metrics = &SearchMetrics{
			QueryHash:     queryHash,
			Query:         event.Query,
			Feedback:      make([]SearchFeedback, 0),
			Metadata:      make(map[string]interface{}),
		}
		sm.metrics[queryHash] = metrics
	}

	// 更新指标
	metrics.TotalSearches++
	if event.Success {
		metrics.SuccessfulSearches++
	} else {
		metrics.FailedSearches++
	}

	// 更新平均响应时间
	metrics.AvgResponseTime = (metrics.AvgResponseTime*float64(metrics.TotalSearches-1) + event.ResponseTime) / float64(metrics.TotalSearches)

	// 更新平均结果数
	metrics.AvgResultCount = (metrics.AvgResultCount*float64(metrics.TotalSearches-1) + float64(event.ResultCount)) / float64(metrics.TotalSearches)

	metrics.LastSearchTime = event.Timestamp

	// 更新元数据
	for k, v := range event.Metadata {
		metrics.Metadata[k] = v
	}
}

// RecordFeedback 记录反馈
func (sm *SearchMonitor) RecordFeedback(feedback *SearchFeedback) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	queryHash := hashQuery(feedback.Query)

	metrics, exists := sm.metrics[queryHash]
	if !exists {
		metrics = &SearchMetrics{
			QueryHash:     queryHash,
			Query:         feedback.Query,
			Feedback:      make([]SearchFeedback, 0),
			Metadata:      make(map[string]interface{}),
		}
		sm.metrics[queryHash] = metrics
	}

	metrics.Feedback = append(metrics.Feedback, *feedback)

	// 限制反馈数量
	if len(metrics.Feedback) > 100 {
		metrics.Feedback = metrics.Feedback[len(metrics.Feedback)-100:]
	}

	// 重新计算点击率
	sm.calculateClickThroughRate(metrics)
}

// calculateClickThroughRate 计算点击率
func (sm *SearchMonitor) calculateClickThroughRate(metrics *SearchMetrics) {
	if len(metrics.Feedback) == 0 {
		metrics.ClickThroughRate = 0
		return
	}

	clickedCount := 0
	for _, fb := range metrics.Feedback {
		if fb.Clicked {
			clickedCount++
		}
	}

	metrics.ClickThroughRate = float64(clickedCount) / float64(len(metrics.Feedback))
}

// GetMetrics 获取检索指标
func (sm *SearchMonitor) GetMetrics(query string) (*SearchMetrics, error) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	queryHash := hashQuery(query)
	metrics, exists := sm.metrics[queryHash]
	if !exists {
		return nil, fmt.Errorf("metrics not found for query: %s", query)
	}

	// 返回副本
	copy := *metrics
	copy.Feedback = make([]SearchFeedback, len(metrics.Feedback))
	for i, fb := range metrics.Feedback {
		copy.Feedback[i] = fb
	}

	return &copy, nil
}

// GetAllMetrics 获取所有检索指标
func (sm *SearchMonitor) GetAllMetrics() []*SearchMetrics {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	metrics := make([]*SearchMetrics, 0, len(sm.metrics))
	for _, m := range sm.metrics {
		// 返回副本
		copy := *m
		copy.Feedback = make([]SearchFeedback, len(m.Feedback))
		for i, fb := range m.Feedback {
			copy.Feedback[i] = fb
		}
		metrics = append(metrics, &copy)
	}

	return metrics
}

// GetTopQueries 获取热门查询
func (sm *SearchMonitor) GetTopQueries(limit int) []*SearchMetrics {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	// 按搜索次数排序
	metrics := make([]*SearchMetrics, 0, len(sm.metrics))
	for _, m := range sm.metrics {
		copy := *m
		metrics = append(metrics, &copy)
	}

	// 简单排序
	for i := 0; i < len(metrics); i++ {
		for j := i + 1; j < len(metrics); j++ {
			if metrics[i].TotalSearches < metrics[j].TotalSearches {
				metrics[i], metrics[j] = metrics[j], metrics[i]
			}
		}
	}

	if limit > 0 && len(metrics) > limit {
		metrics = metrics[:limit]
	}

	return metrics
}

// GetFailedQueries 获取失败的查询
func (sm *SearchMonitor) GetFailedQueries(limit int) []*SearchMetrics {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	failed := make([]*SearchMetrics, 0)
	for _, m := range sm.metrics {
		if m.FailedSearches > 0 {
			copy := *m
			failed = append(failed, &copy)
		}
	}

	// 按失败次数排序
	for i := 0; i < len(failed); i++ {
		for j := i + 1; j < len(failed); j++ {
			if failed[i].FailedSearches < failed[j].FailedSearches {
				failed[i], failed[j] = failed[j], failed[i]
			}
		}
	}

	if limit > 0 && len(failed) > limit {
		failed = failed[:limit]
	}

	return failed
}

// GetLowRatedQueries 获取低评分查询
func (sm *SearchMonitor) GetLowRatedQueries(limit int) []*SearchMetrics {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	lowRated := make([]*SearchMetrics, 0)
	for _, m := range sm.metrics {
		if len(m.Feedback) > 0 {
			// 计算平均评分
			totalRating := 0
			for _, fb := range m.Feedback {
				totalRating += fb.Rating
			}
			avgRating := float64(totalRating) / float64(len(m.Feedback))

			if avgRating < 3.0 {
				copy := *m
				lowRated = append(lowRated, &copy)
			}
		}
	}

	if limit > 0 && len(lowRated) > limit {
		lowRated = lowRated[:limit]
	}

	return lowRated
}

// GetStats 获取统计信息
func (sm *SearchMonitor) GetStats() map[string]interface{} {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	totalSearches := 0
	successfulSearches := 0
	failedSearches := 0
	totalFeedback := 0
	clickedCount := 0

	for _, m := range sm.metrics {
		totalSearches += m.TotalSearches
		successfulSearches += m.SuccessfulSearches
		failedSearches += m.FailedSearches
		totalFeedback += len(m.Feedback)

		for _, fb := range m.Feedback {
			if fb.Clicked {
				clickedCount++
			}
		}
	}

	successRate := 0.0
	if totalSearches > 0 {
		successRate = float64(successfulSearches) / float64(totalSearches) * 100
	}

	clickThroughRate := 0.0
	if totalFeedback > 0 {
		clickThroughRate = float64(clickedCount) / float64(totalFeedback) * 100
	}

	return map[string]interface{}{
		"total_queries":         len(sm.metrics),
		"total_searches":        totalSearches,
		"successful_searches":   successfulSearches,
		"failed_searches":       failedSearches,
		"success_rate":          successRate,
		"total_feedback":        totalFeedback,
		"click_through_rate":    clickThroughRate,
	}
}

// ClearMetrics 清除指标
func (sm *SearchMonitor) ClearMetrics(query string) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	queryHash := hashQuery(query)
	if _, exists := sm.metrics[queryHash]; !exists {
		return fmt.Errorf("metrics not found for query: %s", query)
	}

	delete(sm.metrics, queryHash)
	return nil
}

// ClearAllMetrics 清除所有指标
func (sm *SearchMonitor) ClearAllMetrics() {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.metrics = make(map[string]*SearchMetrics)
}

// ExportMetrics 导出指标
func (sm *SearchMonitor) ExportMetrics() ([]byte, error) {
	metrics := sm.GetAllMetrics()
	return json.MarshalIndent(metrics, "", "  ")
}

// ImportMetrics 导入指标
func (sm *SearchMonitor) ImportMetrics(data []byte) error {
	var metrics []*SearchMetrics
	if err := json.Unmarshal(data, &metrics); err != nil {
		return err
	}

	sm.mu.Lock()
	defer sm.mu.Unlock()

	for _, m := range metrics {
		sm.metrics[m.QueryHash] = m
	}

	return nil
}

// CleanupOldMetrics 清理旧指标
func (sm *SearchMonitor) CleanupOldMetrics(maxAge time.Duration) int {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	threshold := time.Now().Add(-maxAge)
	deleted := 0

	for queryHash, metrics := range sm.metrics {
		if metrics.LastSearchTime.Before(threshold) {
			delete(sm.metrics, queryHash)
			deleted++
		}
	}

	return deleted
}

// hashQuery 生成查询哈希（简化版）
func hashQuery(query string) string {
	// 简化版：直接使用查询作为哈希
	// 实际应用中应该使用更复杂的哈希算法
	return query
}

// EvaluateSearchQuality 评估检索质量
func (sm *SearchMonitor) EvaluateSearchQuality(query string) (*SearchQualityReport, error) {
	metrics, err := sm.GetMetrics(query)
	if err != nil {
		return nil, err
	}

	report := &SearchQualityReport{
		Query:           query,
		TotalSearches:   metrics.TotalSearches,
		SuccessRate:     0.0,
		AvgResponseTime: metrics.AvgResponseTime,
		AvgResultCount:  metrics.AvgResultCount,
		ClickThroughRate: metrics.ClickThroughRate,
		AvgRating:       0.0,
		QualityScore:    0.0,
		Recommendations: make([]string, 0),
	}

	if metrics.TotalSearches > 0 {
		report.SuccessRate = float64(metrics.SuccessfulSearches) / float64(metrics.TotalSearches) * 100
	}

	if len(metrics.Feedback) > 0 {
		totalRating := 0
		for _, fb := range metrics.Feedback {
			totalRating += fb.Rating
		}
		report.AvgRating = float64(totalRating) / float64(len(metrics.Feedback))
	}

	// 计算质量分数
	report.QualityScore = sm.calculateQualityScore(report)

	// 生成建议
	report.Recommendations = sm.generateRecommendations(report)

	return report, nil
}

// SearchQualityReport 检索质量报告
type SearchQualityReport struct {
	Query            string   `json:"query"`
	TotalSearches    int      `json:"total_searches"`
	SuccessRate      float64  `json:"success_rate"`
	AvgResponseTime  float64  `json:"avg_response_time"`
	AvgResultCount   float64  `json:"avg_result_count"`
	ClickThroughRate float64  `json:"click_through_rate"`
	AvgRating        float64  `json:"avg_rating"`
	QualityScore     float64  `json:"quality_score"` // 0-100
	Recommendations  []string `json:"recommendations"`
}

// calculateQualityScore 计算质量分数
func (sm *SearchMonitor) calculateQualityScore(report *SearchQualityReport) float64 {
	score := 0.0

	// 成功率权重 30%
	score += report.SuccessRate * 0.3

	// 点击率权重 30%
	score += report.ClickThroughRate * 0.3

	// 评分权重 40%
	score += report.AvgRating / 5.0 * 100 * 0.4

	return score
}

// generateRecommendations 生成建议
func (sm *SearchMonitor) generateRecommendations(report *SearchQualityReport) []string {
	recommendations := make([]string, 0)

	if report.SuccessRate < 80 {
		recommendations = append(recommendations, "成功率较低，建议检查查询解析和检索逻辑")
	}

	if report.AvgResponseTime > 1000 {
		recommendations = append(recommendations, "响应时间较长，建议优化索引和查询性能")
	}

	if report.AvgResultCount < 3 {
		recommendations = append(recommendations, "结果数量较少，建议扩大检索范围或优化查询改写")
	}

	if report.ClickThroughRate < 20 {
		recommendations = append(recommendations, "点击率较低，建议优化结果排序和展示")
	}

	if report.AvgRating < 3.0 {
		recommendations = append(recommendations, "用户评分较低，建议改进检索质量和结果相关性")
	}

	if report.QualityScore < 60 {
		recommendations = append(recommendations, "整体质量较低，建议全面优化检索系统")
	}

	if len(recommendations) == 0 {
		recommendations = append(recommendations, "检索质量良好，继续保持")
	}

	return recommendations
}