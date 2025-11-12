# CloudLink Mini - Deployment Checklist

Use this checklist to ensure a smooth deployment.

## Pre-Deployment

### AWS Account Setup
- [ ] AWS account created and active
- [ ] AWS CLI installed (`aws --version`)
- [ ] AWS credentials configured (`aws configure`)
- [ ] Sufficient permissions (Lambda, DynamoDB, S3, API Gateway, IAM)
- [ ] AWS SAM CLI installed (`sam --version`)

### Local Environment
- [ ] Python 3.11+ installed (`python3 --version`)
- [ ] Node.js 18+ installed (`node --version`)
- [ ] Git installed (`git --version`)
- [ ] Sufficient disk space (>2GB)

### Repository
- [ ] Code cloned from repository
- [ ] All files present (check README.md exists)
- [ ] Permissions set on scripts (`chmod +x deploy.sh test-workflow.sh`)

## Deployment Steps

### 1. Backend Deployment
- [ ] Navigate to backend directory (`cd backend`)
- [ ] Review SAM template (`cat template.yaml`)
- [ ] Build SAM application (`sam build`)
- [ ] Deploy with guided mode (`sam deploy --guided`)
- [ ] Note stack name (e.g., `cloudlink-mini-prod`)
- [ ] Note AWS region (e.g., `us-east-1`)
- [ ] Confirm changeset
- [ ] Wait for deployment to complete (~5-10 minutes)
- [ ] Verify stack created (`aws cloudformation list-stacks`)

### 2. Capture Outputs
- [ ] Get API endpoint URL
  ```bash
  aws cloudformation describe-stacks \
    --stack-name cloudlink-mini-prod \
    --query "Stacks[0].Outputs[?OutputKey=='ApiEndpoint'].OutputValue" \
    --output text
  ```
- [ ] Get S3 bucket name
  ```bash
  aws cloudformation describe-stacks \
    --stack-name cloudlink-mini-prod \
    --query "Stacks[0].Outputs[?OutputKey=='StorageBucketName'].OutputValue" \
    --output text
  ```
- [ ] Save outputs to `.env` file

### 3. Agent Setup
- [ ] Navigate to agent directory (`cd agent`)
- [ ] Create virtual environment (`python3 -m venv venv`)
- [ ] Activate venv (`source venv/bin/activate`)
- [ ] Install dependencies (`pip install -r requirements.txt`)
- [ ] Copy `.env.example` to `.env`
- [ ] Update `.env` with API_URL and BUCKET_NAME
- [ ] Test agent (`python agent.py` - should register)
- [ ] Stop agent (Ctrl+C)

### 4. Dashboard Setup
- [ ] Navigate to dashboard directory (`cd dashboard`)
- [ ] Install dependencies (`npm install`)
- [ ] Copy `.env.example` to `.env.local`
- [ ] Update `.env.local` with VITE_API_URL
- [ ] Test dashboard (`npm run dev`)
- [ ] Open http://localhost:3000
- [ ] Verify dashboard loads
- [ ] Stop dashboard (Ctrl+C)

## Verification

### Backend Verification
- [ ] API Gateway endpoint responds
  ```bash
  curl https://your-api-endpoint/prod/nodes
  ```
- [ ] DynamoDB tables exist
  ```bash
  aws dynamodb list-tables
  ```
- [ ] S3 bucket exists
  ```bash
  aws s3 ls
  ```
- [ ] Lambda functions deployed
  ```bash
  aws lambda list-functions | grep cloudlink
  ```

### Integration Testing
- [ ] Run test workflow (`./test-workflow.sh`)
- [ ] All tests pass
- [ ] Node registered successfully
- [ ] Heartbeat sent successfully
- [ ] Task created successfully

### End-to-End Testing
- [ ] Start dashboard (`cd dashboard && npm run dev`)
- [ ] Start agent (`cd agent && source venv/bin/activate && python agent.py`)
- [ ] Node appears on dashboard
- [ ] Metrics update every 10 seconds
- [ ] Create task via dashboard
- [ ] Task assigned to agent
- [ ] Task completes successfully
- [ ] Output visible in dashboard

### Mesh Testing (Optional)
- [ ] Start second agent on same/different machine
- [ ] Both nodes appear on dashboard
- [ ] Mesh connections form (check "Mesh Topology" tab)
- [ ] RTT measurements visible
- [ ] Neighbors listed on node cards

## Post-Deployment

### Configuration
- [ ] Set appropriate heartbeat interval
- [ ] Configure max neighbors for mesh
- [ ] Enable/disable mesh networking as needed
- [ ] Set task poll interval

