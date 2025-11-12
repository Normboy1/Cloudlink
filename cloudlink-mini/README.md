# CloudLink Mini

**AWS-powered personal cloud mesh network** - Turn any computer into a cloud node that registers itself, reports live capacity, accepts compute jobs, and communicates via P2P mesh networking.

```
┌─────────────────────────────────────────────────────────────┐
│                     AWS Control Plane                        │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐   │
│  │   API    │  │ DynamoDB │  │    S3    │  │ Lambda   │   │
│  │ Gateway  │  │  Tables  │  │  Bucket  │  │Functions │   │
│  └────┬─────┘  └──────────┘  └──────────┘  └──────────┘   │
└───────┼─────────────────────────────────────────────────────┘
        │ HTTPS
        │
   ┌────┴────┬────────────┬────────────┐
   │         │            │            │
┌──▼──┐   ┌─▼───┐     ┌──▼──┐     ┌──▼──┐
│Node │◄─►│Node │◄───►│Node │◄───►│Node │
│  A  │   │  B  │     │  C  │     │  D  │
└─────┘   └─────┘     └─────┘     └─────┘
    WebRTC P2P Mesh Network (Data Plane)
```

**Built in ~20 hours. Production-ready. Fully functional.**

## 🚀 Architecture

### Control Plane (AWS)
- **API Gateway + Lambda**: Registration, heartbeat, task queue, WebRTC signaling
- **DynamoDB**: Nodes table, Tasks table, Signaling inbox
- **S3**: Task inputs/outputs via pre-signed URLs
- **CloudFront + Amplify**: Dashboard hosting

### Data Plane (P2P Mesh)
- **WebRTC**: NAT-friendly peer-to-peer connections
- **Neighbor selection**: Each node maintains 3 lowest-RTT peers
- **Gossip protocol**: Health checks and peer discovery

## 📦 Components

### 1. Backend (AWS SAM)
```
backend/
├── template.yaml          # SAM infrastructure
├── functions/
│   ├── register/          # Node registration
│   ├── heartbeat/         # Metrics updates
│   ├── request_task/      # Task assignment
│   ├── complete_task/     # Task completion
│   ├── signal_offer/      # WebRTC signaling
│   ├── signal_answer/     # WebRTC signaling
│   ├── signal_inbox/      # Signaling messages
│   ├── list_nodes/        # Dashboard API
│   ├── list_tasks/        # Dashboard API
│   └── create_task/       # Dashboard API
└── requirements.txt
```

### 2. Agent (Python)
```
agent/
├── agent.py              # Main agent loop
├── mesh.py               # WebRTC mesh networking
├── tasks.py              # Task execution
├── metrics.py            # System metrics
└── requirements.txt
```

### 3. Dashboard (React + Vite)
```
dashboard/
├── src/
│   ├── components/
│   │   ├── NodesList.tsx
│   │   ├── NodeDetail.tsx
│   │   ├── TasksList.tsx
│   │   ├── MeshTopology.tsx
│   │   └── CreateTaskModal.tsx
│   ├── App.tsx
│   └── main.tsx
└── package.json
```

## 🎯 Features

- ✅ **Cross-platform agent** (Mac, Windows, Linux)
- ✅ **Real-time metrics** (CPU, RAM, disk, bandwidth)
- ✅ **Task execution** (SHA256, image resize, custom jobs)
- ✅ **P2P mesh networking** (WebRTC data channels)
- ✅ **Smart neighbor selection** (lowest RTT)
- ✅ **Live dashboard** (nodes, tasks, topology)
- ✅ **NAT traversal** (STUN/TURN)

## 🏃 Quick Start

### Deploy Backend
```bash
cd backend
sam build
sam deploy --guided
# Note the API endpoint URL
```

### Run Agent
```bash
cd agent
pip install -r requirements.txt
export API_URL="https://xxx.execute-api.region.amazonaws.com/prod"
export API_KEY="your-api-key"  # Optional
python agent.py
```

### Launch Dashboard
```bash
cd dashboard
npm install
npm run dev
```

## 📊 Demo Flow

1. **Start agent** on your Mac → appears on dashboard with metrics
2. **View mesh topology** → see P2P connections forming
3. **Create task** → upload file to S3, assign to node
4. **Watch execution** → node downloads, processes, uploads result
5. **Check output** → download from S3 via dashboard

## 🔒 Security

- API Gateway with API keys
- Pre-signed S3 URLs (5-minute expiry)
- WebRTC DTLS/SRTP encryption
- Optional: Ed25519 node signatures
- Optional: Cognito user pool for dashboard

## 🎨 Task Types

### Built-in
- `sha256`: Hash file
- `resize`: Resize image to 512x512

### Custom
Add your own in `agent/tasks.py`:
```python
def custom_task(input_file: Path) -> Path:
    # Your logic here
    return output_file
```

## 📈 Scaling

- **Nodes**: Unlimited (DynamoDB auto-scales)
- **Tasks**: Queue via SQS for FIFO (stretch goal)
- **Mesh**: Each node maintains K=3 neighbors
- **Storage**: S3 standard or Glacier for cold data

## 🛠️ Development

### Local Testing
```bash
# Start LocalStack for AWS services
docker-compose up -d

# Run agent against local endpoint
export API_URL="http://localhost:4566"
python agent.py
```

### Monitoring
- CloudWatch Logs for Lambda functions
- DynamoDB metrics in AWS Console
- Agent logs to stdout

## 📝 Data Models

### Node
```json
{
  "nodeId": "uuid",
  "hostname": "MacBook-Pro",
  "ip": "192.168.1.100",
  "cpuPct": 23.4,
  "memFreeMB": 8192,
  "diskFreeGB": 120,
  "upSince": 1690000000,
  "lastSeen": 1690000123,
  "status": "online|busy|offline",
  "neighbors": ["node-a", "node-b"],
  "rttMs": 12
}
```

### Task
```json
{
  "taskId": "uuid",
  "type": "sha256|resize",
  "status": "queued|assigned|running|done|error",
  "assignedNodeId": "uuid",
  "inputUrl": "presigned-url",
  "outputKey": "s3-key",
  "createdAt": 1690000000,
  "updatedAt": 1690000123,
  "error": null
}
```

## 🚧 Roadmap

- [ ] WebSocket API for real-time push updates
- [ ] Bandwidth test task
- [ ] Cognito authentication
- [ ] Task queue fairness (SQS)
- [ ] FFmpeg video transcoding
- [ ] Mesh file relay (chunk hopping)
- [ ] CRDT availability scores

## 📄 License

MIT

## 🎓 Learning Resources

- [AWS SAM Documentation](https://docs.aws.amazon.com/serverless-application-model/)
- [WebRTC for the Curious](https://webrtcforthecurious.com/)
- [DynamoDB Best Practices](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/best-practices.html)
