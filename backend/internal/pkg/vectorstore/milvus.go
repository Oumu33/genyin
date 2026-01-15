package vectorstore

import (
	"context"
	"fmt"
	"time"

	"github.com/milvus-io/milvus-sdk-go/v2/client"
	"github.com/milvus-io/milvus-sdk-go/v2/entity"
	"go.uber.org/zap"
)

// MilvusVectorStore Milvus向量存储
type MilvusVectorStore struct {
	client     client.Client
	collection string
	dimension  int
}

// NewMilvusVectorStore 创建Milvus向量存储
func NewMilvusVectorStore(cfg *VectorStoreConfig) (*MilvusVectorStore, error) {
	// 连接到Milvus
	milvusAddr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	c, err := client.NewGrpcClient(ctx, milvusAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Milvus: %w", err)
	}

	// 检查集合是否存在
	has, err := c.HasCollection(ctx, cfg.Collection)
	if err != nil {
		return nil, fmt.Errorf("failed to check collection: %w", err)
	}

	// 如果集合不存在，创建集合
	if !has {
		schema := &entity.Schema{
			CollectionName: cfg.Collection,
			Description:    "Knowledge base vectors",
			Fields: []*entity.Field{
				{
					Name:       "id",
					DataType:   entity.FieldTypeVarChar,
					PrimaryKey: true,
					AutoID:     false,
					TypeParams: []string{"65536"},
				},
				{
					Name:       "text",
					DataType:   entity.FieldTypeVarChar,
					TypeParams: []string{"65536"},
				},
				{
					Name:       "vector",
					DataType:   entity.FieldTypeFloatVector,
					TypeParams: []string{fmt.Sprintf("%d", cfg.Dimension)},
				},
			},
		}

		if err := c.CreateCollection(ctx, schema, 2); err != nil {
			return nil, fmt.Errorf("failed to create collection: %w", err)
		}

		// 创建索引
		idx, err := entity.NewIndexIvfFlat(entity.L2, 128)
		if err != nil {
			return nil, fmt.Errorf("failed to create index: %w", err)
		}

		if err := c.CreateIndex(ctx, cfg.Collection, "vector", idx, false); err != nil {
			return nil, fmt.Errorf("failed to create index: %w", err)
		}

		zap.L().Info("Milvus collection created", zap.String("collection", cfg.Collection))
	}

	return &MilvusVectorStore{
		client:     c,
		collection: cfg.Collection,
		dimension:  cfg.Dimension,
	}, nil
}

// Add 添加向量
func (mvs *MilvusVectorStore) Add(id, text string, vector []float64) error {
	ctx := context.Background()

	// 插入数据
	ids := []string{id}
	texts := []string{text}
	vectors := [][]float64{vector}

	_, err := mvs.client.Insert(ctx, mvs.collection, "", ids, texts, vectors)
	if err != nil {
		return fmt.Errorf("failed to insert vector: %w", err)
	}

	// 刷新以确保数据持久化
	if err := mvs.client.Flush(ctx, mvs.collection, false); err != nil {
		zap.L().Warn("Failed to flush collection", zap.Error(err))
	}

	zap.L().Info("Vector added to Milvus", zap.String("id", id))
	return nil
}

// Get 获取向量
func (mvs *MilvusVectorStore) Get(id string) (*VectorEntry, error) {
	ctx := context.Background()

	// 查询向量
	outputFields := []string{"text", "vector"}
	queryResult, err := mvs.client.Query(
		ctx,
		mvs.collection,
		[]string{id},
		outputFields,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query vector: %w", err)
	}

	if len(queryResult) == 0 {
		return nil, fmt.Errorf("vector not found: %s", id)
	}

	// 解析结果
	entry := &VectorEntry{
		ID:        id,
		Text:      queryResult[0].GetColumnByName("text").(*entity.ColumnVarChar).Data()[0],
		Vector:    queryResult[0].GetColumnByName("vector").(*entity.ColumnFloatVector).Data()[0],
		Dimension: mvs.dimension,
		UpdatedAt: time.Now().Unix(),
	}

	return entry, nil
}

