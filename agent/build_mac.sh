#!/usr/bin/env bash
set -e
# run in agent/ folder
GOOS=darwin GOARCH=amd64 go build -o cloudnode-agent-macos ./main.go
# create a simple runner script
cat > run_agent_mac.sh <<'EOF'
#!/bin/bash
DIR="$(cd "$( dirname "${BASH_SOURCE[0]}" )" &>/dev/null && pwd )"
./cloudnode-agent-macos
EOF
chmod +x run_agent_mac.sh
echo "Built cloudnode-agent-macos and run_agent_mac.sh"
