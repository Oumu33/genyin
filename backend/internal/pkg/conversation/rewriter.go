package conversation

import (
	"fmt"
	"strings"
)

// QueryRewriter 查询改写器
type QueryRewriter struct {
	enableLLMRewrite bool
}

// NewQueryRewriter 创建查询改写器
func NewQueryRewriter(enableLLMRewrite bool) *QueryRewriter {
	return &QueryRewriter{
		enableLLMRewrite: enableLLMRewrite,
	}
}

// RewriteQuery 改写查询
func (qr *QueryRewriter) RewriteQuery(originalQuery string, context *ConversationContext) (string, *RewriteInfo) {
	if context == nil {
		return originalQuery, &RewriteInfo{
			OriginalQuery: originalQuery,
			RewrittenQuery: originalQuery,
			RewriteType: "none",
			Reason: "No context available",
		}
	}

	// 检查是否需要改写
	if !qr.needsRewrite(originalQuery, context) {
		return originalQuery, &RewriteInfo{
			OriginalQuery: originalQuery,
			RewrittenQuery: originalQuery,
			RewriteType: "none",
			Reason: "Query is clear and complete",
		}
	}

	// 应用改写规则
	rewrittenQuery, rewriteType, reason := qr.applyRewriteRules(originalQuery, context)

	// 如果启用了LLM改写，可以在这里调用LLM进行改写
	// if qr.enableLLMRewrite {
	//     rewrittenQuery, rewriteType, reason = qr.llmRewrite(originalQuery, context)
	// }

	return rewrittenQuery, &RewriteInfo{
		OriginalQuery: originalQuery,
		RewrittenQuery: rewrittenQuery,
		RewriteType: rewriteType,
		Reason: reason,
	}
}

// RewriteInfo 改写信息
type RewriteInfo struct {
	OriginalQuery  string `json:"original_query"`
	RewrittenQuery string `json:"rewritten_query"`
	RewriteType    string `json:"rewrite_type"` // none, entity_expansion, context_injection, query_completion, pronoun_resolution
	Reason         string `json:"reason"`
}

// needsRewrite 检查是否需要改写
func (qr *QueryRewriter) needsRewrite(query string, context *ConversationContext) bool {
	queryLower := strings.ToLower(query)

	// 检查代词
	if containsPronoun(queryLower) {
		return true
	}

	// 检查是否缺少实体
	if context.DeviceID != "" && !strings.Contains(queryLower, "device") && !strings.Contains(queryLower, context.DeviceID) {
		return true
	}

	// 检查是否缺少时间范围
	if context.TimeRange != nil && !containsTimeKeyword(queryLower) {
		return true
	}

	// 检查是否是简短查询
	if len(query) < 10 && len(context.QueryHistory) > 0 {
		return true
	}

	return false
}

// applyRewriteRules 应用改写规则
func (qr *QueryRewriter) applyRewriteRules(query string, context *ConversationContext) (string, string, string) {
	rewrittenQuery := query
	rewriteType := "none"
	reason := "No rewrite applied"

	// 规则1: 代词解析
	if containsPronoun(strings.ToLower(query)) {
		rewrittenQuery = qr.resolvePronouns(query, context)
		rewriteType = "pronoun_resolution"
		reason = "Resolved pronouns to entities from context"
	}

	// 规则2: 实体扩展
	if context.DeviceID != "" && !strings.Contains(strings.ToLower(query), "device") && !strings.Contains(query, context.DeviceID) {
		rewrittenQuery = fmt.Sprintf("%s for device %s", rewrittenQuery, context.DeviceID)
		rewriteType = "entity_expansion"
		reason = "Added device entity from context"
	}

	// 规则3: 时间范围注入
	if context.TimeRange != nil && !containsTimeKeyword(strings.ToLower(rewrittenQuery)) {
		rewrittenQuery = fmt.Sprintf("%s from %s to %s", rewrittenQuery, context.TimeRange.Start, context.TimeRange.End)
		if rewriteType == "none" {
			rewriteType = "context_injection"
			reason = "Added time range from context"
		} else {
			reason += " and time range"
		}
	}

	// 规则4: 查询补全
	if len(query) < 10 && len(context.QueryHistory) > 0 {
		lastQuery := context.QueryHistory[len(context.QueryHistory)-1]
		rewrittenQuery = fmt.Sprintf("%s %s", lastQuery, rewrittenQuery)
		if rewriteType == "none" {
			rewriteType = "query_completion"
			reason = "Completed query based on previous query"
		} else {
			reason += " and completed query"
		}
	}

	return rewrittenQuery, rewriteType, reason
}