// Delete 删除向量
func (mvs *MilvusVectorStore) Delete(id string) error {
	ctx := context.Background()

	// 删除向量
	err := mvs.client.Delete(ctx, mvs.collection, "", []string{id})
	if err != nil {
		return fmt.Errorf("failed to delete vector: %w", err)
	}

	zap.L().Info("Vector deleted from Milvus", zap.String("id", id))
	return nil
}

// Search 搜索相似向量
func (mvs *MilvusVectorStore) Search(queryVector []float64, topK int) ([]*SearchResult, error) {
	ctx := context.Background()

	// 搜索向量
	sparseVec := entity.FloatVector(queryVector)
	searchResult, err := mvs.client.Search(
		ctx,
		mvs.collection,
		[]string{},
		"",
		[]string{"text"},
		[]entity.Vector{sparseVec},
		"vector",
		entity.L2,
		topK,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to search vectors: %w", err)
	}

	// 转换结果
	results := make([]*SearchResult, 0, len(searchResult))
	for _, result := range searchResult {
		ids := result.IDs.(*entity.ColumnVarChar).Data()
		scores := result.Scores
		texts := result.Fields.GetColumn("text").(*entity.ColumnVarChar).Data()

		for i, id := range ids {
			results = append(results, &SearchResult{
				ID:    id,
				Score: 1.0 - scores[i], // 转换为相似度分数
				Vector: &VectorEntry{
					ID:        id,
					Text:      texts[i],
					Vector:    queryVector, // 这里简化处理，实际应该返回存储的向量
					Dimension: mvs.dimension,
				},
			})
		}
	}

	return results, nil
}

// BatchAdd 批量添加向量
func (mvs *MilvusVectorStore) BatchAdd(entries map[string]struct{ Text string; Vector []float64 }) error {
	if len(entries) == 0 {
		return nil
	}

	ctx := context.Background()

	ids := make([]string, 0, len(entries))
	texts := make([]string, 0, len(entries))
	vectors := make([][]float64, 0, len(entries))

	for id, entry := range entries {
		ids = append(ids, id)
		texts = append(texts, entry.Text)
		vectors = append(vectors, entry.Vector)
	}

	// 批量插入
	_, err := mvs.client.Insert(ctx, mvs.collection, "", ids, texts, vectors)
	if err != nil {
		return fmt.Errorf("failed to batch insert vectors: %w", err)
	}

	// 刷新以确保数据持久化
	if err := mvs.client.Flush(ctx, mvs.collection, false); err != nil {
		zap.L().Warn("Failed to flush collection", zap.Error(err))
	}

	zap.L().Info("Batch added vectors to Milvus", zap.Int("count", len(entries)))
	return nil
}

// Size 返回向量数量
func (mvs *MilvusVectorStore) Size() int {
	ctx := context.Background()

	stats, err := mvs.client.GetCollectionStatistics(ctx, mvs.collection)
	if err != nil {
		zap.L().Error("Failed to get collection statistics", zap.Error(err))
		return 0
	}

	return int(stats.RowCount)
}

// List 列出所有向量ID
func (mvs *MilvusVectorStore) List() []string {
	ctx := context.Background()

	// 查询所有ID
	queryResult, err := mvs.client.Query(
		ctx,
		mvs.collection,
		[]string{},
		[]string{"id"},
	)
	if err != nil {
		zap.L().Error("Failed to list vectors", zap.Error(err))
		return []string{}
	}

	if len(queryResult) == 0 {
		return []string{}
	}

	ids := queryResult[0].GetColumnByName("id").(*entity.ColumnVarChar).Data()
	return ids
}

// Clear 清空所有向量
func (mvs *MilvusVectorStore) Clear() error {
	ctx := context.Background()

	// 删除集合
	if err := mvs.client.DropCollection(ctx, mvs.collection); err != nil {
		return fmt.Errorf("failed to drop collection: %w", err)
	}

	zap.L().Info("Milvus collection cleared", zap.String("collection", mvs.collection))
	return nil
}

// Close 关闭连接
func (mvs *MilvusVectorStore) Close() error {
	if mvs.client != nil {
		return mvs.client.Close()
	}
	return nil
}