package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/genyin/genyin/internal/pkg/embedding"
	"github.com/genyin/genyin/internal/pkg/vectorstore"
	"go.uber.org/zap"
)

// KnowledgeBase 知识库服务
type KnowledgeBase struct {
	knowledgeDir string
	knowledge    map[string]*KnowledgeItem
	mu           sync.RWMutex
	embeddingClient *embedding.EmbeddingClient
	vectorStore     vectorstore.VectorStoreInterface
	enableSemantic  bool
	rerankManager   Reranker
	permissionMgr   *permission.PermissionManager
	searchMonitor   *monitor.SearchMonitor
	citationMgr     *citation.CitationManager
	searchCache     *cache.SearchCache
	perfMonitor     *cache.PerformanceMonitor
	cacheEnabled    bool
}

// Reranker 重排序器接口
type Reranker interface {
	Rerank(query string, candidates []RerankCandidate) ([]*RerankResult, error)
}

// RerankCandidate 重排序候选
type RerankCandidate struct {
	ID       string                 `json:"id"`
	Content  string                 `json:"content"`
	Score    float64                `json:"score"`
	Metadata map[string]interface{} `json:"metadata"`
}

// RerankResult 重排序结果
type RerankResult struct {
	ID       string  `json:"id"`
	Score    float64 `json:"score"`    // 重排序后的分数
	Reason   string  `json:"reason"`   // 排序原因
	Original float64 `json:"original"` // 原始分数
}

// KnowledgeItem 知识条目
type KnowledgeItem struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Category    string            `json:"category"`    // 故障类型：cpu、memory、network、database、application
	Keywords    []string          `json:"keywords"`     // 检索关键词
	Problem     string            `json:"problem"`      // 问题描述
	Symptoms    []string          `json:"symptoms"`     // 症状列表
	Cause       string            `json:"cause"`        // 根因分析
	Solution    string            `json:"solution"`     // 解决方案
	Prevention  string            `json:"prevention"`   // 预防措施
	References  []string          `json:"references"`   // 参考链接
	Priority    int               `json:"priority"`     // 优先级：1-10
	Confidence  float64           `json:"confidence"`   // 置信度
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Metadata    map[string]string `json:"metadata"`     // 额外元数据
}

// KnowledgeMatch 知识匹配结果
type KnowledgeMatch struct {
	Item       *KnowledgeItem `json:"item"`
	Score      float64        `json:"score"`       // 匹配分数
	MatchedKeywords []string  `json:"matched_keywords"`
}

// NewKnowledgeBase 创建知识库服务
func NewKnowledgeBase(knowledgeDir string, embeddingClient *embedding.EmbeddingClient, rerankManager Reranker, vectorStoreCfg *vectorstore.VectorStoreConfig) (*KnowledgeBase, error) {
	kb := &KnowledgeBase{
		knowledgeDir:    knowledgeDir,
		knowledge:       make(map[string]*KnowledgeItem),
		embeddingClient: embeddingClient,
		enableSemantic:  embeddingClient != nil,
		rerankManager:   rerankManager,
		permissionMgr:   permission.NewPermissionManager(),
		searchMonitor:   monitor.NewSearchMonitor(),
		citationMgr:     citation.NewCitationManager(),
		searchCache:     cache.NewSearchCache(1000),
		perfMonitor:     cache.NewPerformanceMonitor(),
		cacheEnabled:    true,
	}

	// 确保知识库目录存在
	if err := os.MkdirAll(knowledgeDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create knowledge directory: %w", err)
	}

	// 初始化向量存储
	if kb.enableSemantic && vectorStoreCfg != nil {
		vectorStore, err := vectorstore.NewVectorStore(vectorStoreCfg)
		if err != nil {
			zap.L().Warn("Failed to initialize vector store", zap.Error(err))
			kb.enableSemantic = false
		} else {
			kb.vectorStore = vectorStore
			zap.L().Info("Vector store initialized", zap.String("type", vectorStoreCfg.Type), zap.Int("vectors", kb.vectorStore.Size()))
		}
	}

	// 加载知识库
	if err := kb.load(); err != nil {
		zap.L().Warn("Failed to load knowledge base", zap.Error(err))
	}

	// 如果知识库为空，初始化默认知识
	if len(kb.knowledge) == 0 {
		if err := kb.initDefaultKnowledge(); err != nil {
			zap.L().Error("Failed to initialize default knowledge", zap.Error(err))
		}
	}

	// 重建向量索引
	if kb.enableSemantic && kb.vectorStore.Size() == 0 {
		if err := kb.rebuildVectorIndex(); err != nil {
			zap.L().Warn("Failed to rebuild vector index", zap.Error(err))
		}
	}

	return kb, nil
}

