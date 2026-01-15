package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/genyin/genyin/internal/api"
	"github.com/genyin/genyin/internal/pkg/auth"
	"github.com/genyin/genyin/internal/pkg/config"
	"github.com/genyin/genyin/internal/pkg/logger"
	"github.com/genyin/genyin/internal/service"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

// @title           Genyin API
// @version         1.0
// @description     企业级可观测性平台 API
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@genyin.io

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
func main() {
	// 加载配置
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化日志
	defer logger.Sync()

	zap.L().Info("Starting Genyin platform...")

	// 初始化认证管理器
	jwtMgr := auth.NewJWTManager(cfg.Auth.JWT.SecretKey, cfg.Auth.JWT.TokenDuration)
	iflowMgr := auth.NewIflowAuthManager(
		&auth.IflowAuthConfig{
			Endpoint:  cfg.Auth.IFlow.Endpoint,
			AppID:     cfg.Auth.IFlow.AppID,
			AppSecret: cfg.Auth.IFlow.AppSecret,
			Timeout:   cfg.Auth.IFlow.Timeout,
		},
		&auth.OAuth2Config{
			Endpoint:     cfg.Auth.OAuth2.Endpoint,
			ClientID:     cfg.Auth.OAuth2.ClientID,
			ClientSecret: cfg.Auth.OAuth2.ClientSecret,
			RedirectURI:  cfg.Auth.OAuth2.RedirectURI,
			Scopes:       cfg.Auth.OAuth2.Scopes,
		},
		jwtMgr,
	)

	// 初始化服务
	services := service.NewServices(cfg)

	// 初始化路由
	router := setupRouter(cfg, services, jwtMgr, iflowMgr)

	// 创建 HTTP 服务器
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// 启动服务器
	go func() {
		zap.L().Info(fmt.Sprintf("Server is running on port %d", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			zap.L().Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	zap.L().Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		zap.L().Error("Server forced to shutdown", zap.Error(err))
	}

	zap.L().Info("Server exited")
}

func setupRouter(cfg *config.Config, services *service.Services, jwtMgr *auth.JWTManager, iflowMgr *auth.IflowAuthManager) *gin.Engine {
	// 设置 Gin 模式
	gin.SetMode(cfg.Server.Mode)

	router := gin.New()

	// 中间件
	router.Use(gin.Recovery())
	router.Use(logger.GinLogger())
	router.Use(logger.GinRecovery())
	router.Use(api.CORSMiddleware())

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"time":   time.Now().Unix(),
		})
	})

	// Swagger 文档
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 认证路由（不需要认证）
	authAPI := api.NewAuthAPI(jwtMgr, iflowMgr)
	authMiddleware := api.NewAuthMiddleware(jwtMgr)
	auth := router.Group("/auth")
	{
		auth.POST("/login", authAPI.Login)
		auth.POST("/iflow", authAPI.IflowAuth)
		auth.POST("/oauth2", authAPI.OAuth2Auth)
		auth.GET("/oauth2/url", authAPI.GetOAuth2AuthURL)
		auth.POST("/token", authAPI.TokenAuth)
		auth.POST("/refresh", authAPI.RefreshToken)
		auth.GET("/me", authMiddleware.Authenticate(), authAPI.GetUserInfo)
	}

	// API v1
	v1 := router.Group("/api/v1")
	{
		// 数据源 API（需要认证）
		datasourceAPI := api.NewDatasourceAPI(services.DatasourceMgr)
		datasources := v1.Group("/datasources")
		datasources.Use(authMiddleware.Authenticate())
		{
			datasources.GET("/status", datasourceAPI.GetStatus)
			datasources.POST("/query", datasourceAPI.Query)
			datasources.POST("/query-all", datasourceAPI.QueryAll)
		}

		// 分析 API（需要认证）
		analysisAPI := api.NewAnalysisAPI(services.Analyzer)
		analysis := v1.Group("/analysis")
		analysis.Use(authMiddleware.Authenticate())
		{
			analysis.POST("/question", analysisAPI.AnalyzeQuestion)
		}

		// iFlow AI API（需要认证）
		iflowAPI := api.NewiFlowAPI(services.IFlowService, cfg)
		iflow := v1.Group("/iflow")
		iflow.Use(authMiddleware.Authenticate())
		{
			iflow.GET("/models", iflowAPI.GetModels)
			iflow.POST("/model", iflowAPI.SetModel)
			iflow.POST("/chat", iflowAPI.Chat)
			iflow.POST("/chat/stream", iflowAPI.StreamChat)
			iflow.GET("/history", iflowAPI.GetHistory)
			iflow.POST("/export", iflowAPI.Export)
		}

		// 知识库 API（需要认证）
		knowledgeAPI := api.NewKnowledgeAPI(services.Knowledge)
		knowledge := v1.Group("/knowledge")
		knowledge.Use(authMiddleware.Authenticate())
		{
			knowledge.GET("", knowledgeAPI.ListKnowledge)
			knowledge.POST("", knowledgeAPI.CreateKnowledge)
			knowledge.GET("/search", knowledgeAPI.SearchKnowledge)
			knowledge.GET("/semantic-search", knowledgeAPI.SemanticSearchKnowledge)
			knowledge.GET("/hybrid-search", knowledgeAPI.HybridSearchKnowledge)
			knowledge.GET("/rerank-search", knowledgeAPI.RerankSearchKnowledge)
			knowledge.GET("/categories", knowledgeAPI.GetCategories)
			knowledge.GET("/stats", knowledgeAPI.GetStats)
			knowledge.GET("/:id", knowledgeAPI.GetKnowledge)
			knowledge.PUT("/:id", knowledgeAPI.UpdateKnowledge)
			knowledge.DELETE("/:id", knowledgeAPI.DeleteKnowledge)
			// 权限控制
			knowledge.POST("/:id/permission", knowledgeAPI.GrantPermission)
			knowledge.DELETE("/:id/permission", knowledgeAPI.RevokePermission)
			knowledge.GET("/:id/permissions", knowledgeAPI.GetUserPermissions)
			knowledge.PUT("/:id/public", knowledgeAPI.SetPublic)
			// 检索监控
			knowledge.POST("/search/feedback", knowledgeAPI.RecordSearchFeedback)
			knowledge.GET("/search/metrics", knowledgeAPI.GetSearchMetrics)
			knowledge.GET("/search/top", knowledgeAPI.GetTopQueries)
			knowledge.GET("/search/failed", knowledgeAPI.GetFailedQueries)
			knowledge.GET("/search/quality", knowledgeAPI.EvaluateSearchQuality)
		}

		// 对话管理 API（需要认证）
		conversationAPI := api.NewConversationAPI(services.IFlowService)
		conversation := v1.Group("/conversation")
		conversation.Use(authMiddleware.Authenticate())
		{
			conversation.POST("/session", conversationAPI.CreateSession)
			conversation.GET("/sessions", conversationAPI.ListSessions)
			conversation.GET("/session/:session_id", conversationAPI.GetSession)
			conversation.DELETE("/session/:session_id", conversationAPI.DeleteSession)
			conversation.GET("/session/:session_id/messages", conversationAPI.GetMessages)
			conversation.GET("/session/:session_id/context", conversationAPI.GetContext)
			conversation.POST("/session/:session_id/clear", conversationAPI.ClearMessages)
		}
	}

	return router
}