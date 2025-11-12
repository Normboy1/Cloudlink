#!/bin/bash
set -e

# CloudNode Deployment Script
echo "🚀 CloudNode Deployment Script"

# Configuration
CLOUDNODE_USER="cloudnode"
CLOUDNODE_HOME="/opt/cloudnode"
SERVICE_NAME="cloudnode-agent"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

log() {
    echo -e "${GREEN}[$(date +'%Y-%m-%d %H:%M:%S')] $1${NC}"
}

warn() {
    echo -e "${YELLOW}[$(date +'%Y-%m-%d %H:%M:%S')] WARNING: $1${NC}"
}

error() {
    echo -e "${RED}[$(date +'%Y-%m-%d %H:%M:%S')] ERROR: $1${NC}"
    exit 1
}

# Check if running as root
if [[ $EUID -ne 0 ]]; then
   error "This script must be run as root (use sudo)"
fi

# Detect OS
if [[ "$OSTYPE" == "linux-gnu"* ]]; then
    OS="linux"
elif [[ "$OSTYPE" == "darwin"* ]]; then
    OS="macos"
else
    error "Unsupported operating system: $OSTYPE"
fi

log "Detected OS: $OS"

# Create cloudnode user
if ! id "$CLOUDNODE_USER" &>/dev/null; then
    log "Creating cloudnode user..."
    if [[ "$OS" == "linux" ]]; then
        useradd -r -s /bin/false -d "$CLOUDNODE_HOME" "$CLOUDNODE_USER"
    else
        # macOS
        dscl . -create /Users/$CLOUDNODE_USER
        dscl . -create /Users/$CLOUDNODE_USER UserShell /usr/bin/false
        dscl . -create /Users/$CLOUDNODE_USER RealName "CloudNode Service"
        dscl . -create /Users/$CLOUDNODE_USER UniqueID 501
        dscl . -create /Users/$CLOUDNODE_USER PrimaryGroupID 20
        dscl . -create /Users/$CLOUDNODE_USER NFSHomeDirectory "$CLOUDNODE_HOME"
    fi
else
    log "User $CLOUDNODE_USER already exists"
fi

# Create directories
log "Creating directories..."
mkdir -p "$CLOUDNODE_HOME"/{bin,config,data,logs,raft,chunks}
chown -R "$CLOUDNODE_USER:$CLOUDNODE_USER" "$CLOUDNODE_HOME"
chmod 755 "$CLOUDNODE_HOME"
chmod 700 "$CLOUDNODE_HOME"/{raft,chunks,data}

# Copy binary
log "Installing CloudNode binary..."
if [[ "$OS" == "linux" ]]; then
    BINARY="cloudnode-agent-linux"
else
    BINARY="cloudnode-agent-macos"
fi

if [[ ! -f "../agent/$BINARY" ]]; then
    error "Binary $BINARY not found. Run build script first."
fi

cp "../agent/$BINARY" "$CLOUDNODE_HOME/bin/cloudnode-agent"
chmod +x "$CLOUDNODE_HOME/bin/cloudnode-agent"
chown "$CLOUDNODE_USER:$CLOUDNODE_USER" "$CLOUDNODE_HOME/bin/cloudnode-agent"

# Install systemd service (Linux only)
if [[ "$OS" == "linux" ]]; then
    log "Installing systemd service..."
    cp "cloudnode-agent.service" "/etc/systemd/system/"
    systemctl daemon-reload
    systemctl enable "$SERVICE_NAME"
    log "Service installed. Use 'systemctl start $SERVICE_NAME' to start"
fi

# Install launchd service (macOS only)
if [[ "$OS" == "macos" ]]; then
    log "Installing launchd service..."
    PLIST_FILE="/Library/LaunchDaemons/com.cloudnode.agent.plist"
    cat > "$PLIST_FILE" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.cloudnode.agent</string>
    <key>ProgramArguments</key>
    <array>
        <string>$CLOUDNODE_HOME/bin/cloudnode-agent</string>
    </array>
    <key>WorkingDirectory</key>
    <string>$CLOUDNODE_HOME</string>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>UserName</key>
    <string>$CLOUDNODE_USER</string>
    <key>StandardOutPath</key>
    <string>$CLOUDNODE_HOME/logs/agent.log</string>
    <key>StandardErrorPath</key>
    <string>$CLOUDNODE_HOME/logs/agent.err</string>
