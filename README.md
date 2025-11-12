# 🌐 CloudNode - Distributed Storage Network

**CloudNode** is a production-ready distributed storage system with automatic leader election, fault tolerance, and horizontal scaling. Built with Go and Raft consensus for enterprise-grade reliability.

## 🚀 Features

- **🗳️ Automatic Leader Election** - Raft consensus prevents split-brain scenarios
- **🔄 Fault Tolerance** - Survives coordinator failures with seamless failover  
- **📊 Real-time Monitoring** - Web dashboard with cluster health metrics
- **⚖️ Load Balancing** - Intelligent request routing and distribution
- **🔒 Security** - Ed25519 signatures, TLS encryption, access controls
- **💾 Persistent Storage** - SQLite backend with automatic backups
- **🎯 High Performance** - Concurrent operations with connection pooling
- **🐳 Easy Deployment** - Docker, systemd, and cloud-ready configurations

## 📁 Project Structure

```
CloudNode/
├── agent/                  # Core agent (Go)
│   ├── main.go            # Main agent with dual coordinator/storage roles
│   ├── election/          # Raft consensus implementation
│   ├── coordinator/       # Coordinator service (when elected leader)
│   ├── connect/           # WebSocket client for storage operations
│   └── build_*.sh         # Build scripts for all platforms
├── backend/               # Legacy Node.js coordinator (optional)
├── dashboard/             # Next.js monitoring dashboard
├── deployment/            # Production deployment tools
│   ├── deploy.sh          # Automated deployment script
│   ├── cloudnode-agent.service # Systemd service file
│   └── production_config.json   # Production configuration template
├── monitoring/            # Health checking and metrics
├── loadbalancer/          # Load balancer for multi-node clusters
├── storage/               # Database backend (SQLite)
└── testing/               # Comprehensive test suite
```

## ⚡ Quick Start

### 1. Build Agent
```bash
cd agent/
# macOS
./build_mac.sh

# Linux  
./build_linux.sh

# Windows
powershell .\build_win.ps1
```

### 2. Single Node (Development)
```bash
# Start with default config (becomes leader automatically)
./cloudnode-agent-macos
```

### 3. Multi-Node Cluster (Production)
```bash
# Node 1 (Bootstrap)
cat > agent_config.json <<EOF
{
  "enable_election": true,
  "node_id": "node1",
  "raft_bind_addr": "192.168.1.10:7000",
  "peers": [],
  "coordinator_port": "8080"
}
EOF
./cloudnode-agent-linux

# Node 2 (Join cluster)
cat > agent_config.json <<EOF
{
  "enable_election": true,
  "node_id": "node2", 
  "raft_bind_addr": "192.168.1.11:7000",
  "peers": ["192.168.1.10:7000"],
  "coordinator_port": "8080"
}
EOF
./cloudnode-agent-linux

# Node 3 (Join cluster)
cat > agent_config.json <<EOF
{
  "enable_election": true,
  "node_id": "node3",
  "raft_bind_addr": "192.168.1.12:7000", 
  "peers": ["192.168.1.10:7000", "192.168.1.11:7000"],
  "coordinator_port": "8080"
}
EOF
./cloudnode-agent-linux
```

## 🖥️ Monitoring Dashboard

Access the web dashboard at `http://localhost:3000`:

```bash
cd dashboard/
npm install
npm run dev
```

**Dashboard Features:**
- 📊 Real-time cluster status
- 🖥️ Node health monitoring  
- 💾 Storage metrics and usage
- ⚡ Performance analytics
- 📝 Live activity logs
- 🏥 System health indicators

## 🔧 Production Deployment

### Automated Deployment
```bash
# Run as root
sudo ./deployment/deploy.sh
```

This script:
- ✅ Creates `cloudnode` user and directories
- ✅ Installs binary and systemd service
- ✅ Configures firewall rules
- ✅ Sets up log rotation
- ✅ Creates default configuration

### Manual Deployment
```bash
# Create user and directories
sudo useradd -r -s /bin/false cloudnode
sudo mkdir -p /opt/cloudnode/{bin,config,data,logs,raft,chunks}
sudo chown -R cloudnode:cloudnode /opt/cloudnode

# Copy binary
sudo cp cloudnode-agent-linux /opt/cloudnode/bin/
sudo chmod +x /opt/cloudnode/bin/cloudnode-agent-linux

# Install systemd service
sudo cp deployment/cloudnode-agent.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable cloudnode-agent
sudo systemctl start cloudnode-agent
```

### Docker Deployment
```bash
# Build image
docker build -t cloudnode:latest .

# Run container
docker run -d \
  --name cloudnode-node1 \
  -p 8080:8080 \
  -p 7000:7000 \
  -v /opt/cloudnode:/data \
  cloudnode:latest
```

## 🧪 Testing

