package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"
)

// QueryPlanner 查询计划生成器
type QueryPlanner struct {
	kbV2 *KnowledgeBaseV2
}

// NewQueryPlanner 创建查询计划生成器
func NewQueryPlanner(kbV2 *KnowledgeBaseV2) *QueryPlanner {
	return &QueryPlanner{
		kbV2: kbV2,
	}
}

// QueryPlan 查询计划
type QueryPlan struct {
	ID           string           `json:"id"`
	Question     string           `json:"question"`
	Datasources  []string         `json:"datasources"`  // 涉及的数据源
	Queries      []*QueryStep     `json:"queries"`      // 查询步骤
	Relations    []*RelationStep  `json:"relations"`    // 关联步骤
	Context      *QueryContext    `json:"context"`      // 查询上下文
	CreatedAt    time.Time        `json:"created_at"`
}

// QueryStep 查询步骤
type QueryStep struct {
	ID          string            `json:"id"`
	Order       int               `json:"order"`       // 执行顺序
	Datasource  string            `json:"datasource"`  // 数据源类型
	Query       string            `json:"query"`       // 查询语句
	QueryType   string            `json:"query_type"`  // 查询类型
	Variables   map[string]string `json:"variables"`   // 查询变量
	DependsOn   []string          `json:"depends_on"`  // 依赖的步骤 ID
	Description string            `json:"description"`
}

// RelationStep 关联步骤
type RelationStep struct {
	ID          string   `json:"id"`
	Order       int      `json:"order"`
	FromStep    string   `json:"from_step"`    // 源步骤 ID
	ToStep      string   `json:"to_step"`      // 目标步骤 ID
	JoinBy      []string `json:"join_by"`      // 关联字段
	Description string   `json:"description"`
}

// QueryContext 查询上下文
type QueryContext struct {
	TimeRange   string            `json:"time_range"`   // 时间范围
	Labels      map[string]string `json:"labels"`       // 标签过滤
	TraceID     string            `json:"trace_id"`     // 追踪 ID
	ServiceName string            `json:"service_name"` // 服务名称
	DeviceID    string            `json:"device_id"`    // 设备 ID
}

// GeneratePlan 生成查询计划
func (qp *QueryPlanner) GeneratePlan(ctx context.Context, question string) (*QueryPlan, error) {
	zap.L().Info("Generating query plan", zap.String("question", question))

	plan := &QueryPlan{
		ID:        fmt.Sprintf("plan-%d", time.Now().Unix()),
		Question:  question,
		CreatedAt: time.Now(),
	}

	// 1. 识别涉及的数据源
	datasources, err := qp.kbV2.IdentifyDatasource(question)
	if err != nil {
		return nil, fmt.Errorf("failed to identify datasources: %w", err)
	}

	for _, ds := range datasources {
		plan.Datasources = append(plan.Datasources, ds.ID)
	}

	// 2. 解析查询上下文
	plan.Context = qp.parseContext(question)

	// 3. 生成查询步骤
	queries, err := qp.generateQuerySteps(question, datasources, plan.Context)
	if err != nil {
		return nil, fmt.Errorf("failed to generate query steps: %w", err)
	}

	plan.Queries = queries

	// 4. 生成关联步骤
	relations, err := qp.generateRelationSteps(datasources)
	if err != nil {
		return nil, fmt.Errorf("failed to generate relation steps: %w", err)
	}

	plan.Relations = relations

	zap.L().Info("Query plan generated",
		zap.String("plan_id", plan.ID),
		zap.Int("datasources", len(plan.Datasources)),
		zap.Int("queries", len(plan.Queries)),
		zap.Int("relations", len(plan.Relations)),
	)

	return plan, nil
}

