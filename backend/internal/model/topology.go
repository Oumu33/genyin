package model

import "time"

type Device struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Type        string            `json:"type"` // switch, router, server, firewall
	Tier        string            `json:"tier"` // core, aggregation, access
	IP          string            `json:"ip"`
	Location    string            `json:"location"`
	Status      string            `json:"status"` // online, offline, degraded
	Labels      map[string]string `json:"labels"`
	Metadata    map[string]string `json:"metadata"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type Connection struct {
	ID          string            `json:"id"`
	SourceID    string            `json:"source_id"`
	TargetID    string            `json:"target_id"`
	SourcePort  string            `json:"source_port"`
	TargetPort  string            `json:"target_port"`
	Bandwidth   string            `json:"bandwidth"`
	Status      string            `json:"status"`
	Labels      map[string]string `json:"labels"`
	CreatedAt   time.Time         `json:"created_at"`
}

type TopologyGraph struct {
	Nodes      []Device      `json:"nodes"`
	Edges      []Connection  `json:"edges"`
	UpdatedAt  time.Time     `json:"updated_at"`
}

type TopologyDiscoveryRequest struct {
	AutoDiscover bool     `json:"auto_discover"`
	Protocols   []string `json:"protocols"` // lldp, cdp, ndp, lnp
	IPRanges    []string `json:"ip_ranges"`
}

type TopologyDiscoveryResult struct {
	Success     bool       `json:"success"`
	DevicesFound int       `json:"devices_found"`
	ConnectionsFound int   `json:"connections_found"`
	Duration    time.Duration `json:"duration"`
	Message     string     `json:"message"`
}