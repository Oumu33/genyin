package service

import (
	"github.com/genyin/genyin/internal/pkg/config"
	"github.com/genyin/genyin/internal/pkg/llm"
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
}

func NewServices(cfg *config.Config) *Services {
	// 初始化数据源管理器
	datasourceMgr := NewDatasourceManager(cfg)
	if err := datasourceMgr.Initialize(); err != nil {
		panic("Failed to initialize datasource manager: " + err.Error())
	}

	// 初始化知识库（旧版）
	knowledgeDir := "./knowledge"
	knowledge, err := NewKnowledgeBase(knowledgeDir)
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

	return &Services{
		DatasourceMgr:       datasourceMgr,
		Knowledge:           knowledge,
		KnowledgeV2:         knowledgeV2,
		Analyzer:            analyzer,
		AnalyzerV2:          analyzerV2,
		IFlowService:        iflowService,
		QueryPlanner:        queryPlanner,
		CorrelationAnalyzer: correlationAnalyzer,
	}
}