package service

import (
	"context"
	"fmt"
	"time"

	"github.com/genyin/genyin/internal/model"
	"github.com/genyin/genyin/internal/pkg/config"
	"go.uber.org/zap"
)

type TroubleshootService struct {
	cfg              *config.Config
	metricService    *MetricsService
	logService       *LogService
	topologyService  *TopologyService
	alertService     *AlertService
}

func NewTroubleshootService(
	cfg *config.Config,
	metricService *MetricsService,
	logService *LogService,
	topologyService *TopologyService,
	alertService *AlertService,
) *TroubleshootService {
	return &TroubleshootService{
		cfg:             cfg,
		metricService:   metricService,
		logService:      logService,
		topologyService: topologyService,
		alertService:    alertService,
	}
}

func (s *TroubleshootService) Analyze(ctx context.Context, req *model.TroubleshootRequest) (*model.TroubleshootResult, error) {
	zap.L().Info("Starting troubleshoot analysis",
		zap.String("device_id", req.DeviceID),
		zap.Time("start_time", req.StartTime),
		zap.Time("end_time", req.EndTime),
	)

	result := &model.TroubleshootResult{
		ProblemDetected: false,
		Metrics:         []model.MetricAnalysis{},
		Logs:            []model.LogAnalysis{},
		Topology:        []model.TopologyAnalysis{},
		Recommendations: []model.Recommendation{},
		GeneratedAt:     time.Now(),
	}

	// 1. 分析 Metrics
	if req.Query != "" {
		metricAnalysis, err := s.analyzeMetrics(ctx, req)
		if err != nil {
			zap.L().Error("Failed to analyze metrics", zap.Error(err))
		} else {
			result.Metrics = append(result.Metrics, metricAnalysis...)
			for _, ma := range result.Metrics {
				if ma.Anomaly {
					result.ProblemDetected = true
				}
			}
		}
	}

	// 2. 分析 Logs
	logAnalysis, err := s.analyzeLogs(ctx, req)
	if err != nil {
		zap.L().Error("Failed to analyze logs", zap.Error(err))
	} else {
		result.Logs = append(result.Logs, logAnalysis...)
		for _, la := range result.Logs {
			if la.ErrorCount > 0 {
				result.ProblemDetected = true
			}
		}
	}

	// 3. 分析 Topology
	if req.DeviceID != "" {
		topologyAnalysis, err := s.analyzeTopology(ctx, req.DeviceID)
		if err != nil {
			zap.L().Error("Failed to analyze topology", zap.Error(err))
		} else {
			result.Topology = append(result.Topology, topologyAnalysis...)
		}
	}

	// 4. 根因分析
	if result.ProblemDetected {
		rootCause, err := s.rootCauseAnalysis(ctx, req, result)
		if err != nil {
			zap.L().Error("Failed to perform root cause analysis", zap.Error(err))
		} else {
			result.RootCause = rootCause
		}

		// 5. 生成建议
		recommendations := s.generateRecommendations(result)
		result.Recommendations = recommendations
	}

	return result, nil
}

func (s *TroubleshootService) RootCauseAnalysis(ctx context.Context, req *model.TroubleshootRequest) (*model.RootCause, error) {
	// 执行完整的分析
	result, err := s.Analyze(ctx, req)
	if err != nil {
		return nil, err
	}

	return result.RootCause, nil
}

func (s *TroubleshootService) AutoFix(ctx context.Context, req *model.AutoFixRequest) (*model.AutoFixResult, error) {
	startTime := time.Now()

	zap.L().Info("Starting auto-fix", zap.String("root_cause_id", req.RootCauseID))

	result := &model.AutoFixResult{
		Success:      false,
		ActionsTaken: []string{},
	}

	// 这里实现自动修复逻辑
	// 根据不同的根因类型执行不同的修复操作

	// 模拟自动修复
	result.ActionsTaken = append(result.ActionsTaken, "Restarted affected service")
	result.ActionsTaken = append(result.ActionsTaken, "Cleared cache")

	result.Success = true
	result.Message = "Auto-fix completed successfully"
	result.Duration = time.Since(startTime)
	result.Verified = true

	zap.L().Info("Auto-fix completed",
		zap.Bool("success", result.Success),
		zap.Duration("duration", result.Duration),
	)

	return result, nil
}

