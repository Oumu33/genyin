package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/genyin/genyin/internal/pkg/config"
	"github.com/genyin/genyin/internal/pkg/llm"
	"go.uber.org/zap"
)

// AnalyzerV2 增强版分析器
type AnalyzerV2 struct {
	cfg                 *config.Config
	datasourceMgr       *DatasourceManager
	knowledgeV2         *KnowledgeBaseV2
	queryPlanner        *QueryPlanner
	correlationAnalyzer *CorrelationAnalyzer
	llmClient           *llm.LLMClient
}

// NewAnalyzerV2 创建增强版分析器
func NewAnalyzerV2(
	cfg *config.Config,
	datasourceMgr *DatasourceManager,
	knowledgeV2 *KnowledgeBaseV2,
	queryPlanner *QueryPlanner,
	correlationAnalyzer *CorrelationAnalyzer,
	llmClient *llm.LLMClient,
) *AnalyzerV2 {
	return &AnalyzerV2{
		cfg:                 cfg,
		datasourceMgr:       datasourceMgr,
		knowledgeV2:         knowledgeV2,
		queryPlanner:        queryPlanner,
		correlationAnalyzer: correlationAnalyzer,
		llmClient:           llmClient,
	}
}

// AnalyzeQuestionV2 增强版问题分析
func (a *AnalyzerV2) AnalyzeQuestionV2(ctx context.Context, req *AnalysisRequest) (*AnalysisResult, error) {
	zap.L().Info("Analyzing question with RAG v2", zap.String("question", req.Question))

	// 1. 生成查询计划
	queryPlan, err := a.queryPlanner.GeneratePlan(ctx, req.Question)
	if err != nil {
		return nil, fmt.Errorf("failed to generate query plan: %w", err)
	}

	zap.L().Info("Query plan generated",
		zap.String("plan_id", queryPlan.ID),
		zap.Int("datasources", len(queryPlan.Datasources)),
		zap.Int("queries", len(queryPlan.Queries)),
		zap.Int("relations", len(queryPlan.Relations)),
	)

	// 2. 执行关联分析
	correlationResult, err := a.correlationAnalyzer.AnalyzeCorrelation(ctx, queryPlan)
	if err != nil {
		return nil, fmt.Errorf("failed to analyze correlation: %w", err)
	}

	// 3. 检索相关知识库
	knowledgeContext := a.buildKnowledgeContext(queryPlan, correlationResult)

	// 4. 生成答案
	answer, err := a.generateAnswerWithRAGV2(req.Question, queryPlan, correlationResult, knowledgeContext)
	if err != nil {
		return nil, fmt.Errorf("failed to generate answer: %w", err)
	}

	// 5. 构建结果
	result := &AnalysisResult{
		Question:    req.Question,
		Answer:      answer,
		Datasources: queryPlan.Datasources,
		Metrics:     a.convertMetricCorrelations(correlationResult.Metrics),
		Logs:        a.convertLogCorrelations(correlationResult.Logs),
		Topology:    a.convertTraceCorrelations(correlationResult.Traces),
		RootCause:   a.extractRootCause(correlationResult),
		Confidence:  correlationResult.Confidence,
		GeneratedAt: time.Now(),
	}

	return result, nil
}

// buildKnowledgeContext 构建知识库上下文
func (a *AnalyzerV2) buildKnowledgeContext(plan *QueryPlan, corrResult *CorrelationResult) string {
	var context strings.Builder

	context.WriteString("=== 知识库上下文 ===\n\n")

	// 添加数据源知识
	for _, dsID := range plan.Datasources {
		ds, err := a.knowledgeV2.GetDatasource(dsID)
		if err != nil {
			continue
		}

		context.WriteString(fmt.Sprintf("数据源: %s (%s)\n", ds.Name, ds.Type))
		context.WriteString(fmt.Sprintf("查询语言: %s\n", ds.QueryLang))
		context.WriteString("最佳实践:\n")

		for _, bp := range ds.BestPractices {
			context.WriteString(fmt.Sprintf("- %s: %s\n", bp.Title, bp.Description))
		}

		context.WriteString("\n")
	}

	// 添加关联规则
	for _, relation := range plan.Relations {
		context.WriteString(fmt.Sprintf("关联规则: %s → %s\n", relation.FromStep, relation.ToStep))
		context.WriteString(fmt.Sprintf("关联字段: %s\n", strings.Join(relation.JoinBy, ", ")))
		context.WriteString(fmt.Sprintf("说明: %s\n\n", relation.Description))
	}

	// 添加查询模板
	for _, step := range plan.Queries {
		template, err := a.knowledgeV2.GetQueryTemplate(step.ID)
		if err == nil {
			context.WriteString(fmt.Sprintf("查询模板: %s\n", template.Name))
			context.WriteString(fmt.Sprintf("查询语句: %s\n", template.Query))
			context.WriteString(fmt.Sprintf("说明: %s\n\n", template.Description))
		}
	}

	return context.String()
}

