package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// KnowledgeBaseV2 增强版知识库
type KnowledgeBaseV2 struct {
	datasourceDir string
	datasources   map[string]*DatasourceKnowledge
	relations     map[string][]*RelationRule
	queries       map[string]*QueryTemplate
	mu            sync.RWMutex
}

// DatasourceKnowledge 数据源知识
type DatasourceKnowledge struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`        // VictoriaMetrics, Loki, Tempo, Mimir, Pyroscope
	Type        string                 `json:"type"`        // metrics, logs, traces, profiles
	QueryLang   string                 `json:"query_lang"`  // MetricsQL, LogQL, TempoQL, PromQL
	APIEndpoint string                 `json:"api_endpoint"`
	Capabilities []string              `json:"capabilities"` // 查询能力
	Keywords    []string               `json:"keywords"`     // 检索关键词
	BestPractices []*BestPractice      `json:"best_practices"` // 最佳实践
	CommonIssues []*CommonIssue         `json:"common_issues"` // 常见问题
	QueryExamples []*QueryExample      `json:"query_examples"` // 查询示例
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// BestPractice 最佳实践
type BestPractice struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Steps       []string `json:"steps"`
	Examples    []string `json:"examples"`
}

// CommonIssue 常见问题
type CommonIssue struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Symptoms    []string `json:"symptoms"`
	Cause       string   `json:"cause"`
	Solution    string   `json:"solution"`
	Prevention  string   `json:"prevention"`
}

// QueryExample 查询示例
type QueryExample struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Query       string `json:"query"`
	Explanation string `json:"explanation"`
}

// RelationRule 关联规则
type RelationRule struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	FromType    string   `json:"from_type"`    // metrics, logs, traces, profiles
	ToType      string   `json:"to_type"`      // metrics, logs, traces, profiles
	JoinBy      []string `json:"join_by"`      // 关联字段：trace_id, service_name, device_id
	Description string   `json:"description"`
	Example     string   `json:"example"`
}

// QueryTemplate 查询模板
type QueryTemplate struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Scenario    string                 `json:"scenario"`    // 使用场景
	Datasource  string                 `json:"datasource"`  // 数据源类型
	Query       string                 `json:"query"`       // 查询模板（支持变量）
	Variables   map[string]string      `json:"variables"`   // 变量定义
	Description string                 `json:"description"`
	Example     string                 `json:"example"`
}

// NewKnowledgeBaseV2 创建增强版知识库
func NewKnowledgeBaseV2(datasourceDir string) (*KnowledgeBaseV2, error) {
	kb := &KnowledgeBaseV2{
		datasourceDir: datasourceDir,
		datasources:   make(map[string]*DatasourceKnowledge),
		relations:     make(map[string][]*RelationRule),
		queries:       make(map[string]*QueryTemplate),
	}

	// 确保目录存在
	if err := os.MkdirAll(filepath.Join(datasourceDir, "datasources"), 0755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(datasourceDir, "relations"), 0755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(datasourceDir, "queries"), 0755); err != nil {
		return nil, err
	}

	// 加载知识库
	if err := kb.load(); err != nil {
		return nil, err
	}

	// 如果知识库为空，初始化默认知识
	if len(kb.datasources) == 0 {
		if err := kb.initDefaultKnowledge(); err != nil {
			return nil, err
		}
	}

	return kb, nil
}

// load 加载知识库
func (kb *KnowledgeBaseV2) load() error {
	// 加载数据源知识
	files, _ := filepath.Glob(filepath.Join(kb.datasourceDir, "datasources", "*.json"))
	for _, file := range files {
		var ds DatasourceKnowledge
		if data, err := os.ReadFile(file); err == nil {
			if err := json.Unmarshal(data, &ds); err == nil {
				kb.datasources[ds.ID] = &ds
			}
		}
	}

	// 加载关联规则
	files, _ = filepath.Glob(filepath.Join(kb.datasourceDir, "relations", "*.json"))
	for _, file := range files {
		var rules []*RelationRule
		if data, err := os.ReadFile(file); err == nil {
			if err := json.Unmarshal(data, &rules); err == nil {
				for _, rule := range rules {
					kb.relations[rule.FromType] = append(kb.relations[rule.FromType], rule)
				}
			}
		}
	}

	// 加载查询模板
	files, _ = filepath.Glob(filepath.Join(kb.datasourceDir, "queries", "*.json"))
	for _, file := range files {
		var templates []*QueryTemplate
		if data, err := os.ReadFile(file); err == nil {
			if err := json.Unmarshal(data, &templates); err == nil {
				for _, tmpl := range templates {
					kb.queries[tmpl.ID] = tmpl
				}
			}
		}
	}

	return nil
}

// initDefaultKnowledge 初始化默认知识
func (kb *KnowledgeBaseV2) initDefaultKnowledge() error {
	// VictoriaMetrics 知识
	victoriaMetrics := &DatasourceKnowledge{
		ID:          "vm",
		Name:        "VictoriaMetrics",
		Type:        "metrics",
		QueryLang:   "MetricsQL",
		APIEndpoint: "http://localhost:8428/api/v1/query",
		Capabilities: []string{"range_query", "instant_query", "aggregation", "recording_rules"},
		Keywords:    []string{"victoriametrics", "vm", "metrics", "指标", "时序", "vmauth"},
		BestPractices: []*BestPractice{
			{
				Title:       "优化查询性能",
				Description: "如何优化 VictoriaMetrics 查询性能",
				Steps: []string{
					"使用时间范围限制",
					"减少标签数量",
					"使用 recording rules",
					"优化查询语句",
				},
				Examples: []string{
					"不要查询所有标签：sum(metric) 而不是 sum(metric) by (label)",
					"使用时间范围：metric[1h] 而不是 metric",
				},
			},
			{
				Title:       "使用 vmauth",
				Description: "如何使用 vmauth 进行多租户认证",
				Steps: []string{
					"配置 vmauth 用户",
					"设置查询路由规则",
					"配置认证方式",
				},
				Examples: []string{
					"vmauth 配置文件示例",
					"查询时使用 Authorization header",
				},
			},
		},
		CommonIssues: []*CommonIssue{
			{
				Title:       "查询超时",
				Description: "VictoriaMetrics 查询超时",
				Symptoms:    []string{"查询返回超时错误", "响应时间过长"},
				Cause:       "查询时间范围过大、标签数量过多、聚合函数复杂",
				Solution:    "缩小时间范围、减少标签、简化查询、使用 recording rules",
				Prevention:  "设置合理的查询超时时间、使用查询缓存",
			},
			{
				Title:       "高基数问题",
				Description: "指标基数过高导致性能问题",
				Symptoms:    []string{"查询变慢", "内存占用高", "存储增长快"},
				Cause:       "标签值过多、标签组合过多",
				Solution:    "减少标签数量、使用标签基数限制、优化指标设计",
				Prevention:  "监控标签基数、设置基数告警",
			},
		},
		QueryExamples: []*QueryExample{
			{
				Title:       "查询 CPU 使用率",
				Description: "查询最近 1 小时的 CPU 使用率",
				Query:       "rate(process_cpu_seconds_total[5m]) * 100",
				Explanation: "使用 rate 函数计算每秒 CPU 时间，乘以 100 转换为百分比",
			},
			{
				Title:       "查询 vmauth 查询延迟",
				Description: "查询 vmauth 的查询延迟",
				Query:       "histogram_quantile(0.95, rate(vmauth_request_duration_seconds_bucket[5m]))",
				Explanation: "计算 P95 查询延迟",
			},
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Loki 知识
	loki := &DatasourceKnowledge{
		ID:          "loki",
		Name:        "Loki",
		Type:        "logs",
		QueryLang:   "LogQL",
		APIEndpoint: "http://localhost:3100/loki/api/v1/query",
		Capabilities: []string{"log_query", "label_filter", "regex", "aggregation"},
		Keywords:    []string{"loki", "logs", "日志", "logql"},
		BestPractices: []*BestPractice{
			{
				Title:       "优化日志查询",
				Description: "如何优化 Loki 日志查询性能",
				Steps: []string{
					"使用标签过滤",
					"限制时间范围",
					"使用流选择器",
					"避免全量扫描",
				},
				Examples: []string{
					"使用标签：{level=\"error\"} 而不是搜索所有日志",
					"使用流选择器：{job=\"myapp\"} |=\"error\"",
				},
			},
		},
		CommonIssues: []*CommonIssue{
			{
				Title:       "日志查询慢",
				Description: "Loki 日志查询响应慢",
				Symptoms:    []string{"查询超时", "返回时间过长"},
				Cause:       "查询时间范围过大、没有使用标签过滤、正则表达式复杂",
				Solution:    "使用标签过滤、缩小时间范围、优化正则表达式",
				Prevention:  "合理设置日志标签、使用结构化日志",
			},
		},
		QueryExamples: []*QueryExample{
			{
				Title:       "查询错误日志",
				Description: "查询最近 1 小时的错误日志",
				Query:       `{level="error"} | line_format "{{.message}}"`,
				Explanation: "过滤 level 为 error 的日志",
			},
			{
				Title:       "统计错误数量",
				Description: "按服务统计错误数量",
				Query:       `count_over_time({level="error"} | unwrap count_bytes [1h]) by (service)`,
				Explanation: "按 service 分组统计错误数量",
			},
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Tempo 知识
	tempo := &DatasourceKnowledge{
		ID:          "tempo",
		Name:        "Tempo",
		Type:        "traces",
		QueryLang:   "TempoQL",
		APIEndpoint: "http://localhost:4318/api/traces",
		Capabilities: []string{"trace_query", "span_search", "trace_aggregation"},
		Keywords:    []string{"tempo", "trace", "tracing", "追踪", "trace_id"},
		BestPractices: []*BestPractice{
			{
				Title:       "使用 trace_id 关联",
				Description: "如何使用 trace_id 关联 Metrics 和 Logs",
				Steps: []string{
					"在应用中注入 trace_id",
					"在日志中输出 trace_id",
					"在指标中添加 trace_id 标签",
					"通过 trace_id 关联查询",
				},
				Examples: []string{
					"日志中包含 trace_id：{\"trace_id\":\"xxx\", \"message\":\"...\"}",
					"指标中包含 trace_id 标签：metric{trace_id=\"xxx\"}",
				},
			},
		},
		CommonIssues: []*CommonIssue{
			{
				Title:       "追踪丢失",
				Description: "Tempo 追踪数据丢失",
				Symptoms:    []string{"追踪不完整", "span 丢失"},
				Cause:       "采样率过低、存储容量不足、网络问题",
				Solution:    "调整采样率、增加存储容量、检查网络连接",
				Prevention:  "设置合理的采样率、监控追踪丢失率",
			},
		},
		QueryExamples: []*QueryExample{
			{
				Title:       "按 trace_id 查询",
				Description: "根据 trace_id 查询追踪",
				Query:       "trace_id=\"xxx-xxx-xxx\"",
				Explanation: "直接使用 trace_id 查询",
			},
			{
				Title:       "按服务名查询",
				Description: "查询特定服务的追踪",
				Query:       "service.name=\"myapp\"",
				Explanation: "按服务名过滤追踪",
			},
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 保存数据源知识
	kb.datasources[victoriaMetrics.ID] = victoriaMetrics
	kb.datasources[loki.ID] = loki
	kb.datasources[tempo.ID] = tempo

	// 关联规则
	relationRules := []*RelationRule{
		{
			ID:          "metrics-logs-trace",
			Name:        "Metrics → Logs → Trace",
			FromType:    "metrics",
			ToType:      "logs",
			JoinBy:      []string{"trace_id", "service_name"},
			Description: "通过 trace_id 或 service_name 关联 Metrics 和 Logs",
			Example:     "Metrics: metric{service=\"myapp\"} → Logs: {service=\"myapp\"} | trace_id=\"xxx\"",
		},
		{
			ID:          "logs-traces",
			Name:        "Logs → Traces",
			FromType:    "logs",
			ToType:      "traces",
			JoinBy:      []string{"trace_id"},
			Description: "通过 trace_id 关联 Logs 和 Traces",
			Example:     "Logs: {trace_id=\"xxx\"} → Traces: trace_id=\"xxx\"",
		},
		{
			ID:          "traces-metrics",
			Name:        "Traces → Metrics",
			FromType:    "traces",
			ToType:      "metrics",
			JoinBy:      []string{"service_name", "span_name"},
			Description: "通过 service_name 或 span_name 关联 Traces 和 Metrics",
			Example:     "Traces: service.name=\"myapp\" → Metrics: metric{service=\"myapp\"}",
		},
	}

	for _, rule := range relationRules {
		kb.relations[rule.FromType] = append(kb.relations[rule.FromType], rule)
	}

	// 查询模板
	queryTemplates := []*QueryTemplate{
		{
			ID:          "vm-cpu-usage",
			Name:        "VictoriaMetrics CPU 使用率",
			Scenario:    "查询 CPU 使用率",
			Datasource:  "vm",
			Query:       "rate(process_cpu_seconds_total{job=\"{{job}}\"}[5m]) * 100",
			Variables: map[string]string{
				"job": "任务名称",
			},
			Description: "查询指定任务的 CPU 使用率",
			Example:     "rate(process_cpu_seconds_total{job=\"myapp\"}[5m]) * 100",
		},
		{
			ID:          "loki-error-logs",
			Name:        "Loki 错误日志",
			Scenario:    "查询错误日志",
			Datasource:  "loki",
			Query:       `{level="error", service="{{service}}"} | line_format "{{.message}}"`,
			Variables: map[string]string{
				"service": "服务名称",
			},
			Description: "查询指定服务的错误日志",
			Example:     `{level="error", service="myapp"} | line_format "{{.message}}"`,
		},
		{
			ID:          "tempo-trace-search",
			Name:        "Tempo 追踪查询",
			Scenario:    "查询追踪",
			Datasource:  "tempo",
			Query:       `service.name="{{service}}" | duration > {{duration}}`,
			Variables: map[string]string{
				"service":  "服务名称",
				"duration": "持续时间（秒）",
			},
			Description: "查询指定服务的慢追踪",
			Example:     `service.name="myapp" | duration > 1`,
		},
	}

	for _, tmpl := range queryTemplates {
		kb.queries[tmpl.ID] = tmpl
	}

	// 保存到文件
	kb.save()

	return nil
}

// save 保存知识库
func (kb *KnowledgeBaseV2) save() error {
	kb.mu.Lock()
	defer kb.mu.Unlock()

	// 保存数据源知识
	for _, ds := range kb.datasources {
		data, err := json.MarshalIndent(ds, "", "  ")
		if err != nil {
			continue
		}
		filePath := filepath.Join(kb.datasourceDir, "datasources", ds.ID+".json")
		os.WriteFile(filePath, data, 0644)
	}

	// 保存关联规则
	for fromType, rules := range kb.relations {
		data, err := json.MarshalIndent(rules, "", "  ")
		if err != nil {
			continue
		}
		filePath := filepath.Join(kb.datasourceDir, "relations", fromType+".json")
		os.WriteFile(filePath, data, 0644)
	}

	// 保存查询模板
	for _, tmpl := range kb.queries {
		data, err := json.MarshalIndent(tmpl, "", "  ")
		if err != nil {
			continue
		}
		filePath := filepath.Join(kb.datasourceDir, "queries", tmpl.ID+".json")
		os.WriteFile(filePath, data, 0644)
	}

	return nil
}

// IdentifyDatasource 识别数据源类型
func (kb *KnowledgeBaseV2) IdentifyDatasource(query string) ([]*DatasourceKnowledge, error) {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	var matched []*DatasourceKnowledge
	queryLower := strings.ToLower(query)

	for _, ds := range kb.datasources {
		for _, keyword := range ds.Keywords {
			if strings.Contains(queryLower, strings.ToLower(keyword)) {
				matched = append(matched, ds)
				break
			}
		}
	}

	if len(matched) == 0 {
		// 默认返回所有数据源
		for _, ds := range kb.datasources {
			matched = append(matched, ds)
		}
	}

	return matched, nil
}

// GetQueryTemplate 获取查询模板
func (kb *KnowledgeBaseV2) GetQueryTemplate(templateID string) (*QueryTemplate, error) {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	tmpl, exists := kb.queries[templateID]
	if !exists {
		return nil, fmt.Errorf("query template not found: %s", templateID)
	}

	return tmpl, nil
}

// GetRelationRules 获取关联规则
func (kb *KnowledgeBaseV2) GetRelationRules(fromType string) []*RelationRule {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	return kb.relations[fromType]
}

// SearchByDatasource 按数据源搜索知识
func (kb *KnowledgeBaseV2) SearchByDatasource(datasourceID, query string) ([]*CommonIssue, []*QueryExample) {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	ds, exists := kb.datasources[datasourceID]
	if !exists {
		return nil, nil
	}

	var issues []*CommonIssue
	var examples []*QueryExample
	queryLower := strings.ToLower(query)

	for _, issue := range ds.CommonIssues {
		if strings.Contains(strings.ToLower(issue.Title), queryLower) ||
		   strings.Contains(strings.ToLower(issue.Description), queryLower) {
			issues = append(issues, issue)
		}
	}

	for _, example := range ds.QueryExamples {
		if strings.Contains(strings.ToLower(example.Title), queryLower) ||
		   strings.Contains(strings.ToLower(example.Description), queryLower) {
			examples = append(examples, example)
		}
	}

	return issues, examples
}

// GetDatasource 获取数据源知识
func (kb *KnowledgeBaseV2) GetDatasource(id string) (*DatasourceKnowledge, error) {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	ds, exists := kb.datasources[id]
	if !exists {
		return nil, fmt.Errorf("datasource not found: %s", id)
	}

	return ds, nil
}

// ListDatasources 列出所有数据源
func (kb *KnowledgeBaseV2) ListDatasources() []*DatasourceKnowledge {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	list := make([]*DatasourceKnowledge, 0, len(kb.datasources))
	for _, ds := range kb.datasources {
		list = append(list, ds)
	}

	return list
}
