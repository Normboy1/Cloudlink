#!/bin/bash
cd "$(dirname "$0")"
cp agent_config_node3.json agent_config.json
./cloudnode-agent-macos
