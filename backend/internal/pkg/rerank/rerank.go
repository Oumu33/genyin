package rerank

import (
	"fmt"
	"sort"
	"strings"

	"github.com/genyin/genyin/internal/pkg/llm"
	"go.uber.org/zap"
)

// RerankResult 重排序结果
type RerankResult struct {
	ID       string  `json:"id"`
	Score    float64 `json:"score"`    // 重排序后的分数
	Reason   string  `json:"reason"`   // 排序原因
	Original float64 `json:"original"` // 原始分数
}

// RerankStrategy 重排序策略
type RerankStrategy string

const (
	RerankByLLM      RerankStrategy = "llm"       // 使用LLM重排序
	RerankByRule     RerankStrategy = "rule"      // 使用规则重排序
	RerankByHybrid   RerankStrategy = "hybrid"    // 混合策略
	RerankByRecency  RerankStrategy = "recency"   // 按时间排序
	RerankByPopularity RerankStrategy = "popularity" // 按热度排序
)

// Reranker 重排序器接口
type Reranker interface {
	Rerank(query string, candidates []RerankCandidate) ([]*RerankResult, error)
}

// RerankCandidate 重排序候选
type RerankCandidate struct {
	ID       string  `json:"id"`
	Content  string  `json:"content"`
	Score    float64 `json:"score"`
	Metadata map[string]interface{} `json:"metadata"`
}

// LLMReranker LLM重排序器
type LLMReranker struct {
	llmClient *llm.LLMClient
	topK      int
}

func NewLLMReranker(llmClient *llm.LLMClient, topK int) *LLMReranker {
	return &LLMReranker{
		llmClient: llmClient,
		topK:      topK,
	}
}

func (r *LLMReranker) Rerank(query string, candidates []RerankCandidate) ([]*RerankResult, error) {
	if r.llmClient == nil {
		return r.fallbackRerank(query, candidates), nil
	}

	// 构建重排序提示
	prompt := r.buildRerankPrompt(query, candidates)

	// 调用LLM
	messages := []llm.ChatMessage{
		{
			Role:    "system",
			Content: "你是一个专业的信息检索专家。请根据查询的相关性对候选结果进行重新排序，并给出相关性分数（0-1之间的浮点数）。",
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}

	response, err := r.llmClient.Chat(messages)
	if err != nil {
		zap.L().Warn("LLM rerank failed, using fallback", zap.Error(err))
		return r.fallbackRerank(query, candidates), nil
	}

	// 解析LLM响应
	return r.parseLLMResponse(response, candidates)
}

// buildRerankPrompt 构建重排序提示
func (r *LLMReranker) buildRerankPrompt(query string, candidates []RerankCandidate) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("查询: %s\n\n", query))
	sb.WriteString("请根据查询的相关性对以下候选结果进行重新排序，并给出相关性分数（0-1之间的浮点数）。\n\n")
	sb.WriteString("候选结果:\n")

	for i, candidate := range candidates {
		sb.WriteString(fmt.Sprintf("%d. ID: %s\n", i+1, candidate.ID))
		sb.WriteString(fmt.Sprintf("   内容: %s\n", truncateText(candidate.Content, 200)))
		sb.WriteString(fmt.Sprintf("   原始分数: %.3f\n\n", candidate.Score))
	}

	sb.WriteString("\n请按以下格式输出结果（每行一个）:\n")
	sb.WriteString("ID,分数,原因\n")
	sb.WriteString("示例:\n")
	sb.WriteString("kb-001,0.95,完全匹配查询关键词\n")
	sb.WriteString("kb-002,0.80,部分相关\n")

	return sb.String()
}

