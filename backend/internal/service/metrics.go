package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/genyin/genyin/internal/model"
	"github.com/genyin/genyin/internal/pkg/config"
	"go.uber.org/zap"
)

type MetricsService struct {
	cfg *config.Config
	client *http.Client
}

func NewMetricsService(cfg *config.Config) *MetricsService {
	return &MetricsService{
		cfg: cfg,
		client: &http.Client{
		},
	}
}

func (s *MetricsService) Query(ctx context.Context, req *model.MetricQuery) (*model.MetricData, error) {
	params := url.Values{}
	params.Set("query", req.Query)
	params.Set("start", fmt.Sprintf("%d", req.Start.Unix()))
	params.Set("end", fmt.Sprintf("%d", req.End.Unix()))

	if req.Step > 0 {
		params.Set("step", fmt.Sprintf("%.0f", req.Step.Seconds()))
	}

	fullURL := fmt.Sprintf("%s/api/v1/query_range?%s", s.cfg.Datasources.VictoriaMetricsVmauth.URL, params.Encode())

	httpReq, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		zap.L().Error("Failed to create metrics query request", zap.Error(err))
		return nil, err
	}

	resp, err := s.client.Do(httpReq)
	if err != nil {
		zap.L().Error("Failed to query metrics", zap.Error(err))
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		zap.L().Error("Failed to read metrics response", zap.Error(err))
		return nil, err
	}

	var result model.MetricData
	if err := json.Unmarshal(body, &result); err != nil {
		zap.L().Error("Failed to parse metrics response", zap.Error(err))
		return nil, err
	}

	return &result, nil
}

func (s *MetricsService) QueryRange(ctx context.Context, req *model.MetricQuery) (*model.MetricData, error) {
	return s.Query(ctx, req)
}

func (s *MetricsService) Labels(ctx context.Context, name string) ([]string, error) {
	fullURL := fmt.Sprintf("%s/api/v1/labels/%s", s.cfg.Datasources.VictoriaMetricsVmauth.URL, name)

	httpReq, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result model.LabelResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result.Data, nil
}

func (s *MetricsService) Series(ctx context.Context, match []string, start, end time.Time) ([]map[string]interface{}, error) {
	params := url.Values{}
	for _, m := range match {
		params.Add("match[]", m)
	}
	params.Set("start", fmt.Sprintf("%d", start.Unix()))
	params.Set("end", fmt.Sprintf("%d", end.Unix()))

	fullURL := fmt.Sprintf("%s/api/v1/series?%s", s.cfg.Datasources.VictoriaMetricsVmauth.URL, params.Encode())

	httpReq, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result model.SeriesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result.Data, nil
}

func (s *MetricsService) Analyze(ctx context.Context, req *model.MetricAnalysisRequest) (*model.MetricAnalysisResult, error) {
	// 查询指标数据
	metricReq := &model.MetricQuery{
		Query: req.Query,
		Start: req.StartTime,
		End:   req.EndTime,
		Step:  time.Minute,
	}

	data, err := s.Query(ctx, metricReq)
	if err != nil {
		return nil, err
	}

	result := &model.MetricAnalysisResult{
		AnomalyDetected: false,
		AnomalyPoints:   []model.Anomaly{},
		Summary: model.Summary{
			Trend: "stable",
		},
	}

	if len(data.Data) == 0 {
		return result, nil
	}

	// 分析数据点
	values := make([]float64, 0)
	for _, resultItem := range data.Data {
		for _, value := range resultItem.Values {
			if len(value) >= 2 {
				if timestamp, ok := value[0].(float64); ok {
					if val, ok := value[1].(string); ok {
						var v float64
						if _, err := fmt.Sscanf(val, "%f", &v); err == nil {
							values = append(values, v)

							// 检查异常
							if req.Threshold > 0 && v > req.Threshold {
								result.AnomalyDetected = true
								result.AnomalyPoints = append(result.AnomalyPoints, model.Anomaly{
									Timestamp: time.Unix(int64(timestamp), 0),
									Value:     v,
									Severity:  "critical",
									Labels:    resultItem.Metric,
								})
							}
						}
					}
				}
			}
		}
	}

	// 计算统计信息
	if len(values) > 0 {
		sum := 0.0
		min := values[0]
		max := values[0]

		for _, v := range values {
			sum += v
			if v < min {
				min = v
			}
			if v > max {
				max = v
			}
		}

		result.Summary.Average = sum / float64(len(values))
		result.Summary.Maximum = max
		result.Summary.Minimum = min
		result.Summary.Count = len(values)

		// 计算趋势
		if len(values) > 1 {
			changeRate := (values[len(values)-1] - values[0]) / values[0] * 100
			result.Summary.ChangeRate = changeRate

			if changeRate > 5 {
				result.Summary.Trend = "up"
			} else if changeRate < -5 {
				result.Summary.Trend = "down"
			}
		}
	}

	return result, nil
}