// parseContext 解析查询上下文
func (qp *QueryPlanner) parseContext(question string) *QueryContext {
	ctx := &QueryContext{
		Labels: make(map[string]string),
	}

	questionLower := strings.ToLower(question)

	// 解析时间范围
	if strings.Contains(questionLower, "最近1小时") || strings.Contains(questionLower, "1h") {
		ctx.TimeRange = "1h"
	} else if strings.Contains(questionLower, "最近24小时") || strings.Contains(questionLower, "24h") {
		ctx.TimeRange = "24h"
	} else if strings.Contains(questionLower, "最近7天") || strings.Contains(questionLower, "7d") {
		ctx.TimeRange = "7d"
	} else {
		ctx.TimeRange = "1h" // 默认 1 小时
	}

	// 解析标签
	if strings.Contains(questionLower, "服务") {
		// 尝试提取服务名
		words := strings.Fields(question)
		for i, word := range words {
			if word == "服务" && i+1 < len(words) {
				ctx.ServiceName = words[i+1]
				break
			}
		}
	}

	if strings.Contains(questionLower, "设备") {
		// 尝试提取设备 ID
		words := strings.Fields(question)
		for i, word := range words {
			if word == "设备" && i+1 < len(words) {
				ctx.DeviceID = words[i+1]
				break
			}
		}
	}

	// 解析 trace_id
	if strings.Contains(questionLower, "trace_id") || strings.Contains(questionLower, "trace") {
		words := strings.Fields(question)
		for _, word := range words {
			if strings.Contains(word, "trace") && len(word) > 10 {
				ctx.TraceID = word
				break
			}
		}
	}

	return ctx
}

// generateQuerySteps 生成查询步骤
func (qp *QueryPlanner) generateQuerySteps(question string, datasources []*DatasourceKnowledge, ctx *QueryContext) ([]*QueryStep, error) {
	steps := make([]*QueryStep, 0)
	order := 1

	questionLower := strings.ToLower(question)

	for _, ds := range datasources {
		switch ds.Type {
		case "metrics":
			// 生成指标查询
			if strings.Contains(questionLower, "cpu") {
				steps = append(steps, &QueryStep{
					ID:          fmt.Sprintf("query-%d", order),
					Order:       order,
					Datasource:  ds.ID,
					QueryType:   "range_query",
					Query:       qp.buildCPUQuery(ctx),
					Variables:   map[string]string{"job": ctx.ServiceName},
					Description: "查询 CPU 使用率",
				})
				order++
			}

			if strings.Contains(questionLower, "内存") || strings.Contains(questionLower, "memory") {
				steps = append(steps, &QueryStep{
					ID:          fmt.Sprintf("query-%d", order),
					Order:       order,
					Datasource:  ds.ID,
					QueryType:   "range_query",
					Query:       qp.buildMemoryQuery(ctx),
					Variables:   map[string]string{"job": ctx.ServiceName},
					Description: "查询内存使用率",
				})
				order++
			}

			// 如果没有特定查询，生成通用查询
			if len(steps) == 0 {
				steps = append(steps, &QueryStep{
					ID:          fmt.Sprintf("query-%d", order),
					Order:       order,
					Datasource:  ds.ID,
					QueryType:   "range_query",
					Query:       qp.buildGenericMetricQuery(ctx),
					Variables:   map[string]string{"job": ctx.ServiceName},
					Description: "查询通用指标",
				})
				order++
			}

		case "logs":
			// 生成日志查询
			if strings.Contains(questionLower, "错误") || strings.Contains(questionLower, "error") {
				steps = append(steps, &QueryStep{
					ID:          fmt.Sprintf("query-%d", order),
					Order:       order,
					Datasource:  ds.ID,
					QueryType:   "log_query",
					Query:       qp.buildErrorLogQuery(ctx),
					Variables:   map[string]string{"service": ctx.ServiceName},
					Description: "查询错误日志",
				})
				order++
			}

			// 如果没有特定查询，生成通用日志查询
			if len(steps) == 0 || !strings.Contains(questionLower, "错误") {
				steps = append(steps, &QueryStep{
					ID:          fmt.Sprintf("query-%d", order),
					Order:       order,
					Datasource:  ds.ID,
					QueryType:   "log_query",
					Query:       qp.buildGenericLogQuery(ctx),
					Variables:   map[string]string{"service": ctx.ServiceName},
					Description: "查询通用日志",
				})
				order++
			}

		case "traces":
			// 生成追踪查询
			if ctx.TraceID != "" {
				steps = append(steps, &QueryStep{
					ID:          fmt.Sprintf("query-%d", order),
					Order:       order,
					Datasource:  ds.ID,
					QueryType:   "trace_query",
					Query:       fmt.Sprintf(`trace_id="%s"`, ctx.TraceID),
					Variables:   map[string]string{"trace_id": ctx.TraceID},
					Description: "查询指定追踪",
				})
				order++
			} else if ctx.ServiceName != "" {
				steps = append(steps, &QueryStep{
					ID:          fmt.Sprintf("query-%d", order),
					Order:       order,
					Datasource:  ds.ID,
					QueryType:   "trace_query",
					Query:       qp.buildTraceByServiceQuery(ctx),
					Variables:   map[string]string{"service": ctx.ServiceName},
					Description: "查询服务追踪",
				})
				order++
			}
		}
	}

	return steps, nil
}

