package embedding

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"go.uber.org/zap"
)

// EmbeddingConfig Embedding 配置
type EmbeddingConfig struct {
	Provider string  `json:"provider"` // openai, dashscope
	APIKey   string  `json:"api_key"`
	APIBase  string  `json:"api_base"`
	Model    string  `json:"model"`    // text-embedding-3-small, text-embedding-3-large
	Timeout  int     `json:"timeout"`  // 超时时间（秒）
}

// EmbeddingClient Embedding 客户端
type EmbeddingClient struct {
	cfg    *EmbeddingConfig
	client *http.Client
}

// NewEmbeddingClient 创建 Embedding 客户端
func NewEmbeddingClient(cfg *EmbeddingConfig) *EmbeddingClient {
	timeout := 30 * time.Second
	if cfg.Timeout > 0 {
		timeout = time.Duration(cfg.Timeout) * time.Second
	}

	return &EmbeddingClient{
		cfg: cfg,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// EmbeddingRequest Embedding 请求
type EmbeddingRequest struct {
	Input []string `json:"input"`
	Model string   `json:"model"`
}

// EmbeddingResponse Embedding 响应
type EmbeddingResponse struct {
	Object string      `json:"object"`
	Data   []Embedding `json:"data"`
	Model  string      `json:"model"`
	Usage  Usage       `json:"usage"`
}

type Embedding struct {
	Object    string    `json:"object"`
	Index     int       `json:"index"`
	Embedding []float64 `json:"embedding"`
}

type Usage struct {
	PromptTokens int `json:"prompt_tokens"`
	TotalTokens  int `json:"total_tokens"`
}

// EmbeddingResult Embedding 结果
type EmbeddingResult struct {
	Text     string    `json:"text"`
	Vector   []float64 `json:"vector"`
	Index    int       `json:"index"`
}

// Embed 生成文本的 embedding
func (ec *EmbeddingClient) Embed(text string) ([]float64, error) {
	results, err := ec.EmbedBatch([]string{text})
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no embedding results")
	}

	return results[0].Vector, nil
}

// EmbedBatch 批量生成 embedding
func (ec *EmbeddingClient) EmbedBatch(texts []string) ([]*EmbeddingResult, error) {
	if len(texts) == 0 {
		return nil, fmt.Errorf("no texts to embed")
	}

	req := EmbeddingRequest{
		Input: texts,
		Model: ec.cfg.Model,
	}

	jsonBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/embeddings", ec.cfg.APIBase)
	httpReq, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", ec.cfg.APIKey))

	resp, err := ec.client.Do(httpReq)
	if err != nil {
		zap.L().Error("Embedding request failed", zap.Error(err))
		return nil, fmt.Errorf("embedding request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("embedding API error: %s", string(body))
	}

	var embedResp EmbeddingResponse
	if err := json.Unmarshal(body, &embedResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if len(embedResp.Data) == 0 {
		return nil, fmt.Errorf("no embeddings in response")
	}

	results := make([]*EmbeddingResult, len(embedResp.Data))
	for i, emb := range embedResp.Data {
		results[i] = &EmbeddingResult{
			Text:   texts[i],
			Vector: emb.Embedding,
			Index:  emb.Index,
		}
	}

	zap.L().Info("Embeddings generated",
		zap.Int("count", len(results)),
		zap.Int("tokens", embedResp.Usage.TotalTokens))

	return results, nil
}

// CosineSimilarity 计算余弦相似度
func CosineSimilarity(vec1, vec2 []float64) (float64, error) {
	if len(vec1) != len(vec2) {
		return 0, fmt.Errorf("vector dimensions mismatch")
	}

	var dotProduct, norm1, norm2 float64

	for i := 0; i < len(vec1); i++ {
		dotProduct += vec1[i] * vec2[i]
		norm1 += vec1[i] * vec1[i]
		norm2 += vec2[i] * vec2[i]
	}

	if norm1 == 0 || norm2 == 0 {
		return 0, nil
	}

	return dotProduct / (norm1 * norm2), nil
}

// BatchCosineSimilarity 批量计算余弦相似度
func BatchCosineSimilarity(queryVec []float64, vectors [][]float64) ([]float64, error) {
	similarities := make([]float64, len(vectors))

	for i, vec := range vectors {
		sim, err := CosineSimilarity(queryVec, vec)
		if err != nil {
			return nil, err
		}
		similarities[i] = sim
	}

	return similarities, nil
}