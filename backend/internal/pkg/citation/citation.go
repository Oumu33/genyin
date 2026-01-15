package citation

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
)

// CitationManager 引用管理器
type CitationManager struct {
	citations map[string]*Citation // citation_id -> Citation
	mu        sync.RWMutex
}

// Citation 引用
type Citation struct {
	ID            string                 `json:"id"`
	KnowledgeID   string                 `json:"knowledge_id"`
	Title         string                 `json:"title"`
	Author        string                 `json:"author"`
	Source        string                 `json:"source"`        // 来源URL或文档路径
	SourceType    string                 `json:"source_type"`   // url, document, manual
	Confidence    float64                `json:"confidence"`    // 置信度
	Relevance     float64                `json:"relevance"`     // 相关性
	Excerpt       string                 `json:"excerpt"`       // 摘录
	Position      *CitationPosition      `json:"position"`      // 在原文中的位置
	Metadata      map[string]interface{} `json:"metadata"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

// CitationPosition 引用位置
type CitationPosition struct {
	StartLine int `json:"start_line"`
	EndLine   int `json:"end_line"`
	StartChar int `json:"start_char"`
	EndChar   int `json:"end_char"`
}

// CitationChain 引用链
type CitationChain struct {
	ID         string      `json:"id"`
	RootID     string      `json:"root_id"`      // 根知识ID
	Citations  []*Citation `json:"citations"`   // 引用链
	Depth      int         `json:"depth"`       // 引用深度
	CreatedAt  time.Time   `json:"created_at"`
}

// NewCitationManager 创建引用管理器
func NewCitationManager() *CitationManager {
	return &CitationManager{
		citations: make(map[string]*Citation),
	}
}

// CreateCitation 创建引用
func (cm *CitationManager) CreateCitation(knowledgeID, title, author, source, sourceType string, excerpt string) *Citation {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	id := fmt.Sprintf("cit-%s-%d", knowledgeID, time.Now().Unix())

	citation := &Citation{
		ID:         id,
		KnowledgeID: knowledgeID,
		Title:      title,
		Author:     author,
		Source:     source,
		SourceType: sourceType,
		Excerpt:    excerpt,
		Confidence: 0.9,
		Relevance:  0.8,
		Metadata:   make(map[string]interface{}),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	cm.citations[id] = citation
	return citation
}

// GetCitation 获取引用
func (cm *CitationManager) GetCitation(id string) (*Citation, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	citation, exists := cm.citations[id]
	if !exists {
		return nil, fmt.Errorf("citation not found: %s", id)
	}

	// 返回副本
	copy := *citation
	copy.Metadata = make(map[string]interface{})
	for k, v := range citation.Metadata {
		copy.Metadata[k] = v
	}

	return &copy, nil
}

// GetCitationsByKnowledge 获取知识的所有引用
func (cm *CitationManager) GetCitationsByKnowledge(knowledgeID string) []*Citation {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	citations := make([]*Citation, 0)
	for _, citation := range cm.citations {
		if citation.KnowledgeID == knowledgeID {
			// 返回副本
			copy := *citation
			copy.Metadata = make(map[string]interface{})
			for k, v := range citation.Metadata {
				copy.Metadata[k] = v
			}
			citations = append(citations, &copy)
		}
	}

	return citations
}

// UpdateCitation 更新引用
func (cm *CitationManager) UpdateCitation(citation *Citation) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if _, exists := cm.citations[citation.ID]; !exists {
		return fmt.Errorf("citation not found: %s", citation.ID)
	}

	citation.UpdatedAt = time.Now()
	cm.citations[citation.ID] = citation

	return nil
}

// DeleteCitation 删除引用
func (cm *CitationManager) DeleteCitation(id string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if _, exists := cm.citations[id]; !exists {
		return fmt.Errorf("citation not found: %s", id)
	}

	delete(cm.citations, id)
	return nil
}

// SetPosition 设置引用位置
func (cm *CitationManager) SetPosition(id string, position *CitationPosition) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	citation, exists := cm.citations[id]
	if !exists {
		return fmt.Errorf("citation not found: %s", id)
	}

	citation.Position = position
	citation.UpdatedAt = time.Now()

	return nil
}

// SetConfidence 设置置信度
func (cm *CitationManager) SetConfidence(id string, confidence float64) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	citation, exists := cm.citations[id]
	if !exists {
		return fmt.Errorf("citation not found: %s", id)
	}

	citation.Confidence = confidence
	citation.UpdatedAt = time.Now()

	return nil
}

// SetRelevance 设置相关性
func (cm *CitationManager) SetRelevance(id string, relevance float64) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	citation, exists := cm.citations[id]
	if !exists {
		return fmt.Errorf("citation not found: %s", id)
	}

	citation.Relevance = relevance
	citation.UpdatedAt = time.Now()

	return nil
}

// BuildCitationChain 构建引用链
func (cm *CitationManager) BuildCitationChain(rootKnowledgeID string) *CitationChain {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	chainID := fmt.Sprintf("chain-%s-%d", rootKnowledgeID, time.Now().Unix())

	// 获取所有引用
	citations := cm.GetCitationsByKnowledge(rootKnowledgeID)

	chain := &CitationChain{
		ID:        chainID,
		RootID:    rootKnowledgeID,
		Citations: citations,
		Depth:     len(citations),
		CreatedAt: time.Now(),
	}

	return chain
}

// GetCitationStats 获取引用统计信息
func (cm *CitationManager) GetCitationStats() map[string]interface{} {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	totalCitations := len(cm.citations)
	sourceTypeCount := make(map[string]int)
	avgConfidence := 0.0
	avgRelevance := 0.0

	for _, citation := range cm.citations {
		sourceTypeCount[citation.SourceType]++
		avgConfidence += citation.Confidence
		avgRelevance += citation.Relevance
	}

	if totalCitations > 0 {
		avgConfidence /= float64(totalCitations)
		avgRelevance /= float64(totalCitations)
	}

	return map[string]interface{}{
		"total_citations":    totalCitations,
		"source_type_count":  sourceTypeCount,
		"avg_confidence":     avgConfidence,
		"avg_relevance":      avgRelevance,
	}
}

// ExportCitations 导出引用
func (cm *CitationManager) ExportCitations(knowledgeID string) ([]byte, error) {
	citations := cm.GetCitationsByKnowledge(knowledgeID)
	return json.MarshalIndent(citations, "", "  ")
}

// ImportCitations 导入引用
func (cm *CitationManager) ImportCitations(data []byte) error {
	var citations []*Citation
	if err := json.Unmarshal(data, &citations); err != nil {
		return err
	}

	cm.mu.Lock()
	defer cm.mu.Unlock()

	for _, citation := range citations {
		cm.citations[citation.ID] = citation
	}

	return nil
}

// Cleanup 清理无效的引用
func (cm *CitationManager) Cleanup(validKnowledgeIDs []string) int {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	validSet := make(map[string]bool)
	for _, id := range validKnowledgeIDs {
		validSet[id] = true
	}

	deleted := 0
	for _, citation := range cm.citations {
		if !validSet[citation.KnowledgeID] {
			delete(cm.citations, citation.ID)
			deleted++
		}
	}

	return deleted
}

// SearchCitations 搜索引用
func (cm *CitationManager) SearchCitations(query string) []*Citation {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	results := make([]*Citation, 0)
	queryLower := strings.ToLower(query)

	for _, citation := range cm.citations {
		if strings.Contains(strings.ToLower(citation.Title), queryLower) ||
		   strings.Contains(strings.ToLower(citation.Excerpt), queryLower) ||
		   strings.Contains(strings.ToLower(citation.Source), queryLower) {
			// 返回副本
			copy := *citation
			copy.Metadata = make(map[string]interface{})
			for k, v := range citation.Metadata {
				copy.Metadata[k] = v
			}
			results = append(results, &copy)
		}
	}

	return results
}

// ValidateCitation 验证引用
func (cm *CitationManager) ValidateCitation(id string) (bool, error) {
	citation, err := cm.GetCitation(id)
	if err != nil {
		return false, err
	}

	// 检查必填字段
	if citation.KnowledgeID == "" {
		return false, fmt.Errorf("knowledge ID is required")
	}
	if citation.Title == "" {
		return false, fmt.Errorf("title is required")
	}
	if citation.Source == "" {
		return false, fmt.Errorf("source is required")
	}

	// 检查置信度和相关性范围
	if citation.Confidence < 0 || citation.Confidence > 1 {
		return false, fmt.Errorf("confidence must be between 0 and 1")
	}
	if citation.Relevance < 0 || citation.Relevance > 1 {
		return false, fmt.Errorf("relevance must be between 0 and 1")
	}

	return true, nil
}

// GetCitationChain 获取引用链
func (cm *CitationManager) GetCitationChain(rootKnowledgeID string) *CitationChain {
	return cm.BuildCitationChain(rootKnowledgeID)
}

// FormatCitation 格式化引用
func (cm *CitationManager) FormatCitation(id string, format string) (string, error) {
	citation, err := cm.GetCitation(id)
	if err != nil {
		return "", err
	}

	switch format {
	case "plain":
		return fmt.Sprintf("%s. %s. %s", citation.Author, citation.Title, citation.Source), nil
	case "markdown":
		return fmt.Sprintf("[%s](%s) - %s", citation.Title, citation.Source, citation.Author), nil
	case "html":
		return fmt.Sprintf(`<a href="%s">%s</a> - %s`, citation.Source, citation.Title, citation.Author), nil
	case "bibtex":
		return fmt.Sprintf(`@misc{%s,
  title={%s},
  author={%s},
  url={%s},
  year={%d}
}`, citation.ID, citation.Title, citation.Author, citation.Source, citation.CreatedAt.Year()), nil
	default:
		return fmt.Sprintf("%s. %s. %s", citation.Author, citation.Title, citation.Source), nil
	}
}

// GetCitationPath 获取引用路径
func (cm *CitationManager) GetCitationPath(id string) []string {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	path := make([]string, 0)
	citation, exists := cm.citations[id]
	if !exists {
		return path
	}

	path = append(path, citation.ID)

	// 这里可以扩展为查找引用链
	// 目前只返回当前引用ID

	return path
}