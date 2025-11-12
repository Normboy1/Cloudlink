package loadbalancer

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"time"

	"cloudnode/monitoring"
)

type LoadBalancer struct {
	nodes       []*Node
	current     int
	mutex       sync.RWMutex
	healthCheck *monitoring.HealthChecker
}

type Node struct {
	URL       *url.URL
	Proxy     *httputil.ReverseProxy
	Healthy   bool
	IsLeader  bool
	LastCheck time.Time
}

func NewLoadBalancer(nodeAddresses []string) *LoadBalancer {
	lb := &LoadBalancer{
		nodes:       make([]*Node, 0, len(nodeAddresses)),
		healthCheck: monitoring.NewHealthChecker(nodeAddresses),
	}

	for _, addr := range nodeAddresses {
		nodeURL, err := url.Parse(fmt.Sprintf("http://%s", addr))
		if err != nil {
			log.Printf("[lb] Invalid node address %s: %v", addr, err)
			continue
		}

		node := &Node{
			URL:     nodeURL,
			Proxy:   httputil.NewSingleHostReverseProxy(nodeURL),
			Healthy: true,
		}

		lb.nodes = append(lb.nodes, node)
	}

	// Start health monitoring
	lb.startHealthMonitoring()

	return lb
}

func (lb *LoadBalancer) startHealthMonitoring() {
	lb.healthCheck.StartMonitoring(10*time.Second, func(health *monitoring.ClusterHealth) {
		lb.updateNodeHealth(health)
	})
}

func (lb *LoadBalancer) updateNodeHealth(health *monitoring.ClusterHealth) {
	lb.mutex.Lock()
	defer lb.mutex.Unlock()

	// Create a map for quick lookup
	statusMap := make(map[string]*monitoring.NodeStatus)
	for i := range health.Nodes {
		status := &health.Nodes[i]
		statusMap[status.Address] = status
	}

	// Update node health
	for _, node := range lb.nodes {
		addr := node.URL.Host
		if status, exists := statusMap[addr]; exists {
			node.Healthy = status.Online
			node.IsLeader = status.IsLeader
			node.LastCheck = time.Now()
		} else {
			node.Healthy = false
			node.IsLeader = false
		}
	}
}

func (lb *LoadBalancer) getHealthyNodes() []*Node {
	lb.mutex.RLock()
	defer lb.mutex.RUnlock()

	var healthy []*Node
	for _, node := range lb.nodes {
		if node.Healthy {
			healthy = append(healthy, node)
		}
	}
	return healthy
}

func (lb *LoadBalancer) getLeaderNode() *Node {
	lb.mutex.RLock()
	defer lb.mutex.RUnlock()

	for _, node := range lb.nodes {
		if node.Healthy && node.IsLeader {
			return node
		}
	}
	return nil
}

// Route requests based on type
func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Write operations should go to leader
	if r.Method == "POST" || r.Method == "PUT" || r.Method == "DELETE" {
		lb.routeToLeader(w, r)
		return
	}

	// Read operations can go to any healthy node
	lb.routeRoundRobin(w, r)
}

func (lb *LoadBalancer) routeToLeader(w http.ResponseWriter, r *http.Request) {
	leader := lb.getLeaderNode()
	if leader == nil {
		http.Error(w, "No leader available", http.StatusServiceUnavailable)
		return
	}

	log.Printf("[lb] Routing %s %s to leader: %s", r.Method, r.URL.Path, leader.URL.Host)
	leader.Proxy.ServeHTTP(w, r)
}

func (lb *LoadBalancer) routeRoundRobin(w http.ResponseWriter, r *http.Request) {
	healthy := lb.getHealthyNodes()
	if len(healthy) == 0 {
		http.Error(w, "No healthy nodes available", http.StatusServiceUnavailable)
		return
	}

	// Round-robin selection
	lb.mutex.Lock()
	node := healthy[lb.current%len(healthy)]
	lb.current++
	lb.mutex.Unlock()

	log.Printf("[lb] Routing %s %s to node: %s", r.Method, r.URL.Path, node.URL.Host)
	node.Proxy.ServeHTTP(w, r)
}

// Health check endpoint for the load balancer itself
func (lb *LoadBalancer) HealthHandler(w http.ResponseWriter, r *http.Request) {
	health := lb.healthCheck.CheckClusterHealth()
	w.Header().Set("Content-Type", "application/json")
	
	if !health.Healthy {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	
	json.NewEncoder(w).Encode(health)
}

// Metrics endpoint
func (lb *LoadBalancer) MetricsHandler(w http.ResponseWriter, r *http.Request) {
	metrics := lb.healthCheck.GetMetrics()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

func (lb *LoadBalancer) Start(port string) error {
	mux := http.NewServeMux()
	
	// Load balancer endpoints
	mux.HandleFunc("/health", lb.HealthHandler)
	mux.HandleFunc("/metrics", lb.MetricsHandler)
	
	// Proxy all other requests
	mux.HandleFunc("/", lb.ServeHTTP)

	log.Printf("[lb] Starting load balancer on port %s", port)
	log.Printf("[lb] Proxying to %d nodes", len(lb.nodes))
	
	return http.ListenAndServe(":"+port, mux)
}