// generateAnswerWithRAGV2 使用 RAG v2 生成答案
func (a *AnalyzerV2) generateAnswerWithRAGV2(
	question string,
	plan *QueryPlan,
	corrResult *CorrelationResult,
	knowledgeContext string,
) (string, error) {
	// 构建提示词
	prompt := fmt.Sprintf(`你是一个智能可观测性分析助手。请根据以下信息回答用户的问题。

=== 用户问题 ===
%s

=== 查询计划 ===
涉及数据源: %s
查询步骤: %d
关联步骤: %d

=== 关联分析结果 ===
%s

=== 知识库上下文 ===
%s

=== 要求 ===
1. 基于关联分析结果和知识库上下文，提供详细的分析
2. 如果发现异常，说明异常的原因和影响
3. 提供具体的解决方案和建议
4. 引用相关的最佳实践
5. 如果有多个数据源关联，说明它们之间的关系
6. 使用清晰的结构和格式
`,
		question,
		strings.Join(plan.Datasources, ", "),
		len(plan.Queries),
		len(plan.Relations),
		corrResult.Summary,
		knowledgeContext,
	)

	// 调用 LLM 生成答案
	if a.llmClient != nil {
		messages := []llm.ChatMessage{
			{
				Role:    "system",
				Content: "你是一个智能可观测性分析助手，专门帮助用户分析系统问题、查询指标和日志、进行故障排查。请用简洁、专业的语言回答问题。",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		}
		answer, err := a.llmClient.Chat(messages)
		if err == nil {
			return answer, nil
		}
		zap.L().Error("Failed to generate answer with LLM", zap.Error(err))
	}

	// 回退到简单答案生成
	return a.generateSimpleAnswer(question, plan, corrResult), nil
}

// generateSimpleAnswer 生成简单答案
func (a *AnalyzerV2) generateSimpleAnswer(question string, plan *QueryPlan, corrResult *CorrelationResult) string {
	var answer strings.Builder

	answer.WriteString(fmt.Sprintf("根据分析，%s。\n\n", question))
	answer.WriteString(fmt.Sprintf("涉及数据源: %s\n\n", strings.Join(plan.Datasources, ", ")))
	answer.WriteString(fmt.Sprintf("关联分析结果:\n%s\n\n", corrResult.Summary))

	// 添加数据源特定建议
	for _, dsID := range plan.Datasources {
		ds, err := a.knowledgeV2.GetDatasource(dsID)
		if err != nil {
			continue
		}

		issues, examples := a.knowledgeV2.SearchByDatasource(dsID, question)
		if len(issues) > 0 {
			answer.WriteString(fmt.Sprintf("\n=== %s 相关问题 ===\n", ds.Name))
			for _, issue := range issues {
				answer.WriteString(fmt.Sprintf("- %s: %s\n", issue.Title, issue.Solution))
			}
		}

		if len(examples) > 0 {
			answer.WriteString(fmt.Sprintf("\n=== %s 查询示例 ===\n", ds.Name))
			for _, example := range examples {
				answer.WriteString(fmt.Sprintf("- %s: %s\n", example.Title, example.Query))
			}
		}
	}

	return answer.String()
}

// convertMetricCorrelations 转换指标关联为 MetricFinding
func (a *AnalyzerV2) convertMetricCorrelations(corrs []*MetricCorrelation) []MetricFinding {
	findings := make([]MetricFinding, 0)

	for _, corr := range corrs {
		finding := MetricFinding{
			Query:     corr.Query,
			Anomaly:   corr.Anomaly,
			Trend:     corr.Trend,
			Labels:    corr.Labels,
			Source:    corr.DataSource,
		}

		if len(corr.Values) > 0 {
			finding.Value = corr.Values[len(corr.Values)-1]
		}

		findings = append(findings, finding)
	}

	return findings
}

// convertLogCorrelations 转换日志关联为 LogFinding
func (a *AnalyzerV2) convertLogCorrelations(corrs []*LogCorrelation) []LogFinding {
	findings := make([]LogFinding, 0)

	for _, corr := range corrs {
		finding := LogFinding{
			Query:     corr.Query,
			ErrorCount: corr.ErrorCount,
			WarnCount: corr.WarnCount,
			TopErrors: corr.TopErrors,
			Source:    corr.DataSource,
		}

		findings = append(findings, finding)
	}

	return findings
}

// convertTraceCorrelations 转换追踪关联为 TopologyFinding
func (a *AnalyzerV2) convertTraceCorrelations(corrs []*TraceCorrelation) []TopologyFinding {
	findings := make([]TopologyFinding, 0)

	for _, corr := range corrs {
		finding := TopologyFinding{
			DeviceID:    corr.TraceID,
			DeviceName:  corr.ServiceName,
			DeviceType:  "service",
			Impact:      fmt.Sprintf("Duration: %.2fs, Spans: %d", corr.Duration, corr.SpanCount),
			Source:      corr.DataSource,
		}

		findings = append(findings, finding)
	}

	return findings
}

// extractRootCause 提取根因
func (a *AnalyzerV2) extractRootCause(corrResult *CorrelationResult) *RootCause {
	// 检查是否有异常指标
	for _, metric := range corrResult.Metrics {
		if metric.Anomaly {
			return &RootCause{
				DeviceID:   metric.Query,
				DeviceName: metric.DataSource,
				Problem:    fmt.Sprintf("指标异常: %s (趋势: %s)", metric.Query, metric.Trend),
				Evidence:   []string{fmt.Sprintf("值: %v", metric.Values)},
				Confidence: 0.8,
			}
		}
	}

	// 检查是否有错误日志
	for _, log := range corrResult.Logs {
		if log.ErrorCount > 0 {
			return &RootCause{
				DeviceID:   log.Query,
				DeviceName: log.DataSource,
				Problem:    fmt.Sprintf("检测到 %d 个错误", log.ErrorCount),
				Evidence:   log.TopErrors,
				Confidence: 0.7,
			}
		}
	}

	return nil
}