// load 加载知识库
func (kb *KnowledgeBase) load() error {
	files, err := filepath.Glob(filepath.Join(kb.knowledgeDir, "*.json"))
	if err != nil {
		return err
	}

	kb.mu.Lock()
	defer kb.mu.Unlock()

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			zap.L().Error("Failed to read knowledge file", zap.String("file", file), zap.Error(err))
			continue
		}

		var item KnowledgeItem
		if err := json.Unmarshal(data, &item); err != nil {
			zap.L().Error("Failed to unmarshal knowledge item", zap.String("file", file), zap.Error(err))
			continue
		}

		kb.knowledge[item.ID] = &item
	}

	zap.L().Info("Knowledge base loaded", zap.Int("items", len(kb.knowledge)))
	return nil
}

// initDefaultKnowledge 初始化默认知识
func (kb *KnowledgeBase) initDefaultKnowledge() error {
	defaultKnowledge := []*KnowledgeItem{
		{
			ID:         "kb-001",
			Title:      "CPU 使用率过高",
			Category:   "cpu",
			Keywords:   []string{"cpu", "high", "usage", "load", "占用", "过高"},
			Problem:    "CPU 使用率持续过高，导致系统响应缓慢",
			Symptoms:   []string{"系统响应缓慢", "进程延迟增加", "load average 过高"},
			Cause:      "可能是由于计算密集型任务、死循环、资源竞争或系统负载过高导致",
			Solution:   "1. 使用 top/htop 查看进程 CPU 占用\n2. 找到高 CPU 占用的进程\n3. 检查进程是否有异常行为\n4. 考虑优化代码或增加资源\n5. 设置 CPU 使用率告警阈值",
			Prevention: "1. 定期监控 CPU 使用率\n2. 设置合理的告警阈值\n3. 优化代码性能\n4. 使用负载均衡分散压力",
			Priority:   8,
			Confidence: 0.9,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		},
		{
			ID:         "kb-002",
			Title:      "内存泄漏",
			Category:   "memory",
			Keywords:   []string{"memory", "leak", "内存", "泄漏", "oom", "out of memory"},
			Problem:    "应用程序内存使用持续增长，最终导致 OOM",
			Symptoms:   []string{"内存使用持续增长", "进程被 OOM Killer 杀死", "系统变慢"},
			Cause:      "可能是由于内存未释放、缓存未清理、对象生命周期管理不当或第三方库问题导致",
			Solution:   "1. 使用 pmap/valgrind 分析内存使用\n2. 检查代码中的内存分配\n3. 使用内存分析工具（如 pprof）\n4. 修复内存泄漏点\n5. 增加内存或优化代码",
			Prevention: "1. 使用智能指针或垃圾回收\n2. 定期重启服务\n3. 监控内存使用趋势\n4. 设置内存告警",
			Priority:   9,
			Confidence: 0.95,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		},
		{
			ID:         "kb-003",
			Title:      "网络连接超时",
			Category:   "network",
			Keywords:   []string{"network", "timeout", "connection", "连接", "超时", "网络"},
			Problem:    "网络连接超时或失败",
			Symptoms:   []string{"连接超时", "请求失败", "网络延迟高"},
			Cause:      "可能是由于网络拥塞、防火墙限制、DNS 解析失败或服务端负载过高导致",
			Solution:   "1. 使用 ping/traceroute 检查网络连通性\n2. 检查防火墙规则\n3. 检查 DNS 解析\n4. 检查服务端状态\n5. 增加连接超时时间",
			Prevention: "1. 使用连接池\n2. 设置合理的超时时间\n3. 实现重试机制\n4. 监控网络延迟",
			Priority:   7,
			Confidence: 0.85,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		},
		{
			ID:         "kb-004",
			Title:      "数据库连接池耗尽",
			Category:   "database",
			Keywords:   []string{"database", "pool", "exhausted", "连接池", "耗尽", "db"},
			Problem:    "数据库连接池耗尽，无法创建新连接",
			Symptoms:   []string{"连接超时", "应用报错", "数据库响应慢"},
			Cause:      "可能是由于连接未释放、连接泄漏、连接数配置过小或数据库性能问题导致",
			Solution:   "1. 检查连接池配置\n2. 确保连接正确释放\n3. 增加连接池大小\n4. 优化 SQL 查询\n5. 检查数据库性能",
			Prevention: "1. 使用连接池管理\n2. 设置合理的超时时间\n3. 监控连接使用情况\n4. 定期检查慢查询",
			Priority:   8,
			Confidence: 0.9,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		},
		{
			ID:         "kb-005",
			Title:      "磁盘空间不足",
			Category:   "storage",
			Keywords:   []string{"disk", "space", "full", "磁盘", "空间", "不足"},
			Problem:    "磁盘空间不足，导致写入失败",
			Symptoms:   []string{"写入失败", "系统告警", "服务异常"},
			Cause:      "可能是由于日志文件过大、临时文件未清理、数据增长过快或磁盘分区不合理导致",
			Solution:   "1. 查看磁盘使用情况（df -h）\n2. 清理无用文件\n3. 压缩归档旧日志\n4. 扩容磁盘\n5. 设置磁盘空间告警",
			Prevention: "1. 定期清理日志\n2. 设置日志轮转\n3. 监控磁盘使用率\n4. 合理规划存储",
			Priority:   6,
			Confidence: 0.85,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		},
	}

	for _, item := range defaultKnowledge {
		if err := kb.Add(item); err != nil {
			return fmt.Errorf("failed to add default knowledge %s: %w", item.ID, err)
		}
	}

	zap.L().Info("Default knowledge initialized", zap.Int("items", len(defaultKnowledge)))
	return nil
}