</dict>
</plist>
EOF
    chmod 644 "$PLIST_FILE"
    log "Service installed. Use 'launchctl load $PLIST_FILE' to start"
fi

# Create default configuration
log "Creating default configuration..."
NODE_ID=$(hostname)
LOCAL_IP=$(hostname -I | awk '{print $1}' 2>/dev/null || echo "127.0.0.1")

cat > "$CLOUDNODE_HOME/config/agent_config.json" <<EOF
{
  "coordinator": "http://$LOCAL_IP:8080",
  "enable_storage": true,
  "enable_compute": false,
  "chunk_dir": "$CLOUDNODE_HOME/chunks",
  "enable_election": true,
  "node_id": "$NODE_ID",
  "raft_bind_addr": "$LOCAL_IP:7000",
  "raft_data_dir": "$CLOUDNODE_HOME/raft",
  "peers": [],
  "coordinator_port": "8080"
}
EOF

chown "$CLOUDNODE_USER:$CLOUDNODE_USER" "$CLOUDNODE_HOME/config/agent_config.json"
chmod 600 "$CLOUDNODE_HOME/config/agent_config.json"

# Create startup script
log "Creating startup script..."
cat > "$CLOUDNODE_HOME/bin/start.sh" <<EOF
#!/bin/bash
cd "$CLOUDNODE_HOME"
exec ./bin/cloudnode-agent
EOF

chmod +x "$CLOUDNODE_HOME/bin/start.sh"
chown "$CLOUDNODE_USER:$CLOUDNODE_USER" "$CLOUDNODE_HOME/bin/start.sh"

# Firewall configuration
log "Configuring firewall..."
if command -v ufw &> /dev/null; then
    ufw allow 7000:7002/tcp comment "CloudNode Raft"
    ufw allow 8080/tcp comment "CloudNode HTTP"
    log "UFW rules added"
elif command -v firewall-cmd &> /dev/null; then
    firewall-cmd --permanent --add-port=7000-7002/tcp
    firewall-cmd --permanent --add-port=8080/tcp
    firewall-cmd --reload
    log "Firewalld rules added"
else
    warn "No supported firewall found. Please manually open ports 7000-7002 and 8080"
fi

# Create log rotation
if [[ "$OS" == "linux" ]]; then
    log "Setting up log rotation..."
    cat > "/etc/logrotate.d/cloudnode" <<EOF
$CLOUDNODE_HOME/logs/*.log {
    daily
    missingok
    rotate 30
    compress
    delaycompress
    notifempty
    copytruncate
    su $CLOUDNODE_USER $CLOUDNODE_USER
}
EOF
fi

log "✅ CloudNode deployment completed successfully!"
echo
echo "📋 Next Steps:"
echo "1. Edit configuration: $CLOUDNODE_HOME/config/agent_config.json"
echo "2. For multi-node setup, update 'peers' array with other node addresses"
if [[ "$OS" == "linux" ]]; then
    echo "3. Start service: sudo systemctl start $SERVICE_NAME"
    echo "4. Check status: sudo systemctl status $SERVICE_NAME"
    echo "5. View logs: sudo journalctl -u $SERVICE_NAME -f"
else
    echo "3. Start service: sudo launchctl load /Library/LaunchDaemons/com.cloudnode.agent.plist"
    echo "4. Check logs: tail -f $CLOUDNODE_HOME/logs/agent.log"
fi
echo "6. Test cluster: curl http://$LOCAL_IP:8080/cluster/status"
echo
echo "🔧 Configuration file location: $CLOUDNODE_HOME/config/agent_config.json"
echo "📁 Data directory: $CLOUDNODE_HOME"
