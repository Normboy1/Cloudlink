package coordinator

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"cloudnode/agent/election"

	"github.com/gorilla/websocket"
)

type Service struct {
	raftNode    *election.RaftNode
	wsUpgrader  websocket.Upgrader
	connections map[string]*websocket.Conn
	connMutex   sync.RWMutex
	httpServer  *http.Server
	running     bool
}

func NewService(raftNode *election.RaftNode) *Service {
	return &Service{
		raftNode:    raftNode,
		wsUpgrader:  websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }},
		connections: make(map[string]*websocket.Conn),
	}
}

func (s *Service) Start(port string) error {
	if s.running {
		return fmt.Errorf("coordinator service already running")
	}

	mux := http.NewServeMux()
	
	// Root endpoint
	mux.HandleFunc("/", s.handleRoot)
	
	// REST API endpoints
	mux.HandleFunc("/nonce", s.handleNonce)
	mux.HandleFunc("/register-host", s.handleRegisterHost)
	mux.HandleFunc("/heartbeat", s.handleHeartbeat)
	mux.HandleFunc("/hosts", s.handleHosts)
	mux.HandleFunc("/push_chunk_direct", s.handlePushChunk)
	mux.HandleFunc("/cluster/status", s.handleClusterStatus)
	mux.HandleFunc("/cluster/leader", s.handleClusterLeader)
	
	// WebSocket endpoint
	mux.HandleFunc("/ws", s.handleWebSocket)

	s.httpServer = &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	s.running = true
	log.Printf("[coordinator] Starting coordinator service on port %s", port)
	
	go func() {
		if err := s.httpServer.ListenAndServe(); err != http.ErrServerClosed {
			log.Printf("[coordinator] HTTP server error: %v", err)
		}
	}()

	return nil
}

func (s *Service) Stop() error {
	if !s.running {
		return nil
	}

	s.running = false
	
	// Close all WebSocket connections
	s.connMutex.Lock()
	for pubkey, conn := range s.connections {
		conn.Close()
		delete(s.connections, pubkey)
	}
	s.connMutex.Unlock()

	// Shutdown HTTP server
	if s.httpServer != nil {
		return s.httpServer.Close()
	}

	log.Println("[coordinator] Coordinator service stopped")
	return nil
}

func (s *Service) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	
	state := s.raftNode.GetState()
	isLeader := s.raftNode.IsLeader()
	nodeID := s.raftNode.GetNodeID()
	leaderID := s.raftNode.GetLeader()
	
	response := map[string]interface{}{
		"service": "CloudNode Distributed Storage",
		"version": "1.0.0",
		"status": "operational",
		"node_id": nodeID,
		"leader_id": leaderID,
		"is_leader": isLeader,
		"endpoints": map[string]string{
			"GET /": "API documentation",
			"GET /cluster/status": "Cluster status and state",
			"GET /cluster/leader": "Current leader information",
			"GET /hosts": "List of available storage hosts",
			"GET /nonce": "Get authentication nonce",
			"POST /register-host": "Register a storage host",
			"POST /heartbeat": "Send host heartbeat",
			"POST /push_chunk_direct": "Upload a file chunk",
			"WS /ws": "WebSocket connection for storage hosts",
		},
		"cluster": map[string]interface{}{
			"total_hosts": len(state.Hosts),
			"total_chunks": len(state.ChunkIndex),
			"total_files": len(state.FileIndex),
		},
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *Service) handleNonce(w http.ResponseWriter, r *http.Request) {
	nonce := fmt.Sprintf("%d", time.Now().UnixNano())
	json.NewEncoder(w).Encode(map[string]string{"nonce": nonce})
}

