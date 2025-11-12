package monitoring

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type ClusterHealth struct {
	Nodes       []NodeStatus `json:"nodes"`
	LeaderID    string       `json:"leader_id"`
	Healthy     bool         `json:"healthy"`
	TotalNodes  int          `json:"total_nodes"`
	OnlineNodes int          `json:"online_nodes"`
	Timestamp   time.Time    `json:"timestamp"`
}

type NodeStatus struct {
	ID        string    `json:"id"`
	Address   string    `json:"address"`
	IsLeader  bool      `json:"is_leader"`
	Online    bool      `json:"online"`
	LastSeen  time.Time `json:"last_seen"`
	Error     string    `json:"error,omitempty"`
}

type HealthChecker struct {
	nodes []string
}

func NewHealthChecker(nodeAddresses []string) *HealthChecker {
	return &HealthChecker{
		nodes: nodeAddresses,
	}
}

func (hc *HealthChecker) CheckClusterHealth() *ClusterHealth {
	health := &ClusterHealth{
		Nodes:     make([]NodeStatus, 0, len(hc.nodes)),
		Timestamp: time.Now(),
	}

	var leaderID string
	onlineCount := 0

	for _, nodeAddr := range hc.nodes {
		status := hc.checkNodeStatus(nodeAddr)
		health.Nodes = append(health.Nodes, status)

		if status.Online {
			onlineCount++
			if status.IsLeader {
				leaderID = status.ID
			}
		}
	}

	health.TotalNodes = len(hc.nodes)
	health.OnlineNodes = onlineCount
	health.LeaderID = leaderID
	health.Healthy = onlineCount > len(hc.nodes)/2 && leaderID != ""

	return health
}

func (hc *HealthChecker) checkNodeStatus(address string) NodeStatus {
	status := NodeStatus{
		Address:  address,
		LastSeen: time.Now(),
	}

	// Check cluster status endpoint
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://%s/cluster/status", address))
	if err != nil {
		status.Error = err.Error()
		return status
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		status.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
		return status
	}

	var clusterStatus map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&clusterStatus); err != nil {
		status.Error = fmt.Sprintf("decode error: %v", err)
		return status
	}

	status.Online = true
	status.ID = clusterStatus["node_id"].(string)
	status.IsLeader = clusterStatus["is_leader"].(bool)

	return status
}

func (hc *HealthChecker) StartMonitoring(interval time.Duration, callback func(*ClusterHealth)) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			health := hc.CheckClusterHealth()
			callback(health)
		}
	}()
}

// Metrics for monitoring systems
type Metrics struct {
	ClusterSize     int     `json:"cluster_size"`
	OnlineNodes     int     `json:"online_nodes"`
	HealthyRatio    float64 `json:"healthy_ratio"`
	HasLeader       bool    `json:"has_leader"`
	LeaderUptime    int64   `json:"leader_uptime_seconds"`
	TotalChunks     int64   `json:"total_chunks"`
	TotalStorage    int64   `json:"total_storage_bytes"`
	ReplicationFactor int   `json:"replication_factor"`
}

func (hc *HealthChecker) GetMetrics() *Metrics {
	health := hc.CheckClusterHealth()
	
	metrics := &Metrics{
		ClusterSize:   health.TotalNodes,
		OnlineNodes:   health.OnlineNodes,
		HealthyRatio:  float64(health.OnlineNodes) / float64(health.TotalNodes),
		HasLeader:     health.LeaderID != "",
	}

	return metrics
}
