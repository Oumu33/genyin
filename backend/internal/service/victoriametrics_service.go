package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/genyin/genyin/internal/pkg/config"
	"go.uber.org/zap"
)

type VictoriaMetricsService struct {
	cfg    *config.VmauthConfig
	client *http.Client
}

func NewVictoriaMetricsService(cfg *config.VmauthConfig) *VictoriaMetricsService {
	return &VictoriaMetricsService{
		cfg: cfg,
		client: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

// Query 查询 VictoriaMetrics 数据
func (vms *VictoriaMetricsService) Query(ctx context.Context, query, startTime, endTime string) (interface{}, error) {
	url := fmt.Sprintf("%s/api/v1/query_range?query=%s&start=%s&end=%s&step=60",
		vms.cfg.URL, query, startTime, endTime)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 添加认证信息
	if vms.cfg.Auth.Username != "" && vms.cfg.Auth.Password != "" {
		req.SetBasicAuth(vms.cfg.Auth.Username, vms.cfg.Auth.Password)
	}

	resp, err := vms.client.Do(req)
	if err != nil {
		zap.L().Error("Failed to query VictoriaMetrics", zap.Error(err))
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// QueryInstant 查询即时值
func (vms *VictoriaMetricsService) QueryInstant(ctx context.Context, query, time string) (interface{}, error) {
	url := fmt.Sprintf("%s/api/v1/query?query=%s&time=%s",
		vms.cfg.URL, query, time)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 添加认证信息
	if vms.cfg.Auth.Username != "" && vms.cfg.Auth.Password != "" {
		req.SetBasicAuth(vms.cfg.Auth.Username, vms.cfg.Auth.Password)
	}

	resp, err := vms.client.Do(req)
	if err != nil {
		zap.L().Error("Failed to query VictoriaMetrics instant", zap.Error(err))
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// GetSeries 获取时序数据
func (vms *VictoriaMetricsService) GetSeries(ctx context.Context, match []string, startTime, endTime string) (interface{}, error) {
	url := fmt.Sprintf("%s/api/v1/series?start=%s&end=%s",
		vms.cfg.URL, startTime, endTime)

	for _, m := range match {
		url += fmt.Sprintf("&match[]=%s", m)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 添加认证信息
	if vms.cfg.Auth.Username != "" && vms.cfg.Auth.Password != "" {
		req.SetBasicAuth(vms.cfg.Auth.Username, vms.cfg.Auth.Password)
	}

	resp, err := vms.client.Do(req)
	if err != nil {
		zap.L().Error("Failed to get series", zap.Error(err))
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result, nil
}