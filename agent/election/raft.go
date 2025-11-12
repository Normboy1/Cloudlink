package election

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/hashicorp/raft"
	raftboltdb "github.com/hashicorp/raft-boltdb"
)

// CoordinatorState represents the replicated state
type CoordinatorState struct {
	Hosts      map[string]*Host      `json:"hosts"`
	ChunkIndex map[string][]string   `json:"chunk_index"`
	FileIndex  map[string]*FileInfo  `json:"file_index"`
	Term       uint64                `json:"term"`
}

type Host struct {
	Pubkey    string                 `json:"pubkey"`
	Online    bool                   `json:"online"`
	LastSeen  int64                  `json:"last_seen"`
	Metrics   map[string]interface{} `json:"metrics"`
}

type FileInfo struct {
	ID       string `json:"id"`
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
	Chunks   []string `json:"chunks"`
}

// FSM implements the Raft finite state machine
type FSM struct {
	state *CoordinatorState
}

func NewFSM() *FSM {
	return &FSM{
		state: &CoordinatorState{
			Hosts:      make(map[string]*Host),
			ChunkIndex: make(map[string][]string),
			FileIndex:  make(map[string]*FileInfo),
		},
	}
}

func (f *FSM) Apply(log *raft.Log) interface{} {
	var cmd map[string]interface{}
	if err := json.Unmarshal(log.Data, &cmd); err != nil {
		return fmt.Errorf("failed to unmarshal command: %v", err)
	}

	switch cmd["type"] {
	case "register_host":
		pubkey := cmd["pubkey"].(string)
		f.state.Hosts[pubkey] = &Host{
			Pubkey:   pubkey,
			Online:   true,
			LastSeen: time.Now().Unix(),
			Metrics:  make(map[string]interface{}),
		}
	case "heartbeat":
		pubkey := cmd["pubkey"].(string)
		if host, exists := f.state.Hosts[pubkey]; exists {
			host.LastSeen = time.Now().Unix()
			host.Online = true
			if metrics, ok := cmd["metrics"].(map[string]interface{}); ok {
				host.Metrics = metrics
			}
		}
	case "store_chunk":
		chunkID := cmd["chunk_id"].(string)
		hostPubkey := cmd["host_pubkey"].(string)
		if _, exists := f.state.ChunkIndex[chunkID]; !exists {
			f.state.ChunkIndex[chunkID] = []string{}
		}
		f.state.ChunkIndex[chunkID] = append(f.state.ChunkIndex[chunkID], hostPubkey)
	}

	return nil
}

func (f *FSM) Snapshot() (raft.FSMSnapshot, error) {
	return &FSMSnapshot{state: f.state}, nil
}

func (f *FSM) Restore(snapshot io.ReadCloser) error {
	defer snapshot.Close()
	var state CoordinatorState
	if err := json.NewDecoder(snapshot).Decode(&state); err != nil {
		return err
	}
	f.state = &state
	return nil
}

func (f *FSM) GetState() *CoordinatorState {
	return f.state
}

// FSMSnapshot implements raft.FSMSnapshot
type FSMSnapshot struct {
	state *CoordinatorState
}

func (s *FSMSnapshot) Persist(sink raft.SnapshotSink) error {
	defer sink.Close()
	return json.NewEncoder(sink).Encode(s.state)
}

func (s *FSMSnapshot) Release() {}

// RaftNode represents a Raft consensus node
type RaftNode struct {
	raft      *raft.Raft
	fsm       *FSM
	transport *raft.NetworkTransport
	config    *raft.Config
	dataDir   string
}

func NewRaftNode(nodeID, bindAddr, dataDir string, peers []string) (*RaftNode, error) {
	config := raft.DefaultConfig()
	config.LocalID = raft.ServerID(nodeID)
	config.HeartbeatTimeout = 1000 * time.Millisecond
	config.ElectionTimeout = 1000 * time.Millisecond
	config.LeaderLeaseTimeout = 500 * time.Millisecond
	config.CommitTimeout = 50 * time.Millisecond

	// Create data directory
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return nil, err
	}

	// Create FSM
	fsm := NewFSM()

	// Create transport
	addr, err := net.ResolveTCPAddr("tcp", bindAddr)
	if err != nil {
		return nil, err
	}
	transport, err := raft.NewTCPTransport(bindAddr, addr, 3, 10*time.Second, os.Stderr)
	if err != nil {
		return nil, err
	}

	// Create log store
	logStore, err := raftboltdb.NewBoltStore(filepath.Join(dataDir, "raft-log.bolt"))
	if err != nil {
		return nil, err
	}

	// Create stable store
	stableStore, err := raftboltdb.NewBoltStore(filepath.Join(dataDir, "raft-stable.bolt"))
	if err != nil {
		return nil, err
	}

	// Create snapshot store
	snapshotStore, err := raft.NewFileSnapshotStore(dataDir, 2, os.Stderr)
	if err != nil {
		return nil, err
	}

	// Create Raft instance
	r, err := raft.NewRaft(config, fsm, logStore, stableStore, snapshotStore, transport)
	if err != nil {
		return nil, err
	}

	node := &RaftNode{
		raft:      r,
		fsm:       fsm,
		transport: transport,
		config:    config,
		dataDir:   dataDir,
	}

	// Bootstrap cluster if this is the first node
	if len(peers) == 0 {
		configuration := raft.Configuration{
			Servers: []raft.Server{
				{
					ID:      config.LocalID,
					Address: transport.LocalAddr(),
				},
			},
		}
		r.BootstrapCluster(configuration)
	} else {
		// Join existing cluster
		node.JoinCluster(peers)
	}

	return node, nil
}

func (rn *RaftNode) JoinCluster(peers []string) error {
	for _, peer := range peers {
		future := rn.raft.AddVoter(raft.ServerID(peer), raft.ServerAddress(peer), 0, 0)
		if err := future.Error(); err != nil {
			return fmt.Errorf("failed to add voter %s: %v", peer, err)
		}
	}
	return nil
}

func (rn *RaftNode) IsLeader() bool {
	return rn.raft.State() == raft.Leader
}

func (rn *RaftNode) GetLeader() string {
	_, leader := rn.raft.LeaderWithID()
	return string(leader)
}

func (rn *RaftNode) Apply(cmd map[string]interface{}) error {
	if !rn.IsLeader() {
		return fmt.Errorf("not the leader")
	}

	data, err := json.Marshal(cmd)
	if err != nil {
		return err
	}

	future := rn.raft.Apply(data, 5*time.Second)
	return future.Error()
}

func (rn *RaftNode) GetState() *CoordinatorState {
	return rn.fsm.GetState()
}

func (rn *RaftNode) GetNodeID() string {
	return string(rn.config.LocalID)
}

func (rn *RaftNode) Shutdown() error {
	return rn.raft.Shutdown().Error()
}
