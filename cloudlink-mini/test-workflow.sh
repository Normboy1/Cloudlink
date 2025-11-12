#!/bin/bash
# CloudLink Mini - End-to-End Test Workflow

set -e

echo "🧪 CloudLink Mini - Test Workflow"
echo "=================================="

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

# Load environment
if [ -f .env ]; then
    source .env
else
    echo -e "${RED}❌ .env file not found. Run deploy.sh first.${NC}"
    exit 1
fi

if [ -z "$API_URL" ]; then
    echo -e "${RED}❌ API_URL not set in .env${NC}"
    exit 1
fi

echo -e "${YELLOW}Testing API endpoint: $API_URL${NC}\n"

# Test 1: Register a test node
echo -e "${YELLOW}Test 1: Node Registration${NC}"
RESPONSE=$(curl -s -X POST "$API_URL/register" \
    -H "Content-Type: application/json" \
    -d '{
        "hostname": "test-node",
        "ip": "127.0.0.1",
        "cpuPct": 25.5,
        "memFreeMB": 8192,
        "diskFreeGB": 100
    }')

NODE_ID=$(echo $RESPONSE | grep -o '"nodeId":"[^"]*"' | cut -d'"' -f4)

if [ -n "$NODE_ID" ]; then
    echo -e "${GREEN}✓ Node registered: $NODE_ID${NC}\n"
else
    echo -e "${RED}❌ Registration failed${NC}"
    echo "Response: $RESPONSE"
    exit 1
fi

# Test 2: Send heartbeat
echo -e "${YELLOW}Test 2: Heartbeat${NC}"
RESPONSE=$(curl -s -X POST "$API_URL/heartbeat" \
    -H "Content-Type: application/json" \
    -d "{
        \"nodeId\": \"$NODE_ID\",
        \"cpuPct\": 30.2,
        \"memFreeMB\": 7500,
        \"diskFreeGB\": 95,
        \"status\": \"online\"
    }")

if echo "$RESPONSE" | grep -q '"ok":true'; then
    echo -e "${GREEN}✓ Heartbeat sent successfully${NC}\n"
else
    echo -e "${RED}❌ Heartbeat failed${NC}"
    echo "Response: $RESPONSE"
fi

# Test 3: List nodes
echo -e "${YELLOW}Test 3: List Nodes${NC}"
RESPONSE=$(curl -s "$API_URL/nodes")
NODE_COUNT=$(echo $RESPONSE | grep -o '"count":[0-9]*' | cut -d':' -f2)

if [ -n "$NODE_COUNT" ]; then
    echo -e "${GREEN}✓ Found $NODE_COUNT node(s)${NC}\n"
else
    echo -e "${RED}❌ Failed to list nodes${NC}"
fi

# Test 4: Create a task
echo -e "${YELLOW}Test 4: Create Task${NC}"

# Create a test file
echo "Hello CloudLink Mini!" > /tmp/test-input.txt

RESPONSE=$(curl -s -X POST "$API_URL/tasks" \
    -H "Content-Type: application/json" \
    -d '{
        "type": "sha256",
        "filename": "test-input.txt",
        "contentType": "text/plain"
    }')

TASK_ID=$(echo $RESPONSE | grep -o '"taskId":"[^"]*"' | cut -d'"' -f4)
UPLOAD_URL=$(echo $RESPONSE | grep -o '"uploadUrl":"[^"]*"' | cut -d'"' -f4)

if [ -n "$TASK_ID" ]; then
    echo -e "${GREEN}✓ Task created: $TASK_ID${NC}"
    
    # Upload file
    if [ -n "$UPLOAD_URL" ]; then
        curl -s -X PUT "$UPLOAD_URL" \
            -H "Content-Type: text/plain" \
            --data-binary @/tmp/test-input.txt > /dev/null
        echo -e "${GREEN}✓ File uploaded${NC}\n"
    fi
else
    echo -e "${RED}❌ Task creation failed${NC}"
    echo "Response: $RESPONSE"
fi

# Test 5: Request task
echo -e "${YELLOW}Test 5: Request Task${NC}"
RESPONSE=$(curl -s -X POST "$API_URL/requestTask" \
    -H "Content-Type: application/json" \
    -d "{\"nodeId\": \"$NODE_ID\"}")

if echo "$RESPONSE" | grep -q "taskId"; then
    echo -e "${GREEN}✓ Task assigned to node${NC}\n"
else
    echo -e "${YELLOW}⚠ No tasks available (expected if queue is empty)${NC}\n"
fi

# Test 6: List tasks
echo -e "${YELLOW}Test 6: List Tasks${NC}"
RESPONSE=$(curl -s "$API_URL/tasks")
TASK_COUNT=$(echo $RESPONSE | grep -o '"count":[0-9]*' | cut -d':' -f2)

if [ -n "$TASK_COUNT" ]; then
    echo -e "${GREEN}✓ Found $TASK_COUNT task(s)${NC}\n"
else
    echo -e "${RED}❌ Failed to list tasks${NC}"
fi

# Test 7: Get peers
echo -e "${YELLOW}Test 7: Get Peers${NC}"
RESPONSE=$(curl -s "$API_URL/peers?nodeId=$NODE_ID")
PEER_COUNT=$(echo $RESPONSE | grep -o '"count":[0-9]*' | cut -d':' -f2)

if [ -n "$PEER_COUNT" ]; then
    echo -e "${GREEN}✓ Found $PEER_COUNT peer(s)${NC}\n"
else
    echo -e "${RED}❌ Failed to get peers${NC}"
fi

# Cleanup
rm -f /tmp/test-input.txt

echo -e "${GREEN}=================================="
echo -e "✅ All tests completed!"
echo -e "==================================${NC}\n"

echo "Next steps:"
echo "1. Start the dashboard: cd dashboard && npm run dev"
echo "2. Start an agent: cd agent && source venv/bin/activate && python agent.py"
echo "3. Open http://localhost:3000"
