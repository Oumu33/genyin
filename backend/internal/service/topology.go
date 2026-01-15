package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/genyin/genyin/internal/model"
	"github.com/genyin/genyin/internal/pkg/config"
	"go.uber.org/zap"
)

type TopologyService struct {
	cfg       *config.Config
	devices   map[string]*model.Device
	connections map[string]*model.Connection
	mu        sync.RWMutex
}

func NewTopologyService(cfg *config.Config) *TopologyService {
	return &TopologyService{
		cfg:         cfg,
		devices:     make(map[string]*model.Device),
		connections: make(map[string]*model.Connection),
	}
}

func (s *TopologyService) GetGraph(ctx context.Context) (*model.TopologyGraph, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	nodes := make([]model.Device, 0, len(s.devices))
	for _, device := range s.devices {
		nodes = append(nodes, *device)
	}

	edges := make([]model.Connection, 0, len(s.connections))
	for _, conn := range s.connections {
		edges = append(edges, *conn)
	}

	return &model.TopologyGraph{
		Nodes:     nodes,
		Edges:     edges,
		UpdatedAt: time.Now(),
	}, nil
}

func (s *TopologyService) GetDevices(ctx context.Context) ([]model.Device, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	devices := make([]model.Device, 0, len(s.devices))
	for _, device := range s.devices {
		devices = append(devices, *device)
	}

	return devices, nil
}

func (s *TopologyService) GetConnections(ctx context.Context) ([]model.Connection, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	connections := make([]model.Connection, 0, len(s.connections))
	for _, conn := range s.connections {
		connections = append(connections, *conn)
	}

	return connections, nil
}

func (s *TopologyService) Discover(ctx context.Context, req *model.TopologyDiscoveryRequest) (*model.TopologyDiscoveryResult, error) {
	startTime := time.Now()

	if req.AutoDiscover {
		// 自动发现设备
		if err := s.autoDiscoverDevices(ctx, req); err != nil {
			return nil, err
		}
	}

	// 构建拓扑连接
	if err := s.buildTopology(ctx); err != nil {
		return nil, err
	}

	s.mu.RLock()
	deviceCount := len(s.devices)
	connCount := len(s.connections)
	s.mu.RUnlock()

	duration := time.Since(startTime)

	return &model.TopologyDiscoveryResult{
		Success:          true,
		DevicesFound:     deviceCount,
		ConnectionsFound: connCount,
		Duration:         duration,
		Message:          fmt.Sprintf("Discovered %d devices and %d connections in %v", deviceCount, connCount, duration),
	}, nil
}

func (s *TopologyService) autoDiscoverDevices(ctx context.Context, req *model.TopologyDiscoveryRequest) error {
	// 这里实现自动发现逻辑
	// 可以通过 SNMP, LLDP, CDP 等协议发现设备
	// 暂时返回模拟数据

	zap.L().Info("Auto-discovering devices...")

	// 模拟发现一些设备
	exampleDevices := []*model.Device{
		{
			ID:       "device-001",
			Name:     "Core-Switch-01",
			Type:     "switch",
			Tier:     "core",
			IP:       "192.168.1.1",
			Location: "DC1-Core",
			Status:   "online",
			Labels: map[string]string{
				"vendor": "Cisco",
				"model":  "Catalyst 9500",
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:       "device-002",
			Name:     "Access-Switch-01",
			Type:     "switch",
			Tier:     "access",
			IP:       "192.168.1.101",
			Location: "DC1-Rack-A01",
			Status:   "online",
			Labels: map[string]string{
				"vendor": "Cisco",
				"model":  "Catalyst 2960",
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:       "device-003",
			Name:     "Server-01",
			Type:     "server",
			Tier:     "access",
			IP:       "192.168.1.201",
			Location: "DC1-Rack-A01",
			Status:   "online",
			Labels: map[string]string{
				"os":      "Linux",
				"service": "web",
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	s.mu.Lock()
	for _, device := range exampleDevices {
		s.devices[device.ID] = device
	}
	s.mu.Unlock()

	zap.L().Info(fmt.Sprintf("Discovered %d devices", len(exampleDevices)))

	return nil
}

func (s *TopologyService) buildTopology(ctx context.Context) error {
	// 这里实现拓扑构建逻辑
	// 基于 LLDP/CDP 信息构建设备连接关系

	s.mu.Lock()
	defer s.mu.Unlock()

	// 模拟创建一些连接
	exampleConnections := []*model.Connection{
		{
			ID:         "conn-001",
			SourceID:   "device-002",
			TargetID:   "device-001",
			SourcePort: "Gi0/1",
			TargetPort: "Gi0/1",
			Bandwidth:  "10Gbps",
			Status:     "up",
			CreatedAt:  time.Now(),
		},
		{
			ID:         "conn-002",
			SourceID:   "device-003",
			TargetID:   "device-002",
			SourcePort: "eth0",
			TargetPort: "Gi0/2",
			Bandwidth:  "1Gbps",
			Status:     "up",
			CreatedAt:  time.Now(),
		},
	}

	for _, conn := range exampleConnections {
		s.connections[conn.ID] = conn
	}

	zap.L().Info(fmt.Sprintf("Built %d connections", len(exampleConnections)))

	return nil
}

func (s *TopologyService) GetDeviceByID(ctx context.Context, id string) (*model.Device, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	device, exists := s.devices[id]
	if !exists {
		return nil, fmt.Errorf("device not found: %s", id)
	}

	return device, nil
}

func (s *TopologyService) GetDeviceConnections(ctx context.Context, deviceID string) ([]model.Connection, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	connections := make([]model.Connection, 0)
	for _, conn := range s.connections {
		if conn.SourceID == deviceID || conn.TargetID == deviceID {
			connections = append(connections, *conn)
		}
	}

	return connections, nil
}