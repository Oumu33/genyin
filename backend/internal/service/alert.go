package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/genyin/genyin/internal/model"
	"github.com/genyin/genyin/internal/pkg/config"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AlertService struct {
	cfg    *config.Config
	alerts map[string]*model.Alert
	rules  map[string]*model.AlertRule
	mu     sync.RWMutex
}

func NewAlertService(cfg *config.Config) *AlertService {
	return &AlertService{
		cfg:    cfg,
		alerts: make(map[string]*model.Alert),
		rules:  make(map[string]*model.AlertRule),
	}
}

func (s *AlertService) List(ctx context.Context, status string) (*model.AlertListResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	alerts := make([]model.Alert, 0)
	for _, alert := range s.alerts {
		if status == "" || alert.Status == status {
			alerts = append(alerts, *alert)
		}
	}

	return &model.AlertListResponse{
		Alerts: alerts,
		Total:  len(alerts),
	}, nil
}

func (s *AlertService) Get(ctx context.Context, id string) (*model.Alert, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	alert, exists := s.alerts[id]
	if !exists {
		return nil, fmt.Errorf("alert not found: %s", id)
	}

	return alert, nil
}

func (s *AlertService) Create(ctx context.Context, req *model.CreateAlertRequest) (*model.Alert, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := uuid.New().String()
	now := time.Now()

	alert := &model.Alert{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		Severity:    req.Severity,
		Status:      "firing",
		Labels:      req.Labels,
		Annotations: req.Annotations,
		StartsAt:    now,
		EndsAt:      now.Add(24 * time.Hour),
		UpdatedAt:   now,
		Fingerprint: generateAlertFingerprint(req.Name, req.Labels),
	}

	s.alerts[id] = alert

	zap.L().Info("Alert created", zap.String("alert_id", id), zap.String("name", req.Name))

	return alert, nil
}

func (s *AlertService) Update(ctx context.Context, id string, req *model.UpdateAlertRequest) (*model.Alert, error) {
	s.mu.Lock()
	defer s.mu.RUnlock()

	alert, exists := s.alerts[id]
	if !exists {
		return nil, fmt.Errorf("alert not found: %s", id)
	}

	if req.Name != "" {
		alert.Name = req.Name
	}
	if req.Description != "" {
		alert.Description = req.Description
	}
	if req.Severity != "" {
		alert.Severity = req.Severity
	}
	if req.Labels != nil {
		alert.Labels = req.Labels
	}
	if req.Annotations != nil {
		alert.Annotations = req.Annotations
	}
	if req.Enabled != nil {
		if *req.Enabled {
			alert.Status = "firing"
		} else {
			alert.Status = "silenced"
		}
	}

	alert.UpdatedAt = time.Now()

	zap.L().Info("Alert updated", zap.String("alert_id", id))

	return alert, nil
}

func (s *AlertService) Delete(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.alerts[id]; !exists {
		return fmt.Errorf("alert not found: %s", id)
	}

	delete(s.alerts, id)

	zap.L().Info("Alert deleted", zap.String("alert_id", id))

	return nil
}

func (s *AlertService) Resolve(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	alert, exists := s.alerts[id]
	if !exists {
		return fmt.Errorf("alert not found: %s", id)
	}

	alert.Status = "resolved"
	alert.EndsAt = time.Now()
	alert.UpdatedAt = time.Now()

	zap.L().Info("Alert resolved", zap.String("alert_id", id))

	return nil
}

func generateAlertFingerprint(name string, labels map[string]string) string {
	// 简单的指纹生成逻辑
	// 实际应用中应该使用更可靠的哈希算法
	return fmt.Sprintf("%s-%d", name, len(labels))
}