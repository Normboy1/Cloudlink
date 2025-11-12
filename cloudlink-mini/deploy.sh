#!/bin/bash
set -e

echo "🚀 CloudLink Mini Deployment Script"
echo "===================================="

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check prerequisites
echo -e "\n${YELLOW}Checking prerequisites...${NC}"

if ! command -v aws &> /dev/null; then
    echo -e "${RED}❌ AWS CLI not found. Please install it first.${NC}"
    exit 1
fi

if ! command -v sam &> /dev/null; then
    echo -e "${RED}❌ AWS SAM CLI not found. Please install it first.${NC}"
    echo "Install with: brew install aws-sam-cli"
    exit 1
fi

echo -e "${GREEN}✓ Prerequisites met${NC}"

# Deploy backend
echo -e "\n${YELLOW}Deploying AWS backend...${NC}"
cd backend

# Build
echo "Building SAM application..."
sam build

# Deploy
echo "Deploying to AWS..."
sam deploy --guided

# Get outputs
echo -e "\n${GREEN}✓ Backend deployed successfully${NC}"
echo "Getting stack outputs..."
STACK_NAME=$(aws cloudformation list-stacks --stack-status-filter CREATE_COMPLETE UPDATE_COMPLETE --query "StackSummaries[?contains(StackName, 'cloudlink')].StackName" --output text | head -1)

if [ -n "$STACK_NAME" ]; then
    API_ENDPOINT=$(aws cloudformation describe-stacks --stack-name "$STACK_NAME" --query "Stacks[0].Outputs[?OutputKey=='ApiEndpoint'].OutputValue" --output text)
    BUCKET_NAME=$(aws cloudformation describe-stacks --stack-name "$STACK_NAME" --query "Stacks[0].Outputs[?OutputKey=='StorageBucketName'].OutputValue" --output text)
    
    echo -e "\n${GREEN}API Endpoint:${NC} $API_ENDPOINT"
    echo -e "${GREEN}S3 Bucket:${NC} $BUCKET_NAME"
    
    # Save to .env file
    cd ..
    cat > .env << EOF
API_URL=$API_ENDPOINT
BUCKET_NAME=$BUCKET_NAME
VITE_API_URL=$API_ENDPOINT
EOF
    
    echo -e "\n${GREEN}✓ Configuration saved to .env${NC}"
else
    echo -e "${YELLOW}⚠ Could not find stack. Please note your API endpoint manually.${NC}"
fi

cd ..

# Setup dashboard
echo -e "\n${YELLOW}Setting up dashboard...${NC}"
cd dashboard

if [ ! -d "node_modules" ]; then
    echo "Installing dependencies..."
    npm install
fi

echo -e "${GREEN}✓ Dashboard ready${NC}"

cd ..

# Setup agent
echo -e "\n${YELLOW}Setting up agent...${NC}"
cd agent

if [ ! -d "venv" ]; then
    echo "Creating virtual environment..."
    python3 -m venv venv
fi

echo "Installing Python dependencies..."
source venv/bin/activate
pip install -r requirements.txt
deactivate

echo -e "${GREEN}✓ Agent ready${NC}"

cd ..

# Final instructions
echo -e "\n${GREEN}========================================${NC}"
echo -e "${GREEN}🎉 Deployment Complete!${NC}"
echo -e "${GREEN}========================================${NC}"

echo -e "\n${YELLOW}Next steps:${NC}"
echo ""
echo "1. Start the dashboard:"
echo "   cd dashboard"
echo "   npm run dev"
echo ""
echo "2. Start an agent (in a new terminal):"
echo "   cd agent"
echo "   source venv/bin/activate"
if [ -n "$API_ENDPOINT" ]; then
    echo "   export API_URL=$API_ENDPOINT"
    echo "   export BUCKET_NAME=$BUCKET_NAME"
fi
echo "   python agent.py"
echo ""
echo "3. Open http://localhost:3000 in your browser"
echo ""
echo -e "${GREEN}Happy meshing! 🌐${NC}"