### Comprehensive Test Suite
```bash
# Test single node
python3 testing/cluster_test.py localhost:8080

# Test multi-node cluster
python3 testing/cluster_test.py \
  192.168.1.10:8080 \
  192.168.1.11:8080 \
  192.168.1.12:8080
```

**Test Coverage:**
- ✅ Node connectivity and health
- ✅ Leader election and failover
- ✅ File upload/download operations
- ✅ Data consistency across nodes
- ✅ Concurrent operations under load
- ✅ Performance benchmarking

### Manual Testing
```bash
# Check cluster status
curl http://localhost:8080/cluster/status

# List storage hosts  
curl http://localhost:8080/hosts

# Upload test file
python3 test_push.py

# Monitor logs
journalctl -u cloudnode-agent -f
```

## ⚙️ Configuration

### Core Settings
```json
{
  "enable_election": true,
  "node_id": "unique-node-name",
  "raft_bind_addr": "0.0.0.0:7000",
  "raft_data_dir": "/opt/cloudnode/raft",
  "peers": ["node2:7000", "node3:7000"],
  "coordinator_port": "8080",
  "enable_storage": true,
  "chunk_dir": "/opt/cloudnode/chunks"
}
```

### Production Settings
```json
{
  "database": {
    "type": "sqlite",
    "path": "/opt/cloudnode/data/cloudnode.db",
    "backup_interval": "1h"
  },
  "security": {
    "tls_enabled": true,
    "cert_file": "/opt/cloudnode/certs/server.crt",
    "key_file": "/opt/cloudnode/certs/server.key"
  },
  "monitoring": {
    "metrics_enabled": true,
    "health_check_interval": "30s"
  },
  "limits": {
    "max_connections": 1000,
    "rate_limit_rps": 100,
    "max_file_size": "10GB"
  }
}
```

## 🔒 Security

### TLS Configuration
```bash
# Generate certificates
openssl req -x509 -newkey rsa:4096 -keyout server.key -out server.crt -days 365 -nodes

# Update config
{
  "security": {
    "tls_enabled": true,
    "cert_file": "/opt/cloudnode/certs/server.crt", 
    "key_file": "/opt/cloudnode/certs/server.key"
  }
}
```

### Firewall Setup
```bash
# UFW (Ubuntu)
sudo ufw allow 7000:7002/tcp comment "CloudNode Raft"
sudo ufw allow 8080/tcp comment "CloudNode HTTP"

# Firewalld (RHEL/CentOS)
sudo firewall-cmd --permanent --add-port=7000-7002/tcp
sudo firewall-cmd --permanent --add-port=8080/tcp
sudo firewall-cmd --reload
```

## 📊 API Reference

### Cluster Management
- `GET /cluster/status` - Cluster health and leadership
- `GET /cluster/leader` - Current leader information
- `GET /hosts` - Available storage hosts
- `GET /metrics` - Performance metrics

### File Operations  
- `POST /push_chunk_direct` - Upload file chunk
- `GET /files/{id}` - Download file metadata
- `DELETE /files/{id}` - Delete file

### Monitoring
- `GET /health` - Service health check
- `GET /metrics` - Prometheus-compatible metrics

## 🔧 Troubleshooting

### Common Issues

**Split Brain Prevention**
```bash
# Always use odd number of nodes (3, 5, 7)
# Check Raft logs for election issues
journalctl -u cloudnode-agent | grep -i raft
```

**Network Connectivity**
```bash
# Test Raft ports
telnet node2 7000

# Check firewall
sudo ufw status
sudo iptables -L
```

**Storage Issues**
```bash
# Check disk space
df -h /opt/cloudnode

# Verify permissions
ls -la /opt/cloudnode/chunks
```

**Performance Tuning**
```bash
# Increase file limits
echo "cloudnode soft nofile 65536" >> /etc/security/limits.conf
echo "cloudnode hard nofile 65536" >> /etc/security/limits.conf

# Optimize Raft settings
{
  "raft_heartbeat_timeout": "1s",
  "raft_election_timeout": "1s", 
  "raft_commit_timeout": "50ms"
}
```

## 📈 Scaling

### Horizontal Scaling
- Add nodes by including existing peers in configuration
- Cluster automatically rebalances data across new nodes
- No downtime required for scaling operations

### Vertical Scaling
- Increase memory/CPU on existing nodes
- Adjust connection limits and buffer sizes
- Monitor performance metrics for bottlenecks

## 🤝 Contributing

1. Fork the repository
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [HashiCorp Raft](https://github.com/hashicorp/raft) - Consensus algorithm implementation
- [Gorilla WebSocket](https://github.com/gorilla/websocket) - WebSocket library
- [Next.js](https://nextjs.org/) - Dashboard framework

---

**CloudNode** - Enterprise-grade distributed storage for the modern cloud. 🌐
