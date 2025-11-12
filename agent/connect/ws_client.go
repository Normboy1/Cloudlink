package connect

import (
  "crypto/sha256"
  "encoding/base64"
  "encoding/hex"
  "encoding/json"
  "log"
  "os"
  "path/filepath"

  "github.com/gorilla/websocket"
)

type StoreChunkMsg struct {
  Type string `json:"type"` 
  ChunkID string `json:"chunk_id"` 
  Hash string `json:"hash"` 
  BytesB64 string `json:"bytes_b64"` 
  Replication int `json:"replication"` 
}

type Client struct {
  Conn *websocket.Conn
  ChunkDir string
}

func New(wsURL, chunkDir string) (*Client, error) {
  c, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
  if err != nil { return nil, err }
  os.MkdirAll(chunkDir, 0700)
  return &Client{Conn: c, ChunkDir: chunkDir}, nil
}

func (c *Client) Run() {
  for {
    _, msg, err := c.Conn.ReadMessage()
    if err != nil { log.Println("[ws] read:", err); return }
    var m StoreChunkMsg
    if err := json.Unmarshal(msg, &m); err != nil { log.Println("[ws] unmarshal:", err); continue }
    if m.Type == "store_chunk" {
      data, err := base64.StdEncoding.DecodeString(m.BytesB64)
      if err != nil { log.Println("[ws] b64 decode:", err); continue }
      h := sha256.Sum256(data)
      if hex.EncodeToString(h[:]) != m.Hash {
        log.Println("[ws] hash mismatch", m.ChunkID)
        continue
      }
      path := filepath.Join(c.ChunkDir, m.ChunkID+".chunk")
      if err := os.WriteFile(path, data, 0600); err != nil { log.Println("[ws] write:", err); continue }
      ack := map[string]any{"type":"stored","chunk_id": m.ChunkID, "ok": true, "hash": m.Hash}
      c.Conn.WriteJSON(ack)
      log.Println("[ws] stored chunk", m.ChunkID, "->", path)
    }
  }
}

func (c *Client) Close() error {
  if c.Conn != nil {
    return c.Conn.Close()
  }
  return nil
}