// Add 添加知识条目
func (kb *KnowledgeBase) Add(item *KnowledgeItem, owner string) error {
	if item.ID == "" {
		return fmt.Errorf("knowledge item ID cannot be empty")
	}

	item.CreatedAt = time.Now()
	item.UpdatedAt = time.Now()

	// 创建ACL
	kb.permissionMgr.CreateACL(item.ID, owner)

	kb.mu.Lock()
	defer kb.mu.Unlock()

	// 保存到文件
	filePath := filepath.Join(kb.knowledgeDir, item.ID+".json")
	data, err := json.MarshalIndent(item, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal knowledge item: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write knowledge file: %w", err)
	}

	kb.knowledge[item.ID] = item

	// 如果启用了语义检索，生成并存储向量
	if kb.enableSemantic && kb.embeddingClient != nil && kb.vectorStore != nil {
		// 组合文本：标题 + 问题描述 + 症状
		text := fmt.Sprintf("%s\n%s\n%s", item.Title, item.Problem, strings.Join(item.Symptoms, "\n"))
		vector, err := kb.embeddingClient.Embed(text)
		if err != nil {
			zap.L().Warn("Failed to generate embedding for new knowledge item",
				zap.String("id", item.ID),
				zap.Error(err))
		} else {
			if err := kb.vectorStore.Add(item.ID, text, vector); err != nil {
				zap.L().Warn("Failed to add vector for new knowledge item",
					zap.String("id", item.ID),
					zap.Error(err))
			}
		}
	}

	return nil
}

