package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/genyin/genyin/internal/pkg/config"
	"go.uber.org/zap"
)

type GrafanaService struct {
	cfg    *config.Config
	client *http.Client
}

func NewGrafanaService(cfg *config.Config) *GrafanaService {
	return &GrafanaService{
		cfg: cfg,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type DataSource struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	URL  string `json:"url"`
}

func (s *GrafanaService) ListDataSources(ctx context.Context) ([]DataSource, error) {
	fullURL := fmt.Sprintf("%s/api/datasources", s.cfg.Datasources.GrafanaApp.URL)

	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}

	if s.cfg.Datasources.GrafanaApp.APIKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", s.cfg.Datasources.GrafanaApp.APIKey))
	}

	resp, err := s.client.Do(req)
	if err != nil {
		zap.L().Error("Failed to list Grafana datasources", zap.Error(err))
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var datasources []DataSource
	if err := json.Unmarshal(body, &datasources); err != nil {
		return nil, err
	}

	return datasources, nil
}

func (s *GrafanaService) CreateDataSource(ctx context.Context, ds *DataSource) (*DataSource, error) {
	return nil, fmt.Errorf("CreateDataSource not implemented")
}

func (s *GrafanaService) DeleteDataSource(ctx context.Context, id int) error {
	return fmt.Errorf("DeleteDataSource not implemented")
}
