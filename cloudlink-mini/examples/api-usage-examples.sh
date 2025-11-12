#!/bin/bash
# CloudLink Mini API Usage Examples

API_URL="https://xxxxx.execute-api.us-east-1.amazonaws.com/prod"

echo "CloudLink Mini API Examples"
echo "==========================="
echo ""

# 1. Register a node
echo "1. Register Node"
echo "----------------"
curl -X POST "$API_URL/register" \
  -H "Content-Type: application/json" \
  -d '{
    "hostname": "my-laptop",
    "ip": "192.168.1.100",
    "cpuPct": 25.5,
    "memFreeMB": 8192,
    "diskFreeGB": 250
  }'
echo -e "\n"

# 2. Send heartbeat
echo "2. Send Heartbeat"
echo "-----------------"
curl -X POST "$API_URL/heartbeat" \
  -H "Content-Type: application/json" \
  -d '{
    "nodeId": "your-node-id",
    "cpuPct": 30.2,
    "memFreeMB": 7500,
    "diskFreeGB": 245,
    "status": "online",
    "neighbors": ["peer-node-1", "peer-node-2"],
    "rttMs": 25
  }'
echo -e "\n"

# 3. List all nodes
echo "3. List Nodes"
echo "-------------"
curl "$API_URL/nodes"
echo -e "\n"

# 4. Create a task
echo "4. Create Task"
echo "--------------"
curl -X POST "$API_URL/tasks" \
  -H "Content-Type: application/json" \
  -d '{
    "type": "sha256",
    "filename": "test.txt",
    "contentType": "text/plain"
  }'
echo -e "\n"

# 5. Upload file to S3 (use uploadUrl from previous response)
echo "5. Upload File to S3"
echo "--------------------"
echo "curl -X PUT '<uploadUrl>' \\"
echo "  -H 'Content-Type: text/plain' \\"
echo "  --data-binary @test.txt"
echo ""

# 6. Request a task (agent side)
echo "6. Request Task"
echo "---------------"
curl -X POST "$API_URL/requestTask" \
  -H "Content-Type: application/json" \
  -d '{
    "nodeId": "your-node-id"
  }'
echo -e "\n"

# 7. Complete a task
echo "7. Complete Task"
echo "----------------"
curl -X POST "$API_URL/completeTask" \
  -H "Content-Type: application/json" \
  -d '{
    "taskId": "task-id",
    "status": "done",
    "outputKey": "outputs/task-id/output.txt"
  }'
echo -e "\n"

# 8. List tasks
echo "8. List Tasks"
echo "-------------"
curl "$API_URL/tasks"
echo -e "\n"

# 9. List tasks by status
echo "9. List Queued Tasks"
echo "--------------------"
curl "$API_URL/tasks?status=queued"
echo -e "\n"

# 10. Get available peers
echo "10. Get Peers"
echo "-------------"
curl "$API_URL/peers?nodeId=your-node-id"
echo -e "\n"

# 11. Send WebRTC offer
echo "11. Send WebRTC Offer"
echo "---------------------"
curl -X POST "$API_URL/signal/offer" \
  -H "Content-Type: application/json" \
  -d '{
    "fromNodeId": "node-a",
    "toNodeId": "node-b",
    "sdp": "v=0\r\no=- 123456 2 IN IP4 127.0.0.1\r\n..."
  }'
echo -e "\n"

# 12. Send WebRTC answer
echo "12. Send WebRTC Answer"
echo "----------------------"
curl -X POST "$API_URL/signal/answer" \
  -H "Content-Type: application/json" \
  -d '{
    "fromNodeId": "node-b",
    "toNodeId": "node-a",
    "sdp": "v=0\r\no=- 789012 2 IN IP4 127.0.0.1\r\n..."
  }'
echo -e "\n"

# 13. Get signal inbox
echo "13. Get Signal Inbox"
echo "--------------------"
curl "$API_URL/signal/inbox?nodeId=your-node-id"
echo -e "\n"

echo "==========================="
echo "Examples complete!"