// parseLLMResponse 解析LLM响应
func (r *LLMReranker) parseLLMResponse(response string, candidates []RerankCandidate) ([]*RerankResult, error) {
	results := make([]*RerankResult, 0)

	// 解析响应行
	lines := strings.Split(response, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "ID") {
			continue
		}

		// 解析格式: ID,分数,原因
		parts := strings.SplitN(line, ",", 3)
		if len(parts) < 2 {
			continue
		}

		id := strings.TrimSpace(parts[0])
		var score float64
		var reason string

		// 尝试解析分数
		if _, err := fmt.Sscanf(parts[1], "%f", &score); err != nil {
			continue
		}

		if len(parts) >= 3 {
			reason = strings.TrimSpace(parts[2])
		}

		// 查找原始分数
		var originalScore float64
		for _, candidate := range candidates {
			if candidate.ID == id {
				originalScore = candidate.Score
				break
			}
		}

		results = append(results, &RerankResult{
			ID:       id,
			Score:    score,
			Reason:   reason,
			Original: originalScore,
		})
	}

	// 按分数排序
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	// 返回topK结果
	if r.topK > 0 && len(results) > r.topK {
		results = results[:r.topK]
	}

	return results, nil
}

// fallbackRerank 降级重排序（使用规则）
func (r *LLMReranker) fallbackRerank(query string, candidates []RerankCandidate) []*RerankResult {
	ruleReranker := NewRuleReranker()
	return ruleReranker.Rerank(query, candidates)
}

// RuleReranker 规则重排序器
type RuleReranker struct{}

func NewRuleReranker() *RuleReranker {
	return &RuleReranker{}
}

func (r *RuleReranker) Rerank(query string, candidates []RerankCandidate) ([]*RerankResult, error) {
	results := make([]*RerankResult, len(candidates))
	queryLower := strings.ToLower(query)

	for i, candidate := range candidates {
		score := candidate.Score
		contentLower := strings.ToLower(candidate.Content)

		// 规则1: 完全匹配查询
		if contentLower == queryLower {
			score += 0.3
		}

		// 规则2: 包含完整查询
		if strings.Contains(contentLower, queryLower) {
			score += 0.2
		}

		// 规则3: 查询词在开头
		if strings.HasPrefix(contentLower, queryLower) {
			score += 0.15
		}

		// 规则4: 关键词匹配数量
		queryWords := strings.Fields(queryLower)
		matchCount := 0
		for _, word := range queryWords {
			if strings.Contains(contentLower, word) {
				matchCount++
			}
		}
		score += float64(matchCount) * 0.05

		// 规则5: 内容长度适中（不要太短也不要太长）
		contentLen := len(candidate.Content)
		if contentLen >= 50 && contentLen <= 500 {
			score += 0.1
		}

		// 确保分数在0-1之间
		if score > 1.0 {
			score = 1.0
		}

		results[i] = &RerankResult{
			ID:       candidate.ID,
			Score:    score,
			Reason:   "规则重排序",
			Original: candidate.Score,
		}
	}

	// 按分数排序
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results, nil
}

// HybridReranker 混合重排序器
type HybridReranker struct {
	llmReranker  *LLMReranker
	ruleReranker *RuleReranker
	llmWeight    float64
	ruleWeight   float64
}

func NewHybridReranker(llmClient *llm.LLMClient, topK int, llmWeight, ruleWeight float64) *HybridReranker {
	return &HybridReranker{
		llmReranker:  NewLLMReranker(llmClient, topK),
		ruleReranker: NewRuleReranker(),
		llmWeight:    llmWeight,
		ruleWeight:   ruleWeight,
	}
}

func (r *HybridReranker) Rerank(query string, candidates []RerankCandidate) ([]*RerankResult, error) {
	// 获取LLM重排序结果
	llmResults, err := r.llmReranker.Rerank(query, candidates)
	if err != nil {
		zap.L().Warn("LLM rerank failed, using rule only", zap.Error(err))
		return r.ruleReranker.Rerank(query, candidates)
	}

	// 获取规则重排序结果
	ruleResults := r.ruleReranker.Rerank(query, candidates)

	// 合并结果
	merged := make(map[string]*RerankResult)

	// 添加LLM结果
	for _, result := range llmResults {
		merged[result.ID] = &RerankResult{
			ID:       result.ID,
			Score:    result.Score * r.llmWeight,
			Reason:   result.Reason,
			Original: result.Original,
		}
	}

	// 添加规则结果
	for _, result := range ruleResults {
		if existing, ok := merged[result.ID]; ok {
			existing.Score += result.Score * r.ruleWeight
			existing.Reason += " + " + result.Reason
		} else {
			merged[result.ID] = &RerankResult{
				ID:       result.ID,
				Score:    result.Score * r.ruleWeight,
				Reason:   result.Reason,
				Original: result.Original,
			}
		}
	}

	// 转换为列表
	results := make([]*RerankResult, 0, len(merged))
	for _, result := range merged {
		results = append(results, result)
	}

	// 按分数排序
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results, nil
}