// Get 获取知识条目
func (kb *KnowledgeBase) Get(id string) (*KnowledgeItem, error) {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	item, exists := kb.knowledge[id]
	if !exists {
		return nil, fmt.Errorf("knowledge item not found: %s", id)
	}

	return item, nil
}

// Update 更新知识条目
func (kb *KnowledgeBase) Update(item *KnowledgeItem) error {
	if item.ID == "" {
		return fmt.Errorf("knowledge item ID cannot be empty")
	}

	item.UpdatedAt = time.Now()

	kb.mu.Lock()
	defer kb.mu.Unlock()

	if _, exists := kb.knowledge[item.ID]; !exists {
		return fmt.Errorf("knowledge item not found: %s", item.ID)
	}

	// 保存到文件
	filePath := filepath.Join(kb.knowledgeDir, item.ID+".json")
	data, err := json.MarshalIndent(item, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal knowledge item: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write knowledge file: %w", err)
	}

	kb.knowledge[item.ID] = item

	// 如果启用了语义检索，更新向量
	if kb.enableSemantic && kb.embeddingClient != nil && kb.vectorStore != nil {
		// 组合文本：标题 + 问题描述 + 症状
		text := fmt.Sprintf("%s\n%s\n%s", item.Title, item.Problem, strings.Join(item.Symptoms, "\n"))
		vector, err := kb.embeddingClient.Embed(text)
		if err != nil {
			zap.L().Warn("Failed to generate embedding for updated knowledge item",
				zap.String("id", item.ID),
				zap.Error(err))
		} else {
			if err := kb.vectorStore.Add(item.ID, text, vector); err != nil {
				zap.L().Warn("Failed to update vector for knowledge item",
					zap.String("id", item.ID),
					zap.Error(err))
			}
		}
	}

	return nil
}

// Delete 删除知识条目
func (kb *KnowledgeBase) Delete(id string) error {
	kb.mu.Lock()
	defer kb.mu.Unlock()

	if _, exists := kb.knowledge[id]; !exists {
		return fmt.Errorf("knowledge item not found: %s", id)
	}

	// 删除文件
	filePath := filepath.Join(kb.knowledgeDir, id+".json")
	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("failed to delete knowledge file: %w", err)
	}

	delete(kb.knowledge, id)

	// 如果启用了语义检索，删除向量
	if kb.enableSemantic && kb.vectorStore != nil {
		if err := kb.vectorStore.Delete(id); err != nil {
			zap.L().Warn("Failed to delete vector for knowledge item",
				zap.String("id", id),
				zap.Error(err))
		}
	}

	return nil
}

// List 列出所有知识条目
func (kb *KnowledgeBase) List(category string) []*KnowledgeItem {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	items := make([]*KnowledgeItem, 0)
	for _, item := range kb.knowledge {
		if category == "" || item.Category == category {
			items = append(items, item)
		}
	}

	return items
}

