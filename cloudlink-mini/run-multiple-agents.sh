#!/bin/bash

# Run multiple CloudLink agents on the same machine
# Usage: ./run-multiple-agents.sh [number_of_agents]

NUM_AGENTS=${1:-2}
API_URL="https://624gtaw1uh.execute-api.us-east-1.amazonaws.com/prod"

echo "🚀 Starting $NUM_AGENTS CloudLink agents..."
echo ""

# Create agent directories
for i in $(seq 1 $NUM_AGENTS); do
    AGENT_DIR="agent-$i"
    
    # Create directory if it doesn't exist
    if [ ! -d "$AGENT_DIR" ]; then
        echo "📁 Creating $AGENT_DIR..."
        cp -r ../agent "$AGENT_DIR"
        rm -f "$AGENT_DIR/.cloudlink-nodeid"  # Remove old node ID
    fi
    
    # Start agent in background
    echo "🤖 Starting agent $i..."
    cd "$AGENT_DIR"
    
    # Use existing venv or create new one
    if [ ! -d "venv" ]; then
        python3 -m venv venv
        ./venv/bin/pip install -r requirements.txt > /dev/null 2>&1
    fi
    
    # Run agent in background
    export API_URL="$API_URL"
    ./venv/bin/python agent.py > "agent-$i.log" 2>&1 &
    AGENT_PID=$!
    echo "✅ Agent $i started (PID: $AGENT_PID)"
    
    cd ..
    sleep 2
done

echo ""
echo "════════════════════════════════════════════════"
echo "✅ All agents started!"
echo "════════════════════════════════════════════════"
echo ""
echo "📊 Check status:"
echo "   curl https://624gtaw1uh.execute-api.us-east-1.amazonaws.com/prod/nodes"
echo ""
echo "📝 View logs:"
for i in $(seq 1 $NUM_AGENTS); do
    echo "   tail -f agent-$i/agent-$i.log"
done
echo ""
echo "🛑 Stop all agents:"
echo "   pkill -f 'python agent.py'"
echo ""
