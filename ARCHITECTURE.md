# 🏗️ CloudNode Architecture

## 📋 **Overview**

CloudNode now has a clear separation between infrastructure and user interfaces:

### **🖥️ Host Agents** (`/agent/`)
**Infrastructure components that run the network**
- Provide storage and compute resources
- Handle consensus via Raft election
- Manage network coordination
- Run on servers/nodes in the network
- Interactive storage allocation setup

### **💻 CloudNode Client** (`/client/`)
**User interface for storing and retrieving data**
- Simple command-line interface
- Upload/download files to the network
- List stored files
- Check network status
- Interactive mode available

---

## 🚀 **Quick Start**

### **1. Start Host Agents (Infrastructure)**

```bash
# Terminal 1 - Start Host Agent 1
cd /Volumes/MAXOSL/CC/agent
./cloudnode-host-agent -config agent_config_node1.json

# Terminal 2 - Start Host Agent 2  
cd /Volumes/MAXOSL/CC/agent
./cloudnode-host-agent -config agent_config_node2.json

# Terminal 3 - Start Host Agent 3
cd /Volumes/MAXOSL/CC/agent
./cloudnode-host-agent -config agent_config_node3.json
```

### **2. Use CloudNode Client (User Interface)**

```bash
cd /Volumes/MAXOSL/CC/client

# Check network status
./cloudnode-client status

# Upload a file
./cloudnode-client upload myfile.txt

# List stored files
./cloudnode-client list

# Download a file
./cloudnode-client download <file_id> downloaded_file.txt

# Interactive mode
./cloudnode-client interactive
```

---

## 🎯 **Host Agent Features**

### **📊 Interactive Storage Setup**
- First-time setup prompts for storage allocation
- Smart recommendations based on available disk space
- Subsequent runs allow increasing storage allocation
- Cannot decrease storage (protects existing data)

### **🔄 Storage Management Options**
1. **Keep current allocation** - Quick start
2. **Increase storage** - Allocate more space
3. **View storage details** - See usage statistics

### **🌐 Network Capabilities**
- Raft consensus for leader election
- Distributed storage with replication
- Real-time health monitoring
- WebSocket communication
- Ed25519 cryptographic security

---

## 💻 **CloudNode Client Features**

### **📁 File Operations**
- **Upload**: Store files in the distributed network
- **Download**: Retrieve files by ID
- **List**: View all stored files with metadata
- **Status**: Check network health and connected hosts

### **🎮 Interactive Mode**
```
CloudNode> upload document.pdf
✅ File uploaded successfully!
   File ID: abc123...
   Size: 1024 bytes
   Chunks: 1

CloudNode> list
📁 Files in CloudNode Network:
1. document.pdf
   ID: abc123...
   Size: 1024 bytes

CloudNode> status
🌐 CloudNode Network Status:
Connected Host Agents: 3
```

---

## 🔧 **Configuration**

### **Host Agent Config** (`agent_config_nodeX.json`)
```json
{
  "coordinator": "http://127.0.0.1:8080",
  "enable_storage": true,
  "chunk_dir": "./data/chunks_node1",
  "max_storage_gb": 5,
  "storage_configured": true,
  "enable_election": true,
  "node_id": "node1",
  "raft_bind_addr": "127.0.0.1:7000",
  "raft_data_dir": "./data/raft_node1"
}
```

### **Client Environment**
```bash
# Optional: Set custom coordinator URL
export CLOUDNODE_COORDINATOR=http://localhost:8080
```

---

## 📊 **Network Monitoring**

### **Backend API** (Port 8080)
- `GET /hosts` - List connected host agents with storage metrics
- `GET /nonce?pubkey=<key>` - Get authentication nonce
- `POST /register-host` - Register new host agent
- `POST /heartbeat` - Host agent heartbeat with metrics

### **Dashboard** (Port 3000)
- Real-time network visualization
- Host agent status monitoring
- Storage utilization tracking
- Leader election status

---

## ✨ **Benefits of This Architecture**

### **🎯 Clear Separation**
- **Host Agents**: Infrastructure management
- **Client**: User data operations

### **🔒 Security**
- Host agents handle network security
- Clients use simple, secure API calls

### **📈 Scalability**
- Add more host agents for capacity
- Multiple clients can use the network simultaneously

### **🛠️ Maintainability**
- Separate codebases for different concerns
- Independent deployment and updates

---

## 🎉 **Ready to Use!**

Your CloudNode network now has:
- ✅ **Host Agents** with interactive storage setup
- ✅ **User-friendly Client** for data operations  
- ✅ **Clear architecture** separation
- ✅ **Real-time monitoring** capabilities
- ✅ **Production-ready** infrastructure

Start the host agents, then use the client to store your data! 🚀