func (s *Service) handleRegisterHost(w http.ResponseWriter, r *http.Request) {
	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	pubkey, ok := req["pubkey"].(string)
	if !ok {
		http.Error(w, "Missing pubkey", http.StatusBadRequest)
		return
	}

	// Apply to Raft cluster
	cmd := map[string]interface{}{
		"type":   "register_host",
		"pubkey": pubkey,
	}

	if err := s.raftNode.Apply(cmd); err != nil {
		http.Error(w, fmt.Sprintf("Failed to register: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("[coordinator] Host registered: %s", pubkey)
	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

func (s *Service) handleHeartbeat(w http.ResponseWriter, r *http.Request) {
	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	pubkey, ok := req["pubkey"].(string)
	if !ok {
		http.Error(w, "Missing pubkey", http.StatusBadRequest)
		return
	}

	cmd := map[string]interface{}{
		"type":    "heartbeat",
		"pubkey":  pubkey,
		"metrics": req["metrics"],
	}

	if err := s.raftNode.Apply(cmd); err != nil {
		http.Error(w, fmt.Sprintf("Failed to update heartbeat: %v", err), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

func (s *Service) handleHosts(w http.ResponseWriter, r *http.Request) {
	state := s.raftNode.GetState()
	
	var hosts []map[string]interface{}
	for pubkey, host := range state.Hosts {
		s.connMutex.RLock()
		_, connected := s.connections[pubkey]
		s.connMutex.RUnlock()

		hosts = append(hosts, map[string]interface{}{
			"pubkey":    pubkey,
			"online":    connected && host.Online,
			"lastSeen":  host.LastSeen,
			"metrics":   host.Metrics,
		})
	}

	json.NewEncoder(w).Encode(hosts)
}

func (s *Service) handlePushChunk(w http.ResponseWriter, r *http.Request) {
	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	hostPubkey, ok := req["host_pubkey"].(string)
	if !ok {
		http.Error(w, "Missing host_pubkey", http.StatusBadRequest)
		return
	}

	s.connMutex.RLock()
	conn, exists := s.connections[hostPubkey]
	s.connMutex.RUnlock()

	if !exists {
		http.Error(w, "Host offline", http.StatusServiceUnavailable)
		return
	}

	// Send chunk to host via WebSocket
	message := map[string]interface{}{
		"type":        "store_chunk",
		"chunk_id":    req["chunk_id"],
		"hash":        req["hash"],
		"bytes_b64":   req["bytes_b64"],
		"replication": 1,
	}

	if err := conn.WriteJSON(message); err != nil {
		http.Error(w, "Failed to send to host", http.StatusServiceUnavailable)
		return
	}

	// Record in Raft state
	cmd := map[string]interface{}{
		"type":         "store_chunk",
		"chunk_id":     req["chunk_id"],
		"host_pubkey":  hostPubkey,
	}
	s.raftNode.Apply(cmd)

	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

func (s *Service) handleClusterStatus(w http.ResponseWriter, r *http.Request) {
	status := map[string]interface{}{
		"is_leader": s.raftNode.IsLeader(),
		"leader_id": s.raftNode.GetLeader(),
		"node_id":   s.raftNode.GetNodeID(),
		"state":     s.raftNode.GetState(),
	}
	json.NewEncoder(w).Encode(status)
}

func (s *Service) handleClusterLeader(w http.ResponseWriter, r *http.Request) {
	leader := map[string]interface{}{
		"leader_id": s.raftNode.GetLeader(),
		"is_local":  s.raftNode.IsLeader(),
	}
	json.NewEncoder(w).Encode(leader)
}

func (s *Service) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	hostPubkey := r.URL.Query().Get("host")
	if hostPubkey == "" {
		http.Error(w, "Missing host parameter", http.StatusBadRequest)
		return
	}

	conn, err := s.wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[coordinator] WebSocket upgrade failed: %v", err)
		return
	}

	s.connMutex.Lock()
	s.connections[hostPubkey] = conn
	s.connMutex.Unlock()

	log.Printf("[coordinator] WebSocket connected: %s", hostPubkey)

	// Handle messages from agent
	go func() {
		defer func() {
			s.connMutex.Lock()
			delete(s.connections, hostPubkey)
			s.connMutex.Unlock()
			conn.Close()
		}()

		for {
			var msg map[string]interface{}
			if err := conn.ReadJSON(&msg); err != nil {
				log.Printf("[coordinator] WebSocket read error: %v", err)
				break
			}

			log.Printf("[coordinator] Message from %s: %v", hostPubkey, msg)
			
			if msg["type"] == "stored" {
				log.Printf("[coordinator] Chunk %s stored successfully", msg["chunk_id"])
			}
		}
	}()
}
