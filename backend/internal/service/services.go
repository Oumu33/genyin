package service

import (
	"path/filepath"

	"github.com/genyin/genyin/internal/pkg/config"
	"github.com/genyin/genyin/internal/pkg/embedding"
	"github.com/genyin/genyin/internal/pkg/llm"
	"github.com/genyin/genyin/internal/pkg/rerank"
	"github.com/genyin/genyin/internal/pkg/vectorstore"
)

type Services struct {
	DatasourceMgr       *DatasourceManager
	Knowledge           *KnowledgeBase
	KnowledgeV2         *KnowledgeBaseV2
	Analyzer            *Analyzer
	AnalyzerV2          *AnalyzerV2
	IFlowService        *IFlowService
	QueryPlanner        *QueryPlanner
	CorrelationAnalyzer *CorrelationAnalyzer
	RerankManager       *rerank.RerankManager
}

func NewServices(cfg *config.Config) *Services {
	// 初始化数据源管理器
	datasourceMgr := NewDatasourceManager(cfg)
	if err := datasourceMgr.Initialize(); err != nil {
		panic("Failed to initialize datasource manager: " + err.Error())
	}

	// 初始化 Embedding 客户端（用于语义检索）
	var embeddingClient *embedding.EmbeddingClient
	if len(cfg.IFlow.NLP.Models) > 0 {
		for _, model := range cfg.IFlow.NLP.Models {
			if model.Enabled && model.Provider == "openai" {
				// 使用 OpenAI 的 embedding API
				embedCfg := &embedding.EmbeddingConfig{
					Provider: model.Provider,
					APIKey:   model.APIKey,
					APIBase:  model.APIBase,
					Model:    "text-embedding-3-small", // 使用轻量级embedding模型
					Timeout:  30,
				}
				embeddingClient = embedding.NewEmbeddingClient(embedCfg)
				break
			}
		}
	}

	// 初始化知识库（旧版）
	knowledgeDir := "./knowledge"
	vectorStoreCfg := &vectorstore.VectorStoreConfig{
		Type:       "local",
		IndexDir:   filepath.Join(knowledgeDir, "vectors"),
		Dimension:  1536, // OpenAI embedding维度
	}
	knowledge, err := NewKnowledgeBase(knowledgeDir, embeddingClient, nil, vectorStoreCfg)
	if err != nil {
		panic("Failed to initialize knowledge base: " + err.Error())
	}

	// 初始化增强版知识库
	knowledgeV2Dir := "./knowledge_v2"
	knowledgeV2, err := NewKnowledgeBaseV2(knowledgeV2Dir)
	if err != nil {
		panic("Failed to initialize knowledge base v2: " + err.Error())
	}

	// 初始化 LLM 客户端（使用默认模型）
	llmClient := &llm.LLMClient{}
	if len(cfg.IFlow.NLP.Models) > 0 {
		defaultModel := cfg.IFlow.NLP.DefaultModel
		for _, model := range cfg.IFlow.NLP.Models {
			if model.Name == defaultModel && model.Enabled {
				llmCfg := &llm.LLMConfig{
					Name:        model.Name,
					Provider:    model.Provider,
					APIKey:      model.APIKey,
					APIBase:     model.APIBase,
					MaxTokens:   model.MaxTokens,
					Temperature: model.Temperature,
				}
				llmClient = llm.NewLLMClient(llmCfg)
				break
			}
		}
	}

	// 初始化分析引擎（旧版）
	analyzer := NewAnalyzer(cfg, datasourceMgr, knowledge, llmClient)

	// 初始化查询计划生成器
	queryPlanner := NewQueryPlanner(knowledgeV2)

	// 初始化关联分析器
	correlationAnalyzer := NewCorrelationAnalyzer(knowledgeV2, datasourceMgr)

	// 初始化增强版分析引擎
	analyzerV2 := NewAnalyzerV2(cfg, datasourceMgr, knowledgeV2, queryPlanner, correlationAnalyzer, llmClient)

	// 初始化 iFlow 服务
	iflowService := NewiFlowService(cfg, analyzerV2)

	// 初始化重排序管理器
	rerankManager := rerank.NewRerankManager(llmClient)

	// 将重排序器设置到知识库
	knowledge.SetRerankManager(rerankManager)

	return &Services{
		DatasourceMgr:       datasourceMgr,
		Knowledge:           knowledge,
		KnowledgeV2:         knowledgeV2,
		Analyzer:            analyzer,
		AnalyzerV2:          analyzerV2,
		IFlowService:        iflowService,
		QueryPlanner:        queryPlanner,
		CorrelationAnalyzer: correlationAnalyzer,
		RerankManager:       rerankManager,
	}
}