// RecencyReranker 按时间重排序器
type RecencyReranker struct{}

func NewRecencyReranker() *RecencyReranker {
	return &RecencyReranker{}
}

func (r *RecencyReranker) Rerank(query string, candidates []RerankCandidate) ([]*RerankResult, error) {
	results := make([]*RerankResult, len(candidates))

	for i, candidate := range candidates {
		// 获取时间戳
		updatedAt, ok := candidate.Metadata["updated_at"].(float64)
		if !ok {
			updatedAt = 0
		}

		// 基于时间调整分数（越新分数越高）
		timeScore := candidate.Score
		if updatedAt > 0 {
			// 简单的时间加权：最近的内容加分
			timeScore += 0.1
		}

		results[i] = &RerankResult{
			ID:       candidate.ID,
			Score:    timeScore,
			Reason:   "时间排序",
			Original: candidate.Score,
		}
	}

	// 按分数排序
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results, nil
}

// PopularityReranker 按热度重排序器
type PopularityReranker struct{}

func NewPopularityReranker() *PopularityReranker {
	return &PopularityReranker{}
}

func (r *PopularityReranker) Rerank(query string, candidates []RerankCandidate) ([]*RerankResult, error) {
	results := make([]*RerankResult, len(candidates))

	for i, candidate := range candidates {
		// 获取热度指标
		viewCount, _ := candidate.Metadata["view_count"].(float64)
		likeCount, _ := candidate.Metadata["like_count"].(float64)
		shareCount, _ := candidate.Metadata["share_count"].(float64)

		// 计算热度分数
		popularityScore := (viewCount*0.5 + likeCount*0.3 + shareCount*0.2) / 100.0

		// 结合原始分数
		finalScore := candidate.Score*0.7 + popularityScore*0.3

		results[i] = &RerankResult{
			ID:       candidate.ID,
			Score:    finalScore,
			Reason:   "热度排序",
			Original: candidate.Score,
		}
	}

	// 按分数排序
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results, nil
}

// RerankManager 重排序管理器
type RerankManager struct {
	rerankers map[RerankStrategy]Reranker
}

func NewRerankManager(llmClient *llm.LLMClient) *RerankManager {
	return &RerankManager{
		rerankers: map[RerankStrategy]Reranker{
			RerankByLLM:       NewLLMReranker(llmClient, 10),
			RerankByRule:      NewRuleReranker(),
			RerankByHybrid:    NewHybridReranker(llmClient, 10, 0.7, 0.3),
			RerankByRecency:   NewRecencyReranker(),
			RerankByPopularity: NewPopularityReranker(),
		},
	}
}

// Rerank 使用指定策略重排序
func (rm *RerankManager) Rerank(strategy RerankStrategy, query string, candidates []RerankCandidate) ([]*RerankResult, error) {
	reranker, exists := rm.rerankers[strategy]
	if !exists {
		return nil, fmt.Errorf("unknown rerank strategy: %s", strategy)
	}

	return reranker.Rerank(query, candidates)
}

// GetSupportedStrategies 获取支持的重排序策略
func (rm *RerankManager) GetSupportedStrategies() []RerankStrategy {
	strategies := make([]RerankStrategy, 0, len(rm.rerankers))
	for strategy := range rm.rerankers {
		strategies = append(strategies, strategy)
	}
	return strategies
}

// truncateText 截断文本
func truncateText(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen] + "..."
}
