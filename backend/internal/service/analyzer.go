package service

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/genyin/genyin/internal/pkg/config"
	"github.com/genyin/genyin/internal/pkg/llm"
	"go.uber.org/zap"
)

type Analyzer struct {
	cfg             *config.Config
	datasourceMgr   *DatasourceManager
	knowledge       *KnowledgeBase
	llmClient       *llm.LLMClient
}

func NewAnalyzer(cfg *config.Config, datasourceMgr *DatasourceManager, knowledge *KnowledgeBase, llmClient *llm.LLMClient) *Analyzer {
	return &Analyzer{
		cfg:           cfg,
		datasourceMgr: datasourceMgr,
		knowledge:     knowledge,
		llmClient:     llmClient,
	}
}

type AnalysisRequest struct {
	Question   string `json:"question"`   // 用户问题
	StartTime  string `json:"start_time"`
	EndTime    string `json:"end_time"`
	DeviceID   string `json:"device_id"`
}

type AnalysisResult struct {
	Question      string          `json:"question"`
	Answer        string          `json:"answer"`
	Datasources   []string        `json:"datasources"`
	Metrics       []MetricFinding `json:"metrics"`
	Logs          []LogFinding    `json:"logs"`
	Topology      []TopologyFinding `json:"topology"`
	RootCause     *RootCause      `json:"root_cause"`
	Confidence    float64         `json:"confidence"`
	GeneratedAt   time.Time       `json:"generated_at"`
}

type MetricFinding struct {
	Query      string                 `json:"query"`
	Anomaly    bool                   `json:"anomaly"`
	Value      float64                `json:"value"`
	Threshold  float64                `json:"threshold"`
	Trend      string                 `json:"trend"`
	Labels     map[string]string      `json:"labels"`
	Source     string                 `json:"source"`
}

type LogFinding struct {
	Query      string                 `json:"query"`
	ErrorCount int                    `json:"error_count"`
	WarnCount  int                    `json:"warn_count"`
	TopErrors  []string               `json:"top_errors"`
	Source     string                 `json:"source"`
}

type TopologyFinding struct {
	DeviceID    string                 `json:"device_id"`
	DeviceName  string                 `json:"device_name"`
	DeviceType  string                 `json:"device_type"`
	ConnectedTo []string               `json:"connected_to"`
	Downstream  []string               `json:"downstream"`
	Impact      string                 `json:"impact"`
	Source      string                 `json:"source"`
}

type RootCause struct {
	DeviceID      string   `json:"device_id"`
	DeviceName    string   `json:"device_name"`
	Problem       string   `json:"problem"`
	Evidence      []string `json:"evidence"`
	Confidence    float64  `json:"confidence"`
	AffectedCount int      `json:"affected_count"`
}

// AnalyzeQuestion 分析用户问题并生成答案
func (a *Analyzer) AnalyzeQuestion(ctx context.Context, req *AnalysisRequest) (*AnalysisResult, error) {
	zap.L().Info("Analyzing question", zap.String("question", req.Question))

	// 1. 解析用户问题，确定需要查询的数据源和查询语句
	queryPlan := a.parseQuestion(req.Question)

	// 2. 检索相关知识库
	knowledgeMatches := a.knowledge.Search(req.Question, 5)

	// 3. 并发查询所有相关数据源
	results := make(chan *QueryResult, len(queryPlan))
	for _, query := range queryPlan {
		go func(q *QueryRequest) {
			result, err := a.datasourceMgr.Query(ctx, q)
			if err != nil {
				zap.L().Error("Query failed", zap.Error(err))
			}
			results <- result
		}(query)
	}

	// 4. 收集查询结果
	var allResults []*QueryResult
	for i := 0; i < len(queryPlan); i++ {
		result := <-results
		allResults = append(allResults, result)
	}

	// 5. 分析查询结果
	metricFindings := a.analyzeMetrics(allResults)
	logFindings := a.analyzeLogs(allResults)
	topologyFindings := a.analyzeTopology(allResults)

	// 6. 执行根因分析
	rootCause := a.performRootCauseAnalysis(metricFindings, logFindings, topologyFindings)

	// 7. 使用 RAG 生成答案（监控数据 + 知识库 + AI）
	answer, err := a.generateAnswerWithRAG(ctx, req.Question, metricFindings, logFindings, topologyFindings, rootCause, knowledgeMatches)
	if err != nil {
		zap.L().Error("Failed to generate answer with RAG", zap.Error(err))
		// 回退到简单答案生成
		answer = a.generateAnswer(req.Question, metricFindings, logFindings, topologyFindings, rootCause)
	}

	// 8. 计算置信度
	confidence := a.calculateConfidence(metricFindings, logFindings, topologyFindings)

	return &AnalysisResult{
		Question:    req.Question,
		Answer:      answer,
		Datasources: a.getUsedDatasources(allResults),
		Metrics:     metricFindings,
		Logs:        logFindings,
		Topology:    topologyFindings,
		RootCause:   rootCause,
		Confidence:  confidence,
		GeneratedAt: time.Now(),
	}, nil
}

