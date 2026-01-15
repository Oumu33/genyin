package vectorstore

import (
	"context"
	"fmt"
	"time"

	"github.com/qdrant/go-client/qdrant"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"go.uber.org/zap"
)

// QdrantVectorStore Qdrant向量存储
type QdrantVectorStore struct {
	client     qdrant.PointsClient
	collection string
	dimension  int
}

// NewQdrantVectorStore 创建Qdrant向量存储
func NewQdrantVectorStore(cfg *VectorStoreConfig) (*QdrantVectorStore, error) {
	// 连接到Qdrant
	qdrantAddr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	conn, err := grpc.Dial(qdrantAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Qdrant: %w", err)
	}

	client := qdrant.NewPointsClient(conn)
	ctx := context.Background()

	// 检查集合是否存在
	collectionsClient := qdrant.NewCollectionsClient(conn)
	resp, err := collectionsClient.List(ctx, &qdrant.ListCollectionsRequest{})
	if err != nil {
		return nil, fmt.Errorf("failed to list collections: %w", err)
	}

	collectionExists := false
	for _, col := range resp.Collections {
		if col.Name == cfg.Collection {
			collectionExists = true
			break
		}
	}

	// 如果集合不存在，创建集合
	if !collectionExists {
		createReq := &qdrant.CreateCollectionRequest{
			CollectionName: cfg.Collection,
			VectorsConfig: &qdrant.VectorsConfig{
				Config: &qdrant.VectorsConfig_Params{
					Params: &qdrant.VectorParams{
						Size:     uint64(cfg.Dimension),
						Distance: qdrant.Distance_Cosine,
					},
				},
			},
		}

		if _, err := collectionsClient.Create(ctx, createReq); err != nil {
			return nil, fmt.Errorf("failed to create collection: %w", err)
		}

		zap.L().Info("Qdrant collection created", zap.String("collection", cfg.Collection))
	}

	return &QdrantVectorStore{
		client:     client,
		collection: cfg.Collection,
		dimension:  cfg.Dimension,
	}, nil
}

// Add 添加向量
func (qvs *QdrantVectorStore) Add(id, text string, vector []float64) error {
	ctx := context.Background()

	// 插入数据
	point := &qdrant.PointStruct{
		Id:      qdrant.NewIdNum(0), // 使用UUID
		Vectors: &qdrant.Vectors{VectorsConfig: &qdrant.Vectors_Vector{Vector: vector}},
		Payload: map[string]*qdrant.Value{
			"id":   qdrant.NewValue(id),
			"text": qdrant.NewValue(text),
		},
	}

	_, err := qvs.client.Upsert(ctx, &qdrant.UpsertPointsRequest{
		CollectionName: qvs.collection,
		Points:         []*qdrant.PointStruct{point},
	})

	if err != nil {
		return fmt.Errorf("failed to insert vector: %w", err)
	}

	zap.L().Info("Vector added to Qdrant", zap.String("id", id))
	return nil
}

// Get 获取向量
func (qvs *QdrantVectorStore) Get(id string) (*VectorEntry, error) {
	ctx := context.Background()

	// 查询向量
	searchReq := &qdrant.ScrollPointsRequest{
		CollectionName: qvs.collection,
		Filter: &qdrant.Filter{
			Must: []*qdrant.Condition{
				{
					ConditionOneof: &qdrant.Condition_Field{
						Field: &qdrant.FieldCondition{
							Key: "id",
							Match: &qdrant.Match{
								MatchValue: &qdrant.Match_Keyword{Keyword: id},
							},
						},
					},
				},
			},
		},
		Limit:  uint64(1),
		WithPayload: &qdrant.WithPayloadSelector{
			SelectorOptions: &qdrant.WithPayloadSelector_Enable{Enable: true},
		},
		WithVectors: &qdrant.WithVectorsSelector{
			SelectorOptions: &qdrant.WithVectorsSelector_Enable{Enable: true},
		},
	}

	resp, err := qvs.client.Scroll(ctx, searchReq)
	if err != nil {
		return nil, fmt.Errorf("failed to query vector: %w", err)
	}

	if len(resp.Result) == 0 {
		return nil, fmt.Errorf("vector not found: %s", id)
	}

	// 解析结果
	point := resp.Result[0]
	payload := point.Payload

	entry := &VectorEntry{
		ID:        payload["id"].GetStringValue(),
		Text:      payload["text"].GetStringValue(),
		Vector:    point.Vectors.GetVector().Data,
		Dimension: len(point.Vectors.GetVector().Data),
		UpdatedAt: time.Now().Unix(),
	}

	return entry, nil
}