// Search 搜索知识条目
func (kb *KnowledgeBase) Search(query string, limit int) []*KnowledgeMatch {
	startTime := time.Now()

	// 检查缓存
	if kb.cacheEnabled {
		if cached, exists := kb.searchCache.Get(query); exists {
			zap.L().Debug("Search cache hit", zap.String("query", query))
			return cached.Results.([]*KnowledgeMatch)
		}
	}

	kb.mu.RLock()
	defer kb.mu.RUnlock()

	matches := make([]*KnowledgeMatch, 0)
	queryLower := strings.ToLower(query)

	for _, item := range kb.knowledge {
		score := 0.0
		matchedKeywords := make([]string, 0)

		// 匹配标题
		if strings.Contains(strings.ToLower(item.Title), queryLower) {
			score += 0.5
		}

		// 匹配关键词
		for _, keyword := range item.Keywords {
			if strings.Contains(strings.ToLower(keyword), queryLower) {
				score += 0.3
				matchedKeywords = append(matchedKeywords, keyword)
			}
		}

		// 匹配问题描述
		if strings.Contains(strings.ToLower(item.Problem), queryLower) {
			score += 0.2
		}

		// 匹配症状
		for _, symptom := range item.Symptoms {
			if strings.Contains(strings.ToLower(symptom), queryLower) {
				score += 0.15
			}
		}

		if score > 0 {
			matches = append(matches, &KnowledgeMatch{
				Item:            item,
				Score:           score,
				MatchedKeywords: matchedKeywords,
			})
		}
	}

	// 按分数排序
	for i := 0; i < len(matches); i++ {
		for j := i + 1; j < len(matches); j++ {
			if matches[i].Score < matches[j].Score {
				matches[i], matches[j] = matches[j], matches[i]
			}
		}
	}

	// 限制结果数量
	if limit > 0 && len(matches) > limit {
		matches = matches[:limit]
	}

	// 记录性能指标
	duration := time.Since(startTime)
	kb.perfMonitor.Record("search", duration, nil)

	// 记录检索事件
	responseTime := duration.Milliseconds()
	event := &monitor.SearchEvent{
		Query:        query,
		Success:      len(matches) > 0,
		ResultCount:  len(matches),
		ResponseTime: float64(responseTime),
		Timestamp:    time.Now(),
		Metadata:     map[string]interface{}{"search_type": "keyword"},
	}
	kb.searchMonitor.RecordSearch(event)

	// 缓存结果
	if kb.cacheEnabled && len(matches) > 0 {
		kb.searchCache.Set(query, matches, len(matches), 5*time.Minute)
	}

	return matches
}

// RetrieveByCategory 按类别检索知识
func (kb *KnowledgeBase) RetrieveByCategory(category string) []*KnowledgeItem {
	return kb.List(category)
}

// RetrieveByKeywords 按关键词检索知识
func (kb *KnowledgeBase) RetrieveByKeywords(keywords []string, limit int) []*KnowledgeMatch {
	query := strings.Join(keywords, " ")
	return kb.Search(query, limit)
}

// GetCategories 获取所有类别
func (kb *KnowledgeBase) GetCategories() []string {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	categories := make(map[string]bool)
	for _, item := range kb.knowledge {
		if item.Category != "" {
			categories[item.Category] = true
		}
	}

	result := make([]string, 0, len(categories))
	for category := range categories {
		result = append(result, category)
	}

	return result
}

// Stats 获取知识库统计信息
func (kb *KnowledgeBase) Stats() map[string]interface{} {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	stats := map[string]interface{}{
		"total_items":    len(kb.knowledge),
		"categories":     kb.GetCategories(),
		"semantic_search": kb.enableSemantic,
	}

	if kb.vectorStore != nil {
		stats["vector_count"] = kb.vectorStore.Size()
	}

	return stats
}

// rebuildVectorIndex 重建向量索引
func (kb *KnowledgeBase) rebuildVectorIndex() error {
	if !kb.enableSemantic || kb.embeddingClient == nil || kb.vectorStore == nil {
		return fmt.Errorf("semantic search not enabled")
	}

	kb.mu.RLock()
	items := make([]*KnowledgeItem, 0, len(kb.knowledge))
	for _, item := range kb.knowledge {
		items = append(items, item)
	}
	kb.mu.RUnlock()

	if len(items) == 0 {
		return nil
	}

	// 批量生成embedding
	texts := make([]string, len(items))
	itemIDs := make([]string, len(items))
	for i, item := range items {
		// 组合文本：标题 + 问题描述 + 症状
		text := fmt.Sprintf("%s\n%s\n%s", item.Title, item.Problem, strings.Join(item.Symptoms, "\n"))
		texts[i] = text
		itemIDs[i] = item.ID
	}

	// 批量生成embedding
	results, err := kb.embeddingClient.EmbedBatch(texts)
	if err != nil {
		return fmt.Errorf("failed to generate embeddings: %w", err)
	}

	// 批量添加到向量存储
	entries := make(map[string]struct{ Text string; Vector []float64 })
	for i, result := range results {
		entries[itemIDs[i]] = struct{ Text string; Vector []float64 }{
			Text:   texts[i],
			Vector: result.Vector,
		}
	}

	if err := kb.vectorStore.BatchAdd(entries); err != nil {
		return fmt.Errorf("failed to add vectors: %w", err)
	}

	zap.L().Info("Vector index rebuilt", zap.Int("items", len(items)))
	return nil
}