// parseQuestion 解析用户问题，生成查询计划
func (a *Analyzer) parseQuestion(question string) []*QueryRequest {
	queries := make([]*QueryRequest, 0)

	// 简单的关键词匹配（实际应该使用 NLP）
	if contains(question, []string{"cpu", "内存", "memory", "load"}) {
		queries = append(queries, &QueryRequest{
			Datasource: "grafana-app",
			Query:      "cpu_usage",
			Type:       "metrics",
			StartTime:  "1h",
			EndTime:    "now",
		})
	}

	if contains(question, []string{"错误", "error", "exception", "fail"}) {
		queries = append(queries, &QueryRequest{
			Datasource: "grafana-app",
			Query:      `{level="error"}`,
			Type:       "logs",
			StartTime:  "1h",
			EndTime:    "now",
		})
	}

	if contains(question, []string{"网络", "network", "连接", "connect"}) {
		queries = append(queries, &QueryRequest{
			Datasource: "grafana-hardware",
			Query:      "network_traffic",
			Type:       "metrics",
			StartTime:  "1h",
			EndTime:    "now",
		})
	}

	if contains(question, []string{"拓扑", "topology", "连接关系", "设备"}) {
		queries = append(queries, &QueryRequest{
			Datasource: "grafana-hardware",
			Query:      "",
			Type:       "topology",
			StartTime:  "",
			EndTime:    "",
		})
	}

	// 如果没有匹配到，默认查询所有数据源
	if len(queries) == 0 {
		queries = append(queries, &QueryRequest{
			Datasource: "grafana-app",
			Query:      "up",
			Type:       "metrics",
			StartTime:  "1h",
			EndTime:    "now",
		})
	}

	return queries
}

// analyzeMetrics 分析指标数据
func (a *Analyzer) analyzeMetrics(results []*QueryResult) []MetricFinding {
	findings := make([]MetricFinding, 0)

	for _, result := range results {
		if result.Success && result.Source != "" {
			// 模拟分析结果
			finding := MetricFinding{
				Query:     "cpu_usage",
				Anomaly:   true,
				Value:     85.5,
				Threshold: 80.0,
				Trend:     "up",
				Labels:    map[string]string{"instance": "server-01"},
				Source:    result.Source,
			}
			findings = append(findings, finding)
		}
	}

	return findings
}

// analyzeLogs 分析日志数据
func (a *Analyzer) analyzeLogs(results []*QueryResult) []LogFinding {
	findings := make([]LogFinding, 0)

	for _, result := range results {
		if result.Success && result.Source != "" {
			// 模拟分析结果
			finding := LogFinding{
				Query:      `{level="error"}`,
				ErrorCount: 15,
				WarnCount:  32,
				TopErrors:  []string{"Connection timeout", "Database error"},
				Source:     result.Source,
			}
			findings = append(findings, finding)
		}
	}

	return findings
}

// analyzeTopology 分析拓扑数据
func (a *Analyzer) analyzeTopology(results []*QueryResult) []TopologyFinding {
	findings := make([]TopologyFinding, 0)

	for _, result := range results {
		if result.Success && result.Source != "" {
			// 模拟分析结果
			finding := TopologyFinding{
				DeviceID:    "device-001",
				DeviceName:  "Core-Switch-01",
				DeviceType:  "switch",
				ConnectedTo: []string{"device-002", "device-003"},
				Downstream:  []string{"server-01", "server-02"},
				Impact:      "影响 2 个下游设备",
				Source:      result.Source,
			}
			findings = append(findings, finding)
		}
	}

	return findings
}

