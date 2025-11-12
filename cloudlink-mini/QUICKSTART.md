# CloudLink Mini - Quick Start Guide

Get your AWS-powered mesh network running in minutes!

## Prerequisites

- **AWS Account** with CLI configured (`aws configure`)
- **AWS SAM CLI** (`brew install aws-sam-cli` on macOS)
- **Python 3.11+** (`python3 --version`)
- **Node.js 18+** (`node --version`)
- **Git** (for cloning)

## 🚀 One-Command Deploy

```bash
chmod +x deploy.sh
./deploy.sh
```

This script will:
1. Deploy the AWS backend (Lambda, DynamoDB, S3, API Gateway)
2. Install dashboard dependencies
3. Set up Python agent environment
4. Create `.env` file with your API endpoint

## 📦 Manual Deployment

### Step 1: Deploy Backend

```bash
cd backend
sam build
sam deploy --guided
```

**Configuration prompts:**
- Stack Name: `cloudlink-mini-prod`
- AWS Region: `us-east-1` (or your preferred region)
- Confirm changes: `Y`
- Allow SAM CLI IAM role creation: `Y`
- Disable rollback: `N`
- Save arguments to config: `Y`

**Note the outputs:**
- `ApiEndpoint`: Your API Gateway URL
- `StorageBucketName`: Your S3 bucket name

### Step 2: Configure Environment

Create `.env` in the project root:

```bash
API_URL=https://xxxxx.execute-api.us-east-1.amazonaws.com/prod
BUCKET_NAME=cloudlink-storage-xxxxx-prod
VITE_API_URL=https://xxxxx.execute-api.us-east-1.amazonaws.com/prod
```

### Step 3: Install Agent Dependencies

```bash
cd agent
python3 -m venv venv
source venv/bin/activate  # On Windows: venv\Scripts\activate
pip install -r requirements.txt
```

### Step 4: Install Dashboard Dependencies

```bash
cd dashboard
npm install
```

## 🎮 Running the System

### Terminal 1: Dashboard

```bash
cd dashboard
npm run dev
```

Open http://localhost:3000

### Terminal 2: Agent #1

```bash
cd agent
source venv/bin/activate
export API_URL=https://xxxxx.execute-api.us-east-1.amazonaws.com/prod
export BUCKET_NAME=cloudlink-storage-xxxxx-prod
python agent.py
```

### Terminal 3: Agent #2 (Optional - for mesh demo)

```bash
cd agent
source venv/bin/activate
export API_URL=https://xxxxx.execute-api.us-east-1.amazonaws.com/prod
export BUCKET_NAME=cloudlink-storage-xxxxx-prod
python agent.py
```

### Terminal 4: Agent #3 (Optional - for full mesh)

Same as Terminal 3 - run as many agents as you want!

## 🎯 Demo Flow

1. **Watch nodes appear** on the dashboard as agents start
2. **See mesh connections** form in the "Mesh Topology" tab
3. **Create a task:**
   - Click "Create Task" button
   - Choose SHA256 or Resize
   - Upload a file
   - Watch it get assigned and executed
4. **Monitor progress** in the Tasks tab
5. **Check outputs** in S3 or download from dashboard

## 🔧 Configuration Options

### Agent Environment Variables

```bash
# Required
export API_URL="https://xxx.execute-api.region.amazonaws.com/prod"

# Optional
export API_KEY="your-api-key"              # If you enabled API keys
export BUCKET_NAME="your-bucket"           # For direct S3 uploads
export HEARTBEAT_INTERVAL="10"             # Seconds between heartbeats
export TASK_POLL_INTERVAL="5"              # Seconds between task checks
export MESH_ENABLED="true"                 # Enable/disable mesh networking
export MAX_NEIGHBORS="3"                   # Max P2P connections per node
```

### Dashboard Environment Variables

Create `dashboard/.env.local`:

```bash
VITE_API_URL=https://xxx.execute-api.region.amazonaws.com/prod
```

## 📊 Monitoring

### CloudWatch Logs

```bash
# View Lambda logs
aws logs tail /aws/lambda/cloudlink-mini-prod-RegisterFunction --follow
aws logs tail /aws/lambda/cloudlink-mini-prod-HeartbeatFunction --follow
```

### DynamoDB Tables

```bash
# List nodes
aws dynamodb scan --table-name cloudlink-nodes-prod

# List tasks
aws dynamodb scan --table-name cloudlink-tasks-prod
```

### S3 Bucket

```bash
# List files
aws s3 ls s3://cloudlink-storage-xxxxx-prod/ --recursive
```

## 🐛 Troubleshooting

### Agent won't connect

1. Check API_URL is correct
2. Verify AWS credentials: `aws sts get-caller-identity`
3. Check security groups allow outbound HTTPS
4. Review agent logs for errors

### No mesh connections forming

1. Ensure multiple agents are running
2. Check `MESH_ENABLED=true`
3. Verify aiortc is installed: `pip list | grep aiortc`
4. Check firewall allows WebRTC (STUN on UDP 19302)

### Tasks stuck in "queued"

1. Ensure at least one agent is running
2. Check agent logs for errors
3. Verify S3 bucket permissions
4. Check Lambda execution role has S3 access

### Dashboard shows "Failed to fetch"

1. Verify API_URL in dashboard/.env.local
2. Check CORS is enabled (it should be by default)
3. Open browser console for detailed errors
4. Verify API Gateway is deployed

## 🧹 Cleanup

To delete all AWS resources:

```bash
cd backend
sam delete
```

This will remove:
- Lambda functions
- DynamoDB tables
- S3 bucket (must be empty first)
- API Gateway
- IAM roles

**Note:** Empty the S3 bucket first:

```bash
aws s3 rm s3://cloudlink-storage-xxxxx-prod --recursive
```

## 🎓 Next Steps

- **Add custom tasks** in `agent/tasks.py`
- **Enable API keys** in `backend/template.yaml`
- **Add Cognito auth** for dashboard
- **Scale to more nodes** across different machines
- **Deploy dashboard** to Amplify/CloudFront
- **Add monitoring** with CloudWatch dashboards

## 📚 Resources

- [AWS SAM Documentation](https://docs.aws.amazon.com/serverless-application-model/)
- [WebRTC Documentation](https://webrtc.org/getting-started/overview)
- [DynamoDB Best Practices](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/best-practices.html)
- [React + Vite Guide](https://vitejs.dev/guide/)

## 💡 Tips

1. **Cost optimization:** Set DynamoDB tables to on-demand billing
2. **Security:** Enable API keys in production
3. **Performance:** Use CloudFront for dashboard in production
4. **Scaling:** Add SQS between API and task assignment
5. **Monitoring:** Set up CloudWatch alarms for errors

---

**Need help?** Check the main README.md or open an issue!