// SemanticSearch 语义搜索
func (kb *KnowledgeBase) SemanticSearch(query string, limit int) ([]*KnowledgeMatch, error) {
	if !kb.enableSemantic || kb.embeddingClient == nil || kb.vectorStore == nil {
		return nil, fmt.Errorf("semantic search not enabled")
	}

	// 生成查询向量
	queryVector, err := kb.embeddingClient.Embed(query)
	if err != nil {
		return nil, fmt.Errorf("failed to generate query embedding: %w", err)
	}

	// 搜索相似向量
	topK := limit
	if topK <= 0 {
		topK = 10
	}
	searchResults, err := kb.vectorStore.Search(queryVector, topK)
	if err != nil {
		return nil, fmt.Errorf("failed to search vectors: %w", err)
	}

	// 转换为KnowledgeMatch
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	matches := make([]*KnowledgeMatch, 0, len(searchResults))
	for _, result := range searchResults {
		item, exists := kb.knowledge[result.ID]
		if !exists {
			continue
		}

		matches = append(matches, &KnowledgeMatch{
			Item:            item,
			Score:           result.Score,
			MatchedKeywords: []string{},
		})
	}

	return matches, nil
}

// HybridSearch 混合搜索（关键词匹配 + 语义检索）
func (kb *KnowledgeBase) HybridSearch(query string, limit int) ([]*KnowledgeMatch, error) {
	// 获取关键词匹配结果
	keywordMatches := kb.Search(query, limit*2)

	// 如果语义检索未启用，直接返回关键词匹配结果
	if !kb.enableSemantic || kb.embeddingClient == nil || kb.vectorStore == nil {
		return keywordMatches[:min(limit, len(keywordMatches))], nil
	}

	// 获取语义检索结果
	semanticMatches, err := kb.SemanticSearch(query, limit*2)
	if err != nil {
		zap.L().Warn("Semantic search failed, using keyword only", zap.Error(err))
		return keywordMatches[:min(limit, len(keywordMatches))], nil
	}

	// 合并结果，去重
	merged := make(map[string]*KnowledgeMatch)

	// 添加关键词匹配结果（权重 0.3）
	for _, match := range keywordMatches {
		if existing, ok := merged[match.Item.ID]; ok {
			// 已经存在，取更高的分数
			if match.Score > existing.Score {
				existing.Score = match.Score * 0.3
				existing.MatchedKeywords = match.MatchedKeywords
			}
		} else {
			merged[match.Item.ID] = &KnowledgeMatch{
				Item:            match.Item,
				Score:           match.Score * 0.3,
				MatchedKeywords: match.MatchedKeywords,
			}
		}
	}

	// 添加语义检索结果（权重 0.7）
	for _, match := range semanticMatches {
		if existing, ok := merged[match.Item.ID]; ok {
			// 已经存在，累加分数
			existing.Score += match.Score * 0.7
		} else {
			merged[match.Item.ID] = &KnowledgeMatch{
				Item:            match.Item,
				Score:           match.Score * 0.7,
				MatchedKeywords: []string{},
			}
		}
	}

	// 转换为列表并排序
	results := make([]*KnowledgeMatch, 0, len(merged))
	for _, match := range merged {
		results = append(results, match)
	}

	// 按分数排序
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	// 限制结果数量
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// RerankSearch 重排序搜索
func (kb *KnowledgeBase) RerankSearch(query string, limit int) ([]*KnowledgeMatch, error) {
	// 先进行混合搜索获取候选结果
	candidates, err := kb.HybridSearch(query, limit*2)
	if err != nil {
		return nil, err
	}

	// 如果没有配置重排序器，直接返回原始结果
	if kb.rerankManager == nil {
		return candidates[:min(limit, len(candidates))], nil
	}

	// 转换为RerankCandidate格式
	rerankCandidates := make([]RerankCandidate, len(candidates))
	for i, match := range candidates {
		// 组合内容：标题 + 问题描述 + 症状
		content := fmt.Sprintf("%s\n%s\n%s", match.Item.Title, match.Item.Problem, strings.Join(match.Item.Symptoms, "\n"))

		metadata := map[string]interface{}{
			"category":   match.Item.Category,
			"priority":   match.Item.Priority,
			"confidence": match.Item.Confidence,
			"updated_at": match.Item.UpdatedAt.Unix(),
		}

		rerankCandidates[i] = RerankCandidate{
			ID:       match.Item.ID,
			Content:  content,
			Score:    match.Score,
			Metadata: metadata,
		}
	}

	// 调用重排序器
	rerankResults, err := kb.rerankManager.Rerank(query, rerankCandidates)
	if err != nil {
		zap.L().Warn("Rerank failed, using original results", zap.Error(err))
		return candidates[:min(limit, len(candidates))], nil
	}

	// 转换回KnowledgeMatch格式
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	results := make([]*KnowledgeMatch, 0, len(rerankResults))
	for _, result := range rerankResults {
		item, exists := kb.knowledge[result.ID]
		if !exists {
			continue
		}

		results = append(results, &KnowledgeMatch{
			Item:            item,
			Score:           result.Score,
			MatchedKeywords: []string{},
		})
	}

	// 限制结果数量
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}

// SetRerankManager 设置重排序器
func (kb *KnowledgeBase) SetRerankManager(rerankManager Reranker) {
	kb.mu.Lock()
	defer kb.mu.Unlock()
	kb.rerankManager = rerankManager
}

// CheckPermission 检查权限
func (kb *KnowledgeBase) CheckPermission(knowledgeID, userID string, requiredPermission permission.Permission) bool {
	return kb.permissionMgr.CheckPermission(knowledgeID, userID, requiredPermission)
}

// GrantPermission 授予权限
func (kb *KnowledgeBase) GrantPermission(knowledgeID, userID string, permission permission.Permission) error {
	return kb.permissionMgr.GrantPermission(knowledgeID, userID, permission)
}

// RevokePermission 撤销权限
func (kb *KnowledgeBase) RevokePermission(knowledgeID, userID string, permission permission.Permission) error {
	return kb.permissionMgr.RevokePermission(knowledgeID, userID, permission)
}

// GetAccessibleKnowledge 获取用户可访问的知识列表
func (kb *KnowledgeBase) GetAccessibleKnowledge(userID string, requiredPermission permission.Permission) []*KnowledgeItem {
	kb.mu.RLock()
	defer kb.mu.RUnlock()

	accessibleIDs := kb.permissionMgr.GetAccessibleKnowledge(userID, requiredPermission)

	items := make([]*KnowledgeItem, 0)
	for _, id := range accessibleIDs {
		if item, exists := kb.knowledge[id]; exists {
			items = append(items, item)
		}
	}

	return items
}

// GetUserPermissions 获取用户在特定知识上的权限
func (kb *KnowledgeBase) GetUserPermissions(knowledgeID, userID string) ([]permission.Permission, error) {
	return kb.permissionMgr.GetUserPermissions(knowledgeID, userID)
}

// SetPublic 设置知识公开状态
func (kb *KnowledgeBase) SetPublic(knowledgeID string, public bool) error {
	return kb.permissionMgr.SetPublic(knowledgeID, public)
}

// GetPermissionStats 获取权限统计信息
func (kb *KnowledgeBase) GetPermissionStats() map[string]interface{} {
	return kb.permissionMgr.GetStats()
}

// RecordSearchFeedback 记录检索反馈
func (kb *KnowledgeBase) RecordSearchFeedback(feedback *monitor.SearchFeedback) {
	kb.searchMonitor.RecordFeedback(feedback)
}

// GetSearchMetrics 获取检索指标
func (kb *KnowledgeBase) GetSearchMetrics(query string) (*monitor.SearchMetrics, error) {
	return kb.searchMonitor.GetMetrics(query)
}

// GetAllSearchMetrics 获取所有检索指标
func (kb *KnowledgeBase) GetAllSearchMetrics() []*monitor.SearchMetrics {
	return kb.searchMonitor.GetAllMetrics()
}

// GetTopQueries 获取热门查询
func (kb *KnowledgeBase) GetTopQueries(limit int) []*monitor.SearchMetrics {
	return kb.searchMonitor.GetTopQueries(limit)
}

// GetFailedQueries 获取失败的查询
func (kb *KnowledgeBase) GetFailedQueries(limit int) []*monitor.SearchMetrics {
	return kb.searchMonitor.GetFailedQueries(limit)
}

// GetLowRatedQueries 获取低评分查询
func (kb *KnowledgeBase) GetLowRatedQueries(limit int) []*monitor.SearchMetrics {
	return kb.searchMonitor.GetLowRatedQueries(limit)
}

// GetSearchStats 获取检索统计信息
func (kb *KnowledgeBase) GetSearchStats() map[string]interface{} {
	return kb.searchMonitor.GetStats()
}

// EvaluateSearchQuality 评估检索质量
func (kb *KnowledgeBase) EvaluateSearchQuality(query string) (*monitor.SearchQualityReport, error) {
	return kb.searchMonitor.EvaluateSearchQuality(query)
}

// ClearSearchMetrics 清除检索指标
func (kb *KnowledgeBase) ClearSearchMetrics(query string) error {
	return kb.searchMonitor.ClearMetrics(query)
}

// EnableCache 启用缓存
func (kb *KnowledgeBase) EnableCache() {
	kb.cacheEnabled = true
}

// DisableCache 禁用缓存
func (kb *KnowledgeBase) DisableCache() {
	kb.cacheEnabled = false
}

// ClearCache 清空缓存
func (kb *KnowledgeBase) ClearCache() {
	kb.searchCache.Clear()
}

// GetCacheStats 获取缓存统计信息
func (kb *KnowledgeBase) GetCacheStats() map[string]interface{} {
	return kb.searchCache.GetStats()
}

// GetPerformanceMetrics 获取性能指标
func (kb *KnowledgeBase) GetPerformanceMetrics(name string) (*cache.PerformanceMetric, error) {
	return kb.perfMonitor.GetMetric(name)
}

// GetAllPerformanceMetrics 获取所有性能指标
func (kb *KnowledgeBase) GetAllPerformanceMetrics() []*cache.PerformanceMetric {
	return kb.perfMonitor.GetAllMetrics()
}

// GetPerformanceStats 获取性能统计信息
func (kb *KnowledgeBase) GetPerformanceStats() map[string]interface{} {
	return kb.perfMonitor.GetStats()
}

// GetSlowOperations 获取慢操作
func (kb *KnowledgeBase) GetSlowOperations(threshold time.Duration) []*cache.PerformanceMetric {
	return kb.perfMonitor.GetSlowOperations(threshold)
}

// GetErrorOperations 获取错误操作
func (kb *KnowledgeBase) GetErrorOperations() []*cache.PerformanceMetric {
	return kb.perfMonitor.GetErrorOperations()
}

// ClearPerformanceMetrics 清空性能指标
func (kb *KnowledgeBase) ClearPerformanceMetrics() {
	kb.perfMonitor.Clear()
}
