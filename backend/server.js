const express = require('express');
const WebSocket = require('ws');
const http = require('http');
const cors = require('cors');

const app = express();
const server = http.createServer(app);
const wss = new WebSocket.Server({ server });

app.use(cors());
app.use(express.json({ limit: '50mb' }));

// In-memory storage for demo (replace with DB in production)
const hosts = new Map(); // pubkey -> { ws, lastSeen, metrics }
const nonces = new Map(); // pubkey -> nonce

// Generate random nonce
function generateNonce() {
  return Math.random().toString(36).substring(2, 15) + Math.random().toString(36).substring(2, 15);
}

// WebSocket API for pushing chunks to hosts
const wsApi = {
  async pushChunkToHost(hostPubkey, message) {
    const host = hosts.get(hostPubkey);
    if (!host || !host.ws || host.ws.readyState !== WebSocket.OPEN) {
      throw new Error('Host offline');
    }
    return new Promise((resolve, reject) => {
      // Set up response handler
      const timeout = setTimeout(() => {
        reject(new Error('Timeout waiting for response'));
      }, 10000);
      
      // Store the resolver for this chunk
      if (!host.pendingChunks) host.pendingChunks = new Map();
      host.pendingChunks.set(message.chunk_id, { resolve, reject, timeout });
      
      // Send the message
      host.ws.send(JSON.stringify(message));
    });
  }
};

// Routes
app.get('/nonce', (req, res) => {
  const pubkey = req.query.pubkey;
  if (!pubkey) return res.status(400).json({ error: 'missing pubkey' });
  
  const nonce = generateNonce();
  nonces.set(pubkey, nonce);
  res.json({ nonce });
});

app.post('/register-host', (req, res) => {
  const { pubkey, sig } = req.body;
  if (!pubkey || !sig) return res.status(400).json({ error: 'missing fields' });
  
  // For demo, skip signature verification
  console.log(`[coordinator] Host registered: ${pubkey}`);
  res.json({ ok: true });
});

app.post('/heartbeat', (req, res) => {
  const { pubkey, sig, metrics } = req.body;
  if (!pubkey) return res.status(400).json({ error: 'missing pubkey' });
  
  if (hosts.has(pubkey)) {
    hosts.get(pubkey).lastSeen = Date.now();
    hosts.get(pubkey).metrics = metrics;
  }
  
  console.log(`[coordinator] Heartbeat from: ${pubkey}`);
  res.json({ ok: true });
});

app.get('/hosts', (req, res) => {
  const hostList = [];
  for (const [pubkey, data] of hosts.entries()) {
    hostList.push({
      pubkey,
      online: data.ws && data.ws.readyState === WebSocket.OPEN,
      lastSeen: data.lastSeen,
      metrics: data.metrics
    });
  }
  res.json(hostList);
});

// Push chunk directly to host
app.post('/push_chunk_direct', async (req, res) => {
  const { host_pubkey, chunk_id, bytes_b64, hash, owner_id } = req.body;
  if (!host_pubkey || !chunk_id || !bytes_b64 || !hash) {
    return res.status(400).json({ error: 'missing fields' });
  }

  try {
    await wsApi.pushChunkToHost(host_pubkey, {
      type: 'store_chunk',
      chunk_id,
      hash,
      bytes_b64,
      replication: 1
    });
    console.log(`[coordinator] Pushed chunk ${chunk_id} to ${host_pubkey}`);
    res.json({ ok: true });
  } catch (e) {
    console.error('Push failed:', e);
    res.status(503).json({ error: 'host offline or push failed' });
  }
});

// WebSocket handling
wss.on('connection', (ws, req) => {
  const url = new URL(req.url, `http://${req.headers.host}`);
  const hostPubkey = url.searchParams.get('host');
  
  if (!hostPubkey) {
    ws.close(1000, 'missing host parameter');
    return;
  }
  
  console.log(`[coordinator] WebSocket connected: ${hostPubkey}`);
  
  hosts.set(hostPubkey, {
    ws,
    lastSeen: Date.now(),
    metrics: {}
  });
  
  ws.on('message', (data) => {
    try {
      const msg = JSON.parse(data.toString());
      console.log(`[coordinator] Message from ${hostPubkey}:`, msg);
      
      if (msg.type === 'stored') {
        console.log(`[coordinator] Chunk ${msg.chunk_id} stored successfully`);
        
        // Resolve pending promise for this chunk
        const host = hosts.get(hostPubkey);
        if (host && host.pendingChunks && host.pendingChunks.has(msg.chunk_id)) {
          const pending = host.pendingChunks.get(msg.chunk_id);
          clearTimeout(pending.timeout);
          pending.resolve(msg);
          host.pendingChunks.delete(msg.chunk_id);
        }
      }
    } catch (e) {
      console.error('Invalid message:', e);
    }
  });
  
  ws.on('close', () => {
    console.log(`[coordinator] WebSocket disconnected: ${hostPubkey}`);
    if (hosts.has(hostPubkey)) {
      const host = hosts.get(hostPubkey);
      host.ws = null;
    }
  });
  
  ws.on('error', (err) => {
    console.error(`[coordinator] WebSocket error for ${hostPubkey}:`, err);
  });
});

const PORT = process.env.PORT || 8080;
server.listen(PORT, () => {
  console.log(`[coordinator] Server running on port ${PORT}`);
  console.log(`[coordinator] WebSocket endpoint: ws://localhost:${PORT}/ws`);
});

// Cleanup disconnected hosts periodically
setInterval(() => {
  const now = Date.now();
  for (const [pubkey, host] of hosts.entries()) {
    if (now - host.lastSeen > 60000) { // 1 minute timeout
      console.log(`[coordinator] Removing stale host: ${pubkey}`);
      hosts.delete(pubkey);
    }
  }
}, 30000);