// resolvePronouns 解析代词
func (qr *QueryRewriter) resolvePronouns(query string, context *ConversationContext) string {
	queryLower := strings.ToLower(query)
	rewrittenQuery := query

	// 解析 "它"、"它"、"its"
	if strings.Contains(queryLower, "它") || strings.Contains(queryLower, "its") {
		if context.DeviceID != "" {
			rewrittenQuery = strings.ReplaceAll(rewrittenQuery, "它", context.DeviceID)
			rewrittenQuery = strings.ReplaceAll(rewrittenQuery, "its", context.DeviceID)
		} else if len(context.QueryHistory) > 0 {
			// 从上一个查询中提取主题
			lastQuery := context.QueryHistory[len(context.QueryHistory)-1]
			topic := qr.extractTopic(lastQuery)
			if topic != "" {
				rewrittenQuery = strings.ReplaceAll(rewrittenQuery, "它", topic)
			}
		}
	}

	// 解析 "这个"、"那个"
	if strings.Contains(queryLower, "这个") || strings.Contains(queryLower, "那个") {
		if context.DeviceID != "" {
			rewrittenQuery = strings.ReplaceAll(rewrittenQuery, "这个", context.DeviceID)
			rewrittenQuery = strings.ReplaceAll(rewrittenQuery, "那个", context.DeviceID)
		}
	}

	// 解析 "它们"
	if strings.Contains(queryLower, "它们") {
		// 处理复数情况
		if context.DeviceID != "" {
			rewrittenQuery = strings.ReplaceAll(rewrittenQuery, "它们", context.DeviceID)
		}
	}

	return rewrittenQuery
}

// extractTopic 从查询中提取主题
func (qr *QueryRewriter) extractTopic(query string) string {
	// 简单的主题提取：查找第一个关键词
	words := strings.Fields(query)
	for _, word := range words {
		if len(word) > 2 && !isStopWord(strings.ToLower(word)) {
			return word
		}
	}
	return ""
}

// containsPronoun 检查是否包含代词
func containsPronoun(query string) bool {
	pronouns := []string{"它", "its", "这个", "那个", "它们", "their", "this", "that", "these", "those"}
	for _, pronoun := range pronouns {
		if strings.Contains(query, pronoun) {
			return true
		}
	}
	return false
}

// containsTimeKeyword 检查是否包含时间关键词
func containsTimeKeyword(query string) bool {
	timeKeywords := []string{"最近", "过去", "今天", "昨天", "last", "recent", "today", "yesterday", "hour", "minute", "day", "week", "month"}
	for _, keyword := range timeKeywords {
		if strings.Contains(query, keyword) {
			return true
		}
	}
	return false
}

// isStopWord 检查是否是停用词
func isStopWord(word string) bool {
	stopWords := []string{"的", "是", "在", "有", "和", "或", "the", "is", "in", "at", "on", "of", "and", "or", "to", "for", "with"}
	for _, stopWord := range stopWords {
		if word == stopWord {
			return true
		}
	}
	return false
}

// BuildContextPrompt 构建上下文提示（用于LLM改写）
func (qr *QueryRewriter) BuildContextPrompt(originalQuery string, context *ConversationContext) string {
	var sb strings.Builder

	sb.WriteString("请根据以下对话上下文，改写用户的查询，使其更加清晰和完整。\n\n")

	sb.WriteString("对话历史:\n")
	if len(context.QueryHistory) > 0 {
		for i, query := range context.QueryHistory {
			sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, query))
		}
	} else {
		sb.WriteString("(无)\n")
	}

	sb.WriteString("\n当前上下文:\n")
	if context.DeviceID != "" {
		sb.WriteString(fmt.Sprintf("- 设备: %s\n", context.DeviceID))
	}
	if context.TimeRange != nil {
		sb.WriteString(fmt.Sprintf("- 时间范围: %s 到 %s\n", context.TimeRange.Start, context.TimeRange.End))
	}
	if context.Intent != "" {
		sb.WriteString(fmt.Sprintf("- 意图: %s\n", context.Intent))
	}

	sb.WriteString(fmt.Sprintf("\n用户查询: %s\n\n", originalQuery))
	sb.WriteString("请输出改写后的查询，只输出改写后的查询，不要输出其他内容。")

	return sb.String()
}