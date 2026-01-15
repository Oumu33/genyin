package vectorstore

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/genyin/genyin/internal/pkg/embedding"
	"go.uber.org/zap"
)

// LocalVectorStore 本地向量存储
type LocalVectorStore struct {
	indexDir string
	vectors  map[string]*VectorEntry // knowledge_id -> VectorEntry
	mu       sync.RWMutex
}

// VectorEntry 向量条目
type VectorEntry struct {
	ID          string    `json:"id"`           // 知识条目ID
	Text        string    `json:"text"`         // 用于生成向量的文本
	Vector      []float64 `json:"vector"`       // embedding向量
	Dimension   int       `json:"dimension"`    // 向量维度
	UpdatedAt   int64     `json:"updated_at"`   // 更新时间戳
}

// SearchResult 搜索结果
type SearchResult struct {
	ID         string  `json:"id"`
	Score      float64 `json:"score"`      // 相似度分数
	Vector     *VectorEntry `json:"vector,omitempty"`
}

// NewLocalVectorStore 创建本地向量存储
func NewLocalVectorStore(indexDir string) (*LocalVectorStore, error) {
	vs := &LocalVectorStore{
		indexDir: indexDir,
		vectors:  make(map[string]*VectorEntry),
	}

	// 确保索引目录存在
	if err := os.MkdirAll(indexDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create index directory: %w", err)
	}

	// 加载向量索引
	if err := vs.load(); err != nil {
		zap.L().Warn("Failed to load vector index", zap.Error(err))
	}

	return vs, nil
}

// load 加载向量索引
func (vs *VectorStore) load() error {
	files, err := filepath.Glob(filepath.Join(vs.indexDir, "*.json"))
	if err != nil {
		return err
	}

	vs.mu.Lock()
	defer vs.mu.Unlock()

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			zap.L().Error("Failed to read vector file", zap.String("file", file), zap.Error(err))
			continue
		}

		var entry VectorEntry
		if err := json.Unmarshal(data, &entry); err != nil {
			zap.L().Error("Failed to unmarshal vector entry", zap.String("file", file), zap.Error(err))
			continue
		}

		vs.vectors[entry.ID] = &entry
	}

	zap.L().Info("Vector index loaded", zap.Int("entries", len(vs.vectors)))
	return nil
}

// Add 添加向量
func (vs *VectorStore) Add(id, text string, vector []float64) error {
	if id == "" {
		return fmt.Errorf("id cannot be empty")
	}

	if len(vector) == 0 {
		return fmt.Errorf("vector cannot be empty")
	}

	entry := &VectorEntry{
		ID:        id,
		Text:      text,
		Vector:    vector,
		Dimension: len(vector),
	}

	vs.mu.Lock()
	defer vs.mu.Unlock()

	// 保存到文件
	filePath := filepath.Join(vs.indexDir, id+".json")
	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal vector entry: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write vector file: %w", err)
	}

	vs.vectors[id] = entry
	zap.L().Info("Vector added", zap.String("id", id), zap.Int("dimension", entry.Dimension))

	return nil
}

// Get 获取向量
func (vs *VectorStore) Get(id string) (*VectorEntry, error) {
	vs.mu.RLock()
	defer vs.mu.RUnlock()

	entry, exists := vs.vectors[id]
	if !exists {
		return nil, fmt.Errorf("vector not found: %s", id)
	}

	return entry, nil
}

// Delete 删除向量
func (vs *VectorStore) Delete(id string) error {
	vs.mu.Lock()
	defer vs.mu.Unlock()

	if _, exists := vs.vectors[id]; !exists {
		return fmt.Errorf("vector not found: %s", id)
	}

	// 删除文件
	filePath := filepath.Join(vs.indexDir, id+".json")
	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("failed to delete vector file: %w", err)
	}

	delete(vs.vectors, id)
	zap.L().Info("Vector deleted", zap.String("id", id))

	return nil
}

// Search 搜索相似向量
func (vs *VectorStore) Search(queryVector []float64, topK int) ([]*SearchResult, error) {
	vs.mu.RLock()
	defer vs.mu.RUnlock()

	if len(queryVector) == 0 {
		return nil, fmt.Errorf("query vector cannot be empty")
	}

	// 计算所有向量的相似度
	results := make([]*SearchResult, 0, len(vs.vectors))

	for id, entry := range vs.vectors {
		// 检查维度是否匹配
		if entry.Dimension != len(queryVector) {
			zap.L().Warn("Vector dimension mismatch",
				zap.String("id", id),
				zap.Int("entry_dim", entry.Dimension),
				zap.Int("query_dim", len(queryVector)))
			continue
		}

		// 计算余弦相似度
		similarity, err := embedding.CosineSimilarity(queryVector, entry.Vector)
		if err != nil {
			zap.L().Error("Failed to calculate similarity", zap.String("id", id), zap.Error(err))
			continue
		}

		results = append(results, &SearchResult{
			ID:     id,
			Score:  similarity,
			Vector: entry,
		})
	}

	// 按相似度排序（降序）
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	// 返回 topK 结果
	if topK > 0 && len(results) > topK {
		results = results[:topK]
	}

	return results, nil
}

// BatchAdd 批量添加向量
func (vs *VectorStore) BatchAdd(entries map[string]struct{ Text string; Vector []float64 }) error {
	if len(entries) == 0 {
		return nil
	}

	vs.mu.Lock()
	defer vs.mu.Unlock()

	for id, entry := range entries {
		if id == "" || len(entry.Vector) == 0 {
			continue
		}

		vectorEntry := &VectorEntry{
			ID:        id,
			Text:      entry.Text,
			Vector:    entry.Vector,
			Dimension: len(entry.Vector),
		}

		// 保存到文件
		filePath := filepath.Join(vs.indexDir, id+".json")
		data, err := json.MarshalIndent(vectorEntry, "", "  ")
		if err != nil {
			zap.L().Error("Failed to marshal vector entry", zap.String("id", id), zap.Error(err))
			continue
		}

		if err := os.WriteFile(filePath, data, 0644); err != nil {
			zap.L().Error("Failed to write vector file", zap.String("id", id), zap.Error(err))
			continue
		}

		vs.vectors[id] = vectorEntry
	}

	zap.L().Info("Batch added vectors", zap.Int("count", len(entries)))
	return nil
}

// Size 返回向量数量
func (vs *VectorStore) Size() int {
	vs.mu.RLock()
	defer vs.mu.RUnlock()

	return len(vs.vectors)
}

// List 列出所有向量ID
func (vs *VectorStore) List() []string {
	vs.mu.RLock()
	defer vs.mu.RUnlock()

	ids := make([]string, 0, len(vs.vectors))
	for id := range vs.vectors {
		ids = append(ids, id)
	}

	return ids
}

// Clear 清空所有向量
func (vs *LocalVectorStore) Clear() error {
	vs.mu.Lock()
	defer vs.mu.Unlock()

	// 删除所有文件
	for id := range vs.vectors {
		filePath := filepath.Join(vs.indexDir, id+".json")
		if err := os.Remove(filePath); err != nil {
			zap.L().Error("Failed to delete vector file", zap.String("id", id), zap.Error(err))
		}
	}

	vs.vectors = make(map[string]*VectorEntry)
	zap.L().Info("Vector store cleared")

	return nil
}

// Close 关闭连接
func (vs *LocalVectorStore) Close() error {
	// 本地存储不需要关闭连接
	return nil
}