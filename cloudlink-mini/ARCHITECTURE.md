# CloudLink Mini - Architecture

## Overview

CloudLink Mini is a hybrid cloud-mesh architecture that combines AWS-managed control plane with peer-to-peer data plane for distributed compute tasks.

## System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        AWS Cloud                             │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │ API Gateway  │  │  DynamoDB    │  │      S3      │      │
│  │              │  │              │  │              │      │
│  │ /register    │  │ - Nodes      │  │ - Inputs     │      │
│  │ /heartbeat   │  │ - Tasks      │  │ - Outputs    │      │
│  │ /requestTask │  │ - Signals    │  │              │      │
│  │ /signal/*    │  │              │  │              │      │
│  └──────┬───────┘  └──────────────┘  └──────────────┘      │
│         │                                                    │
│  ┌──────▼────────────────────────────────────────────┐      │
│  │              Lambda Functions                      │      │
│  │  - Register  - Heartbeat  - RequestTask           │      │
│  │  - CompleteTask  - SignalOffer  - SignalAnswer    │      │
│  │  - ListNodes  - ListTasks  - CreateTask           │      │
│  └───────────────────────────────────────────────────┘      │
└─────────────────────────────────────────────────────────────┘
                              │
                              │ HTTPS
                              │
        ┌─────────────────────┼─────────────────────┐
        │                     │                     │
   ┌────▼────┐           ┌────▼────┐           ┌────▼────┐
   │ Node A  │◄─────────►│ Node B  │◄─────────►│ Node C  │
   │         │  WebRTC   │         │  WebRTC   │         │
   │ Agent   │  P2P      │ Agent   │  P2P      │ Agent   │
   └─────────┘           └─────────┘           └─────────┘
        │                     │                     │
        └─────────────────────┴─────────────────────┘
                    Mesh Network Layer
```

## Components

### 1. Control Plane (AWS)

#### API Gateway
- **Purpose:** HTTP REST API for all control operations
- **Endpoints:**
  - `POST /register` - Node registration
  - `POST /heartbeat` - Metrics updates
  - `POST /requestTask` - Task assignment
  - `POST /completeTask` - Task completion
  - `POST /signal/offer` - WebRTC signaling (offer)
  - `POST /signal/answer` - WebRTC signaling (answer)
  - `GET /signal/inbox` - Retrieve pending signals
  - `GET /nodes` - List all nodes
  - `GET /tasks` - List tasks
  - `POST /tasks` - Create new task
  - `GET /peers` - Get available peers

#### Lambda Functions
- **Runtime:** Python 3.11
- **Memory:** 256 MB
- **Timeout:** 30 seconds
- **Concurrency:** Auto-scaling
- **Responsibilities:**
  - Business logic execution
  - DynamoDB operations
  - S3 pre-signed URL generation
  - WebRTC signaling coordination

#### DynamoDB Tables

**Nodes Table:**
```
PK: nodeId (String)
Attributes:
  - hostname: String
  - ip: String
  - cpuPct: Number
  - memFreeMB: Number
  - diskFreeGB: Number
  - upSince: Number (Unix timestamp)
  - lastSeen: Number (Unix timestamp)
  - status: String (online|busy|offline)
  - neighbors: List<String>
  - rttMs: Number
  - publicKey: String (optional)
  - ttl: Number (24 hours)

GSI: StatusIndex
  - PK: status
  - SK: lastSeen
```

**Tasks Table:**
```
PK: taskId (String)
Attributes:
  - type: String (sha256|resize)
  - status: String (queued|assigned|running|done|error)
  - assignedNodeId: String
  - inputKey: String
  - inputUrl: String (pre-signed)
  - outputKey: String
  - createdAt: Number
  - updatedAt: Number
  - error: String

GSI: StatusIndex
  - PK: status
  - SK: createdAt
```

**Signals Table:**
```
PK: toNodeId (String)
SK: timestamp (Number)
Attributes:
  - signalId: String
  - fromNodeId: String
  - kind: String (offer|answer)
  - sdp: String
  - ice: List
  - ttl: Number (5 minutes)
```

#### S3 Bucket
- **Structure:**
  - `inputs/{taskId}/{filename}` - Task input files
  - `outputs/{taskId}/output` - Task output files
- **Lifecycle:** Auto-delete outputs after 7 days
- **Access:** Pre-signed URLs (5-minute expiry)
- **CORS:** Enabled for dashboard uploads

### 2. Data Plane (P2P Mesh)

#### WebRTC Connections
- **Protocol:** DTLS/SRTP encrypted data channels
- **NAT Traversal:** STUN servers (Google public STUN)
- **Topology:** Partial mesh (K=3 neighbors per node)
- **Selection:** Lowest RTT peers
- **Heartbeat:** Ping/pong every 3 seconds

#### Signaling Flow
```
Node A                  AWS                    Node B
  │                      │                       │
  │──1. Create Offer────►│                       │
  │                      │──2. Store Signal─────►│
  │                      │                       │
  │                      │◄──3. Poll Inbox──────│
  │                      │                       │
  │                      │──4. Return Offer────►│
  │                      │                       │
  │◄─5. Create Answer───│                       │
  │                      │◄──6. Store Signal────│
  │                      │                       │
  │──7. Poll Inbox──────►│                       │
  │                      │                       │
  │◄─8. Return Answer───│                       │
  │                      │                       │
  │◄════════════════ WebRTC Connection ═════════►│
```

### 3. Agent (Python)

#### Core Modules

**agent.py:**
- Main event loop
- Registration & heartbeat
- Task polling & execution
- Mesh network coordination

**metrics.py:**
- System metrics collection (psutil)
- CPU, memory, disk monitoring
- Network statistics

**tasks.py:**
- Task execution engine
- SHA256 hashing
- Image resizing (Pillow)
- S3 upload/download

**mesh.py:**
- WebRTC peer management
- Connection establishment
- RTT measurement
- Neighbor selection
- Gossip protocol

#### Agent State Machine
```
┌─────────┐
│  Start  │
└────┬────┘
     │
     ▼
┌─────────────┐
│  Register   │
└────┬────────┘
     │
     ▼
┌─────────────┐     ┌──────────────┐
│ Initialize  │────►│ Start Mesh   │
│   Mesh      │     │  Network     │
└────┬────────┘     └──────────────┘
     │
     ▼
┌─────────────────────────────────┐
│      Main Event Loop            │
│  ┌────────────┐ ┌─────────────┐ │
│  │ Heartbeat  │ │ Task Poll   │ │
│  │   Loop     │ │    Loop     │ │
│  └────────────┘ └─────────────┘ │
│  ┌────────────────────────────┐ │
│  │   Mesh Maintenance Loop    │ │
│  └────────────────────────────┘ │
└─────────────────────────────────┘
```

### 4. Dashboard (React)

#### Technology Stack
- **Framework:** React 18 + TypeScript
- **Build Tool:** Vite
- **Styling:** TailwindCSS
- **Icons:** Lucide React
- **Charts:** Recharts (future)
- **Visualization:** Custom Canvas for mesh topology

#### Components
- **App.tsx:** Main layout, data fetching, tabs
- **NodesList.tsx:** Node cards with metrics
- **TasksList.tsx:** Task status and history
- **MeshTopology.tsx:** Force-directed graph visualization
- **CreateTaskModal.tsx:** Task creation form

#### Data Flow
```
┌──────────────┐
│  Dashboard   │
└──────┬───────┘
       │
       │ Poll every 5s
       │
       ▼
┌──────────────┐
│ API Gateway  │
└──────┬───────┘
       │
       ▼
┌──────────────┐
│  DynamoDB    │
└──────────────┘
```

## Data Flow

### Node Registration
1. Agent starts, generates/loads nodeId
2. Collects system metrics
3. POST /register with hostname, IP, metrics
4. Lambda stores in DynamoDB
5. Returns nodeId to agent

### Heartbeat
1. Agent collects current metrics every 10s
2. POST /heartbeat with nodeId, metrics, neighbors
3. Lambda updates DynamoDB (lastSeen, metrics)
4. Dashboard polls /nodes every 5s

### Task Creation
1. User uploads file via dashboard
2. POST /tasks with type, filename
3. Lambda generates pre-signed S3 upload URL
4. Dashboard uploads file to S3
5. Lambda creates task in DynamoDB (status: queued)

### Task Execution
1. Agent polls POST /requestTask
2. Lambda queries queued tasks (GSI)
3. Assigns first task to agent (status: assigned)
4. Agent downloads input from S3
5. Executes task (hash/resize)
6. Uploads output to S3
7. POST /completeTask (status: done)

### Mesh Connection
1. Agent requests GET /peers
2. Selects K=3 lowest RTT candidates
3. Creates WebRTC offer
4. POST /signal/offer
5. Target agent polls GET /signal/inbox
6. Target creates answer
7. POST /signal/answer
8. Initiator polls inbox, receives answer
9. WebRTC connection established
10. Ping/pong for RTT measurement

## Security

### Authentication
- **API Gateway:** Optional API keys
- **S3:** Pre-signed URLs (5-minute expiry)
- **WebRTC:** DTLS/SRTP encryption
- **Future:** Cognito user pools for dashboard

### Authorization
- **Lambda IAM Roles:** Least privilege
- **S3 Bucket Policy:** Private, pre-signed only
- **DynamoDB:** Lambda execution role only

### Data Protection
- **In Transit:** HTTPS, WebRTC encryption
- **At Rest:** S3 server-side encryption
- **TTL:** Auto-delete old data (nodes: 24h, signals: 5m)

## Scalability

### Horizontal Scaling
- **Nodes:** Unlimited (DynamoDB auto-scales)
- **Tasks:** Queue via SQS (future)
- **Lambda:** Auto-scales to demand
- **Mesh:** Partial mesh (K neighbors) prevents N² connections

### Performance Optimizations
- **DynamoDB GSI:** Fast status queries
- **Pre-signed URLs:** Direct S3 access (no Lambda proxy)
- **Mesh RTT:** Optimize peer selection
- **Dashboard:** Client-side caching, debounced updates

### Cost Optimization
- **DynamoDB:** On-demand billing
- **Lambda:** Pay per invocation
- **S3:** Lifecycle policies (7-day expiry)
- **API Gateway:** REST API (cheaper than WebSocket)

## Monitoring

### CloudWatch Metrics
- Lambda invocations, errors, duration
- DynamoDB read/write capacity
- S3 request count, data transfer
- API Gateway 4xx/5xx errors

### CloudWatch Logs
- Lambda function logs
- API Gateway access logs
- Agent stdout/stderr

### Custom Metrics (Future)
- Task completion rate
- Average task duration
- Mesh connection stability
- Node uptime

## Failure Modes

### Node Failure
- **Detection:** Heartbeat timeout (>30s)
- **Recovery:** Status → offline, tasks requeued
- **Mesh:** Neighbors detect via ping timeout

### Task Failure
- **Detection:** Agent reports error
- **Recovery:** Status → error, error message stored
- **Retry:** Manual (future: auto-retry)

### AWS Service Failure
- **Lambda:** Automatic retry (3 attempts)
- **DynamoDB:** Multi-AZ replication
- **S3:** 99.999999999% durability
- **API Gateway:** Multi-AZ

### Network Partition
- **Control Plane:** Agents reconnect when available
- **Data Plane:** Mesh self-heals, finds new neighbors

## Future Enhancements

### Short Term
- [ ] WebSocket API for real-time updates
- [ ] Task retry logic
- [ ] Bandwidth measurement task
- [ ] Node authentication (Ed25519 keys)

### Medium Term
- [ ] SQS task queue for fairness
- [ ] Cognito authentication
- [ ] CloudWatch dashboards
- [ ] Amplify dashboard deployment

### Long Term
- [ ] Mesh file relay (chunk hopping)
- [ ] CRDT availability scores
- [ ] FFmpeg video transcoding
- [ ] Multi-region deployment
- [ ] Spot instance integration

## Development

### Local Testing
```bash
# LocalStack for AWS services
docker-compose up -d

# Agent against local endpoint
export API_URL=http://localhost:4566
python agent.py

# Dashboard against local endpoint
VITE_API_URL=http://localhost:4566 npm run dev
```

### Testing Strategy
- **Unit Tests:** Lambda functions, agent modules
- **Integration Tests:** API endpoints, DynamoDB operations
- **E2E Tests:** Full workflow (register → task → complete)
- **Load Tests:** Multiple agents, concurrent tasks

### CI/CD Pipeline
1. Lint (ESLint, Pylint)
2. Type check (TypeScript, mypy)
3. Unit tests
4. Build (SAM, Vite)
5. Deploy to staging
6. Integration tests
7. Deploy to production

## Conclusion

CloudLink Mini demonstrates a modern hybrid architecture:
- **Managed control plane** for reliability and scalability
- **P2P data plane** for efficiency and resilience
- **Serverless backend** for cost optimization
- **Modern frontend** for great UX

The system is production-ready for small-scale deployments and can scale to hundreds of nodes with minimal changes.
