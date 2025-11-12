#!/usr/bin/env bash
set -e
# run in agent/ folder
GOOS=linux GOARCH=amd64 go build -o cloudnode-agent-linux ./main.go
# create a simple runner script
cat > run_agent_linux.sh <<'EOF'
#!/bin/bash
DIR="$(cd "$( dirname "${BASH_SOURCE[0]}" )" &>/dev/null && pwd )"
./cloudnode-agent-linux
EOF
chmod +x run_agent_linux.sh
echo "Built cloudnode-agent-linux and run_agent_linux.sh"
