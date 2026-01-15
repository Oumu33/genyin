package vectorstore

// VectorStoreInterface 向量存储接口
type VectorStoreInterface interface {
	// Add 添加向量
	Add(id, text string, vector []float64) error

	// Get 获取向量
	Get(id string) (*VectorEntry, error)

	// Delete 删除向量
	Delete(id string) error

	// Search 搜索相似向量
	Search(queryVector []float64, topK int) ([]*SearchResult, error)

	// BatchAdd 批量添加向量
	BatchAdd(entries map[string]struct{ Text string; Vector []float64 }) error

	// Size 返回向量数量
	Size() int

	// List 列出所有向量ID
	List() []string

	// Clear 清空所有向量
	Clear() error

	// Close 关闭连接
	Close() error
}

// VectorStoreConfig 向量存储配置
type VectorStoreConfig struct {
	Type     string `json:"type"`     // local, milvus, qdrant
	Host     string `json:"host"`     // 主机地址
	Port     int    `json:"port"`     // 端口
	IndexDir string `json:"index_dir"` // 本地索引目录（仅用于local类型）
	Collection string `json:"collection"` // 集合名称（仅用于milvus/qdrant）
	Dimension int    `json:"dimension"` // 向量维度
}

// NewVectorStore 创建向量存储
func NewVectorStore(cfg *VectorStoreConfig) (VectorStoreInterface, error) {
	switch cfg.Type {
	case "local":
		return NewLocalVectorStore(cfg.IndexDir)
	case "milvus":
		return NewMilvusVectorStore(cfg)
	case "qdrant":
		return NewQdrantVectorStore(cfg)
	default:
		return NewLocalVectorStore(cfg.IndexDir)
	}
}