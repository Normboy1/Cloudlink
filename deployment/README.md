# CloudNode Multi-Machine Deployment

## 🌐 Network Setup

### Prerequisites
- 3+ machines on same network
- Go 1.20+ installed on each machine
- Firewall ports open: 7000-7002 (Raft), 8080 (HTTP)

## 📋 Deployment Steps

### 1. Build Binaries
```bash
# On development machine
cd agent/
./build_mac.sh     # For macOS
./build_win.ps1    # For Windows
./build_linux.sh   # For Linux (create this)
```

### 2. Machine Configuration

**Machine 1 (Bootstrap Node):**
```json
{
  "enable_election": true,
  "node_id": "node-machine1",
  "raft_bind_addr": "192.168.1.10:7000",
  "raft_data_dir": "/opt/cloudnode/raft",
  "peers": [],
  "coordinator_port": "8080",
  "enable_storage": true,
  "chunk_dir": "/opt/cloudnode/chunks"
}
```

**Machine 2:**
```json
{
  "enable_election": true,
  "node_id": "node-machine2", 
  "raft_bind_addr": "192.168.1.11:7000",
  "raft_data_dir": "/opt/cloudnode/raft",
  "peers": ["192.168.1.10:7000"],
  "coordinator_port": "8080",
  "enable_storage": true,
  "chunk_dir": "/opt/cloudnode/chunks"
}
```

**Machine 3:**
```json
{
  "enable_election": true,
  "node_id": "node-machine3",
  "raft_bind_addr": "192.168.1.12:7000", 
  "raft_data_dir": "/opt/cloudnode/raft",
  "peers": ["192.168.1.10:7000", "192.168.1.11:7000"],
  "coordinator_port": "8080",
  "enable_storage": true,
  "chunk_dir": "/opt/cloudnode/chunks"
}
```

### 3. Start Sequence
```bash
# Start bootstrap node first
./cloudnode-agent-macos

# Wait 10 seconds, then start other nodes
./cloudnode-agent-macos  # On machine 2
./cloudnode-agent-macos  # On machine 3
```

### 4. Verify Cluster
```bash
# Check which node is leader
curl http://192.168.1.10:8080/cluster/status
curl http://192.168.1.11:8080/cluster/status  
curl http://192.168.1.12:8080/cluster/status

# Check available storage hosts
curl http://192.168.1.10:8080/hosts
```

## 🔧 Troubleshooting

### Network Issues
```bash
# Test connectivity
telnet 192.168.1.10 7000
telnet 192.168.1.11 7000

# Check firewall
sudo ufw allow 7000:7002/tcp
sudo ufw allow 8080/tcp
```

### Split Brain Prevention
- Always use odd number of nodes (3, 5, 7)
- Ensure network partitions heal quickly
- Monitor Raft logs for election timeouts

### Log Analysis
```bash
# View Raft logs
tail -f /opt/cloudnode/raft/raft.log

# View agent logs  
journalctl -u cloudnode-agent -f
```