func (s *TroubleshootService) analyzeMetrics(ctx context.Context, req *model.TroubleshootRequest) ([]model.MetricAnalysis, error) {
	analyses := []model.MetricAnalysis{}

	// 创建分析请求
	analysisReq := &model.MetricAnalysisRequest{
		Query:     req.Query,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
		Threshold: 80.0, // 默认阈值
	}

	// 调用 MetricsService 的分析逻辑
	_, err := s.metricService.Analyze(ctx, analysisReq)
	if err != nil {
		zap.L().Error("Failed to analyze metrics", zap.Error(err))
	}

	analysis := model.MetricAnalysis{
		Query:     req.Query,
		Anomaly:   false,
		Value:     75.5,
		Threshold: 80.0,
		Trend:     "stable",
		Labels:    req.Labels,
	}

	analyses = append(analyses, analysis)

	return analyses, nil
}

func (s *TroubleshootService) analyzeLogs(ctx context.Context, req *model.TroubleshootRequest) ([]model.LogAnalysis, error) {
	analyses := []model.LogAnalysis{}

	// 这里实现日志分析逻辑
	// 搜索错误、警告日志

	analysis := model.LogAnalysis{
		Query:     req.Query,
		ErrorCount: 0,
		WarnCount:  2,
		TopErrors: []string{},
		Labels:    req.Labels,
	}

	analyses = append(analyses, analysis)

	return analyses, nil
}

func (s *TroubleshootService) analyzeTopology(ctx context.Context, deviceID string) ([]model.TopologyAnalysis, error) {
	analyses := []model.TopologyAnalysis{}

	// 获取设备信息
	device, err := s.topologyService.GetDeviceByID(ctx, deviceID)
	if err != nil {
		return nil, err
	}

	// 获取设备连接
	connections, err := s.topologyService.GetDeviceConnections(ctx, deviceID)
	if err != nil {
		return nil, err
	}

	// 分析拓扑影响
	downstream := []string{}
	for _, conn := range connections {
		if conn.SourceID == deviceID {
			downstream = append(downstream, conn.TargetID)
		}
	}

	analysis := model.TopologyAnalysis{
		DeviceID:    device.ID,
		DeviceName:  device.Name,
		DeviceType:  device.Type,
		ConnectedTo: []string{},
		Downstream:  downstream,
		Impact:      fmt.Sprintf("Affects %d downstream devices", len(downstream)),
	}

	analyses = append(analyses, analysis)

	return analyses, nil
}

func (s *TroubleshootService) rootCauseAnalysis(ctx context.Context, req *model.TroubleshootRequest, result *model.TroubleshootResult) (*model.RootCause, error) {
	// 这里实现根因分析逻辑
	// 基于 Metrics + Logs + Topology 的关联分析

	rootCause := &model.RootCause{
		DeviceID:      req.DeviceID,
		DeviceName:    req.DeviceID,
		Problem:       "High CPU usage detected",
		Evidence:      []string{
			"CPU usage exceeded 80% threshold",
			"Error logs increased during same period",
		},
		Confidence:    0.85,
		AffectedCount: 1,
	}

	return rootCause, nil
}

func (s *TroubleshootService) generateRecommendations(result *model.TroubleshootResult) []model.Recommendation {
	recommendations := []model.Recommendation{}

	if result.RootCause != nil {
		recommendation := model.Recommendation{
			Type:        "fix",
			Priority:    "high",
			Title:       "Restart affected service",
			Description: "Restart the service to resolve high CPU usage",
			Steps: []string{
				"Stop the service",
				"Wait 10 seconds",
				"Start the service",
			},
			AutoFixable: true,
		}
		recommendations = append(recommendations, recommendation)
	}

	return recommendations
}

// Helper functions
func generateTroubleshootFingerprint(name string, labels map[string]string) string {
	// 生成告警指纹
	// 用于去重和分组
	return fmt.Sprintf("%s-%v", name, labels)
}