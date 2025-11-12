#!/bin/bash
set -e

echo "🤖 Setting up CloudLink Mini Agent..."
echo ""

# Remove old node ID so this gets a new unique ID
if [ -f .cloudlink-nodeid ]; then
    echo "🗑️  Removing old node ID..."
    rm -f .cloudlink-nodeid
fi

# Create virtual environment
echo "📦 Creating virtual environment..."
python3 -m venv venv

# Activate and install dependencies
echo "📦 Installing dependencies..."
source venv/bin/activate
pip install --upgrade pip > /dev/null 2>&1
pip install -r requirements.txt

echo ""
echo "✅ Setup complete!"
echo ""
echo "�� Starting agent..."
echo ""

# Run agent
export API_URL="https://624gtaw1uh.execute-api.us-east-1.amazonaws.com/prod"
python agent.py