### Security (Production)
- [ ] Enable API keys in SAM template
- [ ] Update API Gateway to require keys
- [ ] Generate and distribute API keys
- [ ] Update agent .env with API_KEY
- [ ] Enable S3 bucket encryption
- [ ] Review IAM policies (least privilege)
- [ ] Enable CloudWatch alarms
- [ ] Set up SNS notifications

### Monitoring
- [ ] CloudWatch dashboard created
- [ ] Alarms configured for:
  - [ ] Lambda errors
  - [ ] DynamoDB throttling
  - [ ] S3 access errors
  - [ ] API Gateway 5xx errors
- [ ] Log retention set (7-30 days)
- [ ] Cost alerts configured

### Documentation
- [ ] Update README with your API endpoint
- [ ] Document any custom configurations
- [ ] Share access instructions with team
- [ ] Create runbook for common issues

## Troubleshooting

### Common Issues

**"SAM CLI not found"**
- [ ] Install: `brew install aws-sam-cli` (macOS)
- [ ] Or: `pip install aws-sam-cli`

**"Insufficient permissions"**
- [ ] Check IAM user has required permissions
- [ ] Verify `aws sts get-caller-identity` works
- [ ] Review CloudFormation error messages

**"Stack already exists"**
- [ ] Delete old stack: `sam delete`
- [ ] Or use different stack name

**"Agent won't connect"**
- [ ] Verify API_URL is correct
- [ ] Check CORS is enabled (should be by default)
- [ ] Test API endpoint with curl
- [ ] Check agent logs for errors

**"Dashboard shows errors"**
- [ ] Verify VITE_API_URL in .env.local
- [ ] Check browser console for details
- [ ] Ensure API Gateway is deployed
- [ ] Test API endpoint directly

**"Tasks stuck in queued"**
- [ ] Ensure agent is running
- [ ] Check agent logs
- [ ] Verify S3 bucket permissions
- [ ] Test task assignment manually

**"Mesh connections not forming"**
- [ ] Verify aiortc is installed
- [ ] Check MESH_ENABLED=true
- [ ] Ensure multiple agents running
- [ ] Check firewall allows WebRTC (UDP 19302)
- [ ] Review agent logs for WebRTC errors

## Rollback Plan

### If Deployment Fails
1. [ ] Check CloudFormation events for errors
2. [ ] Review CloudWatch logs
3. [ ] Delete failed stack: `sam delete`
4. [ ] Fix issues in template
5. [ ] Redeploy

### If Agent Fails
1. [ ] Check agent logs
2. [ ] Verify environment variables
3. [ ] Test API connectivity
4. [ ] Reinstall dependencies
5. [ ] Check Python version

### If Dashboard Fails
1. [ ] Check browser console
2. [ ] Verify API endpoint
3. [ ] Clear browser cache
4. [ ] Reinstall node_modules
5. [ ] Check Node version

## Cleanup (When Done)

### Remove All Resources
- [ ] Empty S3 bucket
  ```bash
  aws s3 rm s3://your-bucket-name --recursive
  ```
- [ ] Delete CloudFormation stack
  ```bash
  sam delete
  ```
- [ ] Verify all resources deleted
  ```bash
  aws cloudformation list-stacks --stack-status-filter DELETE_COMPLETE
  ```
- [ ] Check for orphaned resources
  - [ ] Lambda functions
  - [ ] DynamoDB tables
  - [ ] S3 buckets
  - [ ] CloudWatch log groups

### Local Cleanup
- [ ] Remove .env files (contain sensitive data)
- [ ] Remove node_modules (if needed)
- [ ] Remove Python venv (if needed)
- [ ] Remove work directory (agent/work/)

## Success Criteria

### MVP Deployment Success
- [x] Backend deployed to AWS
- [x] Agent connects and registers
- [x] Dashboard displays nodes
- [x] Tasks can be created
- [x] Tasks execute successfully
- [x] Mesh connections form (optional)

### Production Deployment Success
- [ ] API keys enabled
- [ ] Monitoring configured
- [ ] Alarms set up
- [ ] Documentation complete
- [ ] Team trained
- [ ] Runbook created

## Sign-Off

**Deployed By:** _________________  
**Date:** _________________  
**Environment:** [ ] Dev [ ] Staging [ ] Production  
**Stack Name:** _________________  
**Region:** _________________  
**API Endpoint:** _________________  

**Notes:**
_________________________________________________________________
_________________________________________________________________
_________________________________________________________________

---

**Congratulations! CloudLink Mini is deployed! 🎉**