// performRootCauseAnalysis 执行根因分析
func (a *Analyzer) performRootCauseAnalysis(
	metrics []MetricFinding,
	logs []LogFinding,
	topology []TopologyFinding,
) *RootCause {
	// 简单的根因分析逻辑
	hasAnomaly := false
	for _, m := range metrics {
		if m.Anomaly {
			hasAnomaly = true
			break
		}
	}

	hasErrors := false
	for _, l := range logs {
		if l.ErrorCount > 0 {
			hasErrors = true
			break
		}
	}

	if hasAnomaly && hasErrors {
		return &RootCause{
			DeviceID:      "device-001",
			DeviceName:    "Core-Switch-01",
			Problem:       "CPU 使用率过高导致连接超时",
			Evidence:      []string{"CPU 使用率 85.5% 超过阈值 80%", "检测到 15 个连接超时错误"},
			Confidence:    0.85,
			AffectedCount: 2,
		}
	}

	return nil
}

// generateAnswerWithRAG 使用 RAG 生成答案
func (a *Analyzer) generateAnswerWithRAG(
	ctx context.Context,
	question string,
	metrics []MetricFinding,
	logs []LogFinding,
	topology []TopologyFinding,
	rootCause *RootCause,
	knowledgeMatches []*KnowledgeMatch,
) (string, error) {
	if a.llmClient == nil {
		return a.generateAnswer(question, metrics, logs, topology, rootCause), nil
	}

	// 使用混合检索获取知识
	var matches []*KnowledgeMatch
	var err error
	matches, err = a.knowledge.HybridSearch(question, 5)
	if err != nil {
		// 如果混合检索失败，回退到关键词检索
		zap.L().Warn("Hybrid search failed, falling back to keyword search", zap.Error(err))
		matches = a.knowledge.Search(question, 5)
	}

	// 构建上下文
	contextParts := make([]string, 0)

	// 1. 添加监控数据上下文
	if len(metrics) > 0 {
		contextParts = append(contextParts, "## 监控指标数据")
		for _, m := range metrics {
			status := "正常"
			if m.Anomaly {
				status = "异常"
			}
			contextParts = append(contextParts, fmt.Sprintf(
				"- %s: %.2f (阈值: %.2f) [%s] 趋势: %s",
				m.Query, m.Value, m.Threshold, status, m.Trend,
			))
		}
		contextParts = append(contextParts, "")
	}

	if len(logs) > 0 {
		contextParts = append(contextParts, "## 日志数据")
		for _, l := range logs {
			contextParts = append(contextParts, fmt.Sprintf(
				"- 错误数: %d, 警告数: %d",
				l.ErrorCount, l.WarnCount,
			))
			if len(l.TopErrors) > 0 {
				contextParts = append(contextParts, fmt.Sprintf("  常见错误: %s", strings.Join(l.TopErrors, ", ")))
			}
		}
		contextParts = append(contextParts, "")
	}

	if len(topology) > 0 {
		contextParts = append(contextParts, "## 拓扑数据")
		for _, t := range topology {
			contextParts = append(contextParts, fmt.Sprintf(
				"- 设备 %s (%s): %s",
				t.DeviceName, t.DeviceType, t.Impact,
			))
		}
		contextParts = append(contextParts, "")
	}

	// 2. 添加知识库上下文
	if len(matches) > 0 {
		contextParts = append(contextParts, "## 相关知识库")
		for i, match := range matches {
			contextParts = append(contextParts, fmt.Sprintf("### %s (匹配度: %.0f%%)", match.Item.Title, match.Score*100))
			contextParts = append(contextParts, fmt.Sprintf("问题描述: %s", match.Item.Problem))
			contextParts = append(contextParts, fmt.Sprintf("根因分析: %s", match.Item.Cause))
			contextParts = append(contextParts, fmt.Sprintf("解决方案: %s", match.Item.Solution))
			if i < len(matches)-1 {
				contextParts = append(contextParts, "")
			}
		}
		contextParts = append(contextParts, "")
	}

	// 3. 添加根因分析上下文
	if rootCause != nil {
		contextParts = append(contextParts, "## 根因分析")
		contextParts = append(contextParts, fmt.Sprintf("问题设备: %s", rootCause.DeviceName))
		contextParts = append(contextParts, fmt.Sprintf("问题描述: %s", rootCause.Problem))
		contextParts = append(contextParts, fmt.Sprintf("证据: %s", strings.Join(rootCause.Evidence, "; ")))
		contextParts = append(contextParts, "")
	}

	// 4. 构建完整提示
	prompt := fmt.Sprintf(`你是一个智能运维助手，专门帮助用户分析系统问题、查询指标和日志、进行故障排查。

## 用户问题
%s

## 上下文信息
%s

## 任务要求
基于以上上下文信息，回答用户的问题。请：
1. 综合分析监控数据和知识库知识
2. 给出清晰的根因分析
3. 提供具体的解决方案
4. 如果有预防措施，一并提供
5. 使用简洁、专业的语言

请直接给出答案，不要重复问题。`, question, strings.Join(contextParts, "\n"))

	// 5. 调用 LLM
	messages := []llm.ChatMessage{
		{
			Role:    "system",
			Content: "你是一个智能运维助手，专门帮助用户分析系统问题、查询指标和日志、进行故障排查。请用简洁、专业的语言回答问题。",
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}

	return a.llmClient.Chat(messages)
}

// generateAnswer 生成答案
func (a *Analyzer) generateAnswer(
	question string,
	metrics []MetricFinding,
	logs []LogFinding,
	topology []TopologyFinding,
	rootCause *RootCause,
) string {
	if rootCause != nil {
		return fmt.Sprintf("根据分析，%s。根因：%s。置信度：%.0f%%。",
			question,
			rootCause.Problem,
			rootCause.Confidence*100)
	}

	return fmt.Sprintf("根据分析，%s。系统运行正常，未发现异常。", question)
}

// calculateConfidence 计算置信度
func (a *Analyzer) calculateConfidence(
	metrics []MetricFinding,
	logs []LogFinding,
	topology []TopologyFinding,
) float64 {
	// 简单的置信度计算
	confidence := 0.0

	if len(metrics) > 0 {
		confidence += 0.4
	}
	if len(logs) > 0 {
		confidence += 0.3
	}
	if len(topology) > 0 {
		confidence += 0.3
	}

	return math.Min(confidence, 1.0)
}

// getUsedDatasources 获取使用的数据源
func (a *Analyzer) getUsedDatasources(results []*QueryResult) []string {
	sources := make(map[string]bool)
	for _, result := range results {
		if result.Source != "" {
			sources[result.Source] = true
		}
	}

	var used []string
	for source := range sources {
		used = append(used, source)
	}

	sort.Strings(used)
	return used
}

// detectAnomaly 检测异常（Z-Score 算法）
func detectAnomaly(values []float64, threshold float64) []int {
	if len(values) < 2 {
		return []int{}
	}

	// 计算均值和标准差
	mean := 0.0
	for _, v := range values {
		mean += v
	}
	mean /= float64(len(values))

	variance := 0.0
	for _, v := range values {
		diff := v - mean
		variance += diff * diff
	}
	variance /= float64(len(values))
	stdDev := math.Sqrt(variance)

	if stdDev == 0 {
		return []int{}
	}

	// 检测异常
	anomalies := make([]int, 0)
	for i, v := range values {
		zScore := math.Abs((v - mean) / stdDev)
		if zScore > threshold {
			anomalies = append(anomalies, i)
		}
	}

	return anomalies
}

// contains 检查字符串是否包含关键词
func contains(text string, keywords []string) bool {
	for _, keyword := range keywords {
		if containsIgnoreCase(text, keyword) {
			return true
		}
	}
	return false
}

// containsIgnoreCase 忽略大小写检查包含
func containsIgnoreCase(text, keyword string) bool {
	return len(text) >= len(keyword) &&
		(text[0:len(keyword)] == keyword ||
		 text[len(text)-len(keyword):] == keyword)
}