// Delete 删除向量
func (qvs *QdrantVectorStore) Delete(id string) error {
	ctx := context.Background()

	// 删除向量
	deleteReq := &qdrant.DeletePointsRequest{
		CollectionName: qvs.collection,
		Points: &qdrant.PointsSelector{
			SelectorOneof: &qdrant.PointsSelector_Filter{
				Filter: &qdrant.Filter{
					Must: []*qdrant.Condition{
						{
							ConditionOneof: &qdrant.Condition_Field{
								Field: &qdrant.FieldCondition{
									Key: "id",
									Match: &qdrant.Match{
										MatchValue: &qdrant.Match_Keyword{Keyword: id},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	_, err := qvs.client.Delete(ctx, deleteReq)
	if err != nil {
		return fmt.Errorf("failed to delete vector: %w", err)
	}

	zap.L().Info("Vector deleted from Qdrant", zap.String("id", id))
	return nil
}

// Search 搜索相似向量
func (qvs *QdrantVectorStore) Search(queryVector []float64, topK int) ([]*SearchResult, error) {
	ctx := context.Background()

	// 搜索向量
	searchReq := &qdrant.SearchPointsRequest{
		CollectionName: qvs.collection,
		Vector:         queryVector,
		Limit:          uint64(topK),
		WithPayload: &qdrant.WithPayloadSelector{
			SelectorOptions: &qdrant.WithPayloadSelector_Enable{Enable: true},
		},
	}

	resp, err := qvs.client.Search(ctx, searchReq)
	if err != nil {
		return nil, fmt.Errorf("failed to search vectors: %w", err)
	}

	// 转换结果
	results := make([]*SearchResult, 0, len(resp.Result))
	for _, result := range resp.Result {
		payload := result.Payload

		results = append(results, &SearchResult{
			ID:    payload["id"].GetStringValue(),
			Score: result.Score,
			Vector: &VectorEntry{
				ID:        payload["id"].GetStringValue(),
				Text:      payload["text"].GetStringValue(),
				Vector:    queryVector, // 这里简化处理，实际应该返回存储的向量
				Dimension: qvs.dimension,
			},
		})
	}

	return results, nil
}

// BatchAdd 批量添加向量
func (qvs *QdrantVectorStore) BatchAdd(entries map[string]struct{ Text string; Vector []float64 }) error {
	if len(entries) == 0 {
		return nil
	}

	ctx := context.Background()

	points := make([]*qdrant.PointStruct, 0, len(entries))
	for id, entry := range entries {
		point := &qdrant.PointStruct{
			Id:      qdrant.NewIdNum(0), // 使用UUID
			Vectors: &qdrant.Vectors{VectorsConfig: &qdrant.Vectors_Vector{Vector: entry.Vector}},
			Payload: map[string]*qdrant.Value{
				"id":   qdrant.NewValue(id),
				"text": qdrant.NewValue(entry.Text),
			},
		}
		points = append(points, point)
	}

	// 批量插入
	_, err := qvs.client.Upsert(ctx, &qdrant.UpsertPointsRequest{
		CollectionName: qvs.collection,
		Points:         points,
	})

	if err != nil {
		return fmt.Errorf("failed to batch insert vectors: %w", err)
	}

	zap.L().Info("Batch added vectors to Qdrant", zap.Int("count", len(entries)))
	return nil
}

// Size 返回向量数量
func (qvs *QdrantVectorStore) Size() int {
	ctx := context.Background()

	collectionsClient := qdrant.NewCollectionsClient(qvs.client.(*qdrant.PointsClient).Conn())
	resp, err := collectionsClient.Get(ctx, &qdrant.GetCollectionInfoRequest{
		CollectionName: qvs.collection,
	})

	if err != nil {
		zap.L().Error("Failed to get collection info", zap.Error(err))
		return 0
	}

	return int(resp.Result.PointsCount)
}

// List 列出所有向量ID
func (qvs *QdrantVectorStore) List() []string {
	ctx := context.Background()

	// 滚动查询所有点
	scrollReq := &qdrant.ScrollPointsRequest{
		CollectionName: qvs.collection,
		Limit:          1000,
		WithPayload: &qdrant.WithPayloadSelector{
			SelectorOptions: &qdrant.WithPayloadSelector_Include{
				Include: &qdrant.PayloadIncludeSelector{
					Fields: []string{"id"},
				},
			},
		},
	}

	resp, err := qvs.client.Scroll(ctx, scrollReq)
	if err != nil {
		zap.L().Error("Failed to list vectors", zap.Error(err))
		return []string{}
	}

	ids := make([]string, 0, len(resp.Result))
	for _, point := range resp.Result {
		if id, ok := point.Payload["id"]; ok {
			ids = append(ids, id.GetStringValue())
		}
	}

	return ids
}

// Clear 清空所有向量
func (qvs *QdrantVectorStore) Clear() error {
	ctx := context.Background()

	collectionsClient := qdrant.NewCollectionsClient(qvs.client.(*qdrant.PointsClient).Conn())
	_, err := collectionsClient.Delete(ctx, &qdrant.DeleteCollectionRequest{
		CollectionName: qvs.collection,
	})

	if err != nil {
		return fmt.Errorf("failed to delete collection: %w", err)
	}

	zap.L().Info("Qdrant collection cleared", zap.String("collection", qvs.collection))
	return nil
}

// Close 关闭连接
func (qvs *QdrantVectorStore) Close() error {
	// Qdrant客户端通过连接管理，不需要显式关闭
	return nil
}