// generateRelationSteps 生成关联步骤
func (qp *QueryPlanner) generateRelationSteps(datasources []*DatasourceKnowledge) ([]*RelationStep, error) {
	steps := make([]*RelationStep, 0)
	order := 1

	// 如果同时有 metrics 和 logs，添加关联步骤
	hasMetrics := false
	hasLogs := false
	hasTraces := false

	for _, ds := range datasources {
		switch ds.Type {
		case "metrics":
			hasMetrics = true
		case "logs":
			hasLogs = true
		case "traces":
			hasTraces = true
		}
	}

	if hasMetrics && hasLogs {
		steps = append(steps, &RelationStep{
			ID:          fmt.Sprintf("relation-%d", order),
			Order:       order,
			FromStep:    "query-1", // 假设第一个查询是 metrics
			ToStep:      "query-2", // 假设第二个查询是 logs
			JoinBy:      []string{"trace_id", "service_name"},
			Description: "关联 Metrics 和 Logs",
		})
		order++
	}

	if hasLogs && hasTraces {
		steps = append(steps, &RelationStep{
			ID:          fmt.Sprintf("relation-%d", order),
			Order:       order,
			FromStep:    "query-2",
			ToStep:      "query-3",
			JoinBy:      []string{"trace_id"},
			Description: "关联 Logs 和 Traces",
		})
		order++
	}

	if hasMetrics && hasTraces {
		steps = append(steps, &RelationStep{
			ID:          fmt.Sprintf("relation-%d", order),
			Order:       order,
			FromStep:    "query-1",
			ToStep:      "query-3",
			JoinBy:      []string{"service_name"},
			Description: "关联 Metrics 和 Traces",
		})
		order++
	}

	return steps, nil
}

// buildCPUQuery 构建 CPU 查询
func (qp *QueryPlanner) buildCPUQuery(ctx *QueryContext) string {
	query := "rate(process_cpu_seconds_total"
	if ctx.ServiceName != "" {
		query += fmt.Sprintf(`{job="%s"`, ctx.ServiceName)
	}
	query += fmt.Sprintf(`[%s]) * 100`, ctx.TimeRange)
	return query
}

// buildMemoryQuery 构建内存查询
func (qp *QueryPlanner) buildMemoryQuery(ctx *QueryContext) string {
	query := "process_resident_memory_bytes"
	if ctx.ServiceName != "" {
		query += fmt.Sprintf(`{job="%s"`, ctx.ServiceName)
	}
	query += fmt.Sprintf(` / 1024 / 1024 / 1024`, ctx.TimeRange)
	return query
}

// buildGenericMetricQuery 构建通用指标查询
func (qp *QueryPlanner) buildGenericMetricQuery(ctx *QueryContext) string {
	query := "up"
	if ctx.ServiceName != "" {
		query += fmt.Sprintf(`{job="%s"`, ctx.ServiceName)
	}
	return query
}

// buildErrorLogQuery 构建错误日志查询
func (qp *QueryPlanner) buildErrorLogQuery(ctx *QueryContext) string {
	query := `{level="error"`
	if ctx.ServiceName != "" {
		query += fmt.Sprintf(`, service="%s"`, ctx.ServiceName)
	}
	query += `} | line_format "{{.message}}"`
	return query
}

// buildGenericLogQuery 构建通用日志查询
func (qp *QueryPlanner) buildGenericLogQuery(ctx *QueryContext) string {
	query := `{}`
	if ctx.ServiceName != "" {
		query = fmt.Sprintf(`{service="%s"}`, ctx.ServiceName)
	}
	return query
}

// buildTraceByServiceQuery 构建按服务查询追踪
func (qp *QueryPlanner) buildTraceByServiceQuery(ctx *QueryContext) string {
	return fmt.Sprintf(`service.name="%s" | duration > 1`, ctx.ServiceName)
}