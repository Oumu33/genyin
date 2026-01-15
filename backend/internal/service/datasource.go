package service

import (
	"context"
	"fmt"
	"sync"

	"github.com/genyin/genyin/internal/pkg/config"
	"go.uber.org/zap"
)

// DatasourceManager 管理多个数据源
type DatasourceManager struct {
	cfg              *config.Config
	grafanaApp       *GrafanaService
	grafanaHardware  *GrafanaService
	vmauth           *VictoriaMetricsService
	mu               sync.RWMutex
}

type QueryRequest struct {
	Datasource string `json:"datasource"` // grafana-app, grafana-hardware, vmauth
	Query      string `json:"query"`
	Type       string `json:"type"` // metrics, logs, topology
	StartTime  string `json:"start_time"`
	EndTime    string `json:"end_time"`
}

type QueryResult struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Error   string      `json:"error,omitempty"`
	Source  string      `json:"source"`
}

func NewDatasourceManager(cfg *config.Config) *DatasourceManager {
	return &DatasourceManager{
		cfg: cfg,
	}
}

func (dm *DatasourceManager) Initialize() error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	// 初始化 Grafana App 数据源
	if dm.cfg.Datasources.GrafanaApp.Enabled {
		dm.grafanaApp = NewGrafanaService(dm.cfg)
		zap.L().Info("Grafana App datasource initialized", zap.String("url", dm.cfg.Datasources.GrafanaApp.URL))
	}

	// 初始化 Grafana Hardware 数据源
	if dm.cfg.Datasources.GrafanaHardware.Enabled {
		dm.grafanaHardware = NewGrafanaService(dm.cfg)
		zap.L().Info("Grafana Hardware datasource initialized", zap.String("url", dm.cfg.Datasources.GrafanaHardware.URL))
	}

	// 初始化 VictoriaMetrics vmauth 数据源
	if dm.cfg.Datasources.VictoriaMetricsVmauth.Enabled {
		dm.vmauth = NewVictoriaMetricsService(&dm.cfg.Datasources.VictoriaMetricsVmauth)
		zap.L().Info("VictoriaMetrics vmauth datasource initialized", zap.String("url", dm.cfg.Datasources.VictoriaMetricsVmauth.URL))
	}

	return nil
}

// Query 统一查询接口
func (dm *DatasourceManager) Query(ctx context.Context, req *QueryRequest) (*QueryResult, error) {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	switch req.Datasource {
	case "grafana-app":
		return dm.queryGrafanaApp(ctx, req)
	case "grafana-hardware":
		return dm.queryGrafanaHardware(ctx, req)
	case "vmauth":
		return dm.queryVmauth(ctx, req)
	default:
		return &QueryResult{
			Success: false,
			Error:   fmt.Sprintf("unknown datasource: %s", req.Datasource),
		}, nil
	}
}

// QueryAll 查询所有数据源
func (dm *DatasourceManager) QueryAll(ctx context.Context, req *QueryRequest) ([]*QueryResult, error) {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	results := make([]*QueryResult, 0)

	// 查询 Grafana App
	if dm.grafanaApp != nil {
		if result, err := dm.queryGrafanaApp(ctx, req); err == nil {
			results = append(results, result)
		}
	}

	// 查询 Grafana Hardware
	if dm.grafanaHardware != nil {
		if result, err := dm.queryGrafanaHardware(ctx, req); err == nil {
			results = append(results, result)
		}
	}

	// 查询 VictoriaMetrics vmauth
	if dm.vmauth != nil {
		if result, err := dm.queryVmauth(ctx, req); err == nil {
			results = append(results, result)
		}
	}

	return results, nil
}

func (dm *DatasourceManager) queryGrafanaApp(ctx context.Context, req *QueryRequest) (*QueryResult, error) {
	if dm.grafanaApp == nil {
		return &QueryResult{
			Success: false,
			Error:   "Grafana App datasource not initialized",
			Source:  "grafana-app",
		}, nil
	}

	// 根据查询类型调用不同的方法
	switch req.Type {
	case "metrics":
		return &QueryResult{
			Success: false,
			Error:   "Metrics query not implemented yet",
			Source:  "grafana-app",
		}, nil
	case "logs":
		return &QueryResult{
			Success: false,
			Error:   "Logs query not implemented yet",
			Source:  "grafana-app",
		}, nil
	default:
		return &QueryResult{
			Success: false,
			Error:   fmt.Sprintf("unsupported query type: %s", req.Type),
			Source:  "grafana-app",
		}, nil
	}
}

func (dm *DatasourceManager) queryGrafanaHardware(ctx context.Context, req *QueryRequest) (*QueryResult, error) {
	if dm.grafanaHardware == nil {
		return &QueryResult{
			Success: false,
			Error:   "Grafana Hardware datasource not initialized",
			Source:  "grafana-hardware",
		}, nil
	}

	// 类似 queryGrafanaApp 的逻辑
	switch req.Type {
	case "metrics":
		return &QueryResult{
			Success: false,
			Error:   "Metrics query not implemented yet",
			Source:  "grafana-hardware",
		}, nil
	case "topology":
		return &QueryResult{
			Success: false,
			Error:   "Topology query not implemented yet",
			Source:  "grafana-hardware",
		}, nil
	default:
		return &QueryResult{
			Success: false,
			Error:   fmt.Sprintf("unsupported query type: %s", req.Type),
			Source:  "grafana-hardware",
		}, nil
	}
}

func (dm *DatasourceManager) queryVmauth(ctx context.Context, req *QueryRequest) (*QueryResult, error) {
	if dm.vmauth == nil {
		return &QueryResult{
			Success: false,
			Error:   "VictoriaMetrics vmauth datasource not initialized",
			Source:  "vmauth",
		}, nil
	}

	// vmauth 主要用于查询指标
	if req.Type != "metrics" {
		return &QueryResult{
			Success: false,
			Error:   "vmauth only supports metrics queries",
			Source:  "vmauth",
		}, nil
	}

	data, err := dm.vmauth.Query(ctx, req.Query, req.StartTime, req.EndTime)
	if err != nil {
		return &QueryResult{
			Success: false,
			Error:   err.Error(),
			Source:  "vmauth",
		}, nil
	}

	return &QueryResult{
		Success: true,
		Data:    data,
		Source:  "vmauth",
	}, nil
}

// GetDatasourceStatus 获取所有数据源状态
func (dm *DatasourceManager) GetDatasourceStatus() map[string]interface{} {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	status := make(map[string]interface{})

	if dm.grafanaApp != nil {
		status["grafana-app"] = map[string]interface{}{
			"enabled": true,
			"url":     dm.cfg.Datasources.GrafanaApp.URL,
			"type":    "grafana",
		}
	} else {
		status["grafana-app"] = map[string]interface{}{
			"enabled": false,
		}
	}

	if dm.grafanaHardware != nil {
		status["grafana-hardware"] = map[string]interface{}{
			"enabled": true,
			"url":     dm.cfg.Datasources.GrafanaHardware.URL,
			"type":    "grafana",
		}
	} else {
		status["grafana-hardware"] = map[string]interface{}{
			"enabled": false,
		}
	}

	if dm.vmauth != nil {
		status["vmauth"] = map[string]interface{}{
			"enabled": true,
			"url":     dm.cfg.Datasources.VictoriaMetricsVmauth.URL,
			"type":    "vmauth",
		}
	} else {
		status["vmauth"] = map[string]interface{}{
			"enabled": false,
		}
	}

	return status
}
