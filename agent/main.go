package main

import (
  "bufio"
  "bytes"
  "crypto/ed25519"
  "crypto/rand"
  "crypto/sha256"
  "encoding/base64"
  "encoding/json"
  "fmt"
  "io"
  "log"
  "net/http"
  "net/url"
  "os"
  "path/filepath"
  "strconv"
  "strings"
  "syscall"
  "time"

  "cloudnode/agent/connect"
  "cloudnode/agent/coordinator"
  "cloudnode/agent/election"
)

type Config struct {
  Coordinator string `json:"coordinator"` // e.g. http://192.168.1.10:8080
  EnableStorage bool `json:"enable_storage"` 
  EnableCompute bool `json:"enable_compute"` 
  ChunkDir string `json:"chunk_dir"`
  
  // Storage allocation settings
  MaxStorageGB     int64  `json:"max_storage_gb"`      // Maximum storage to allocate in GB
  StorageConfigured bool  `json:"storage_configured"`  // Whether storage has been configured
  
  // Election settings
  EnableElection bool     `json:"enable_election"`
  NodeID         string   `json:"node_id"`
  RaftBindAddr   string   `json:"raft_bind_addr"`
  RaftDataDir    string   `json:"raft_data_dir"`
  Peers          []string `json:"peers"`
  CoordinatorPort string  `json:"coordinator_port"`
}

func loadConfigFrom(cfile string) Config {
  if cfile == "" {
    cfile = "agent_config.json"
  }
  if _, err := os.Stat(cfile); os.IsNotExist(err) {
    // fallback defaults
    hostname, _ := os.Hostname()
    return Config{
      Coordinator: "http://127.0.0.1:8080",
      EnableStorage: true,
      EnableCompute: false,
      ChunkDir: filepath.Join(".", "data", "chunks"),
      EnableElection: true,
      NodeID: hostname,
      RaftBindAddr: "127.0.0.1:7000",
      RaftDataDir: filepath.Join(".", "data", "raft"),
      Peers: []string{},
      CoordinatorPort: "8080",
    }
  }
  b, _ := os.ReadFile(cfile)
  var c Config
  json.Unmarshal(b, &c)
  if c.ChunkDir=="" {
    c.ChunkDir = filepath.Join(".", "data", "chunks")
  }
  if c.RaftDataDir=="" {
    c.RaftDataDir = filepath.Join(".", "data", "raft")
  }
  if c.NodeID=="" {
    hostname, _ := os.Hostname()
    c.NodeID = hostname
  }
  if c.RaftBindAddr=="" {
    c.RaftBindAddr = "127.0.0.1:7000"
  }
  if c.CoordinatorPort=="" {
    c.CoordinatorPort = "8080"
  }
  return c
}

func ensureDir(path string) error {
  if path == "" { return nil }
  return os.MkdirAll(path, 0755)
}

// Storage allocation functions
func getAvailableDiskSpace(path string) (int64, error) {
  var stat syscall.Statfs_t
  if err := syscall.Statfs(path, &stat); err != nil {
    return 0, err
  }
  // Available space in bytes
  availableBytes := stat.Bavail * uint64(stat.Bsize)
  // Convert to GB
  availableGB := int64(availableBytes / (1024 * 1024 * 1024))
  return availableGB, nil
}

func promptStorageAllocation(availableGB int64) int64 {
  reader := bufio.NewReader(os.Stdin)
  
  fmt.Printf("\n🌐 CloudNode Storage Configuration\n")
  fmt.Printf("=====================================\n")
  fmt.Printf("Available disk space: %d GB\n", availableGB)
  fmt.Printf("How much storage would you like to dedicate to the CloudNode network?\n\n")
  
  fmt.Printf("Recommended allocations:\n")
  fmt.Printf("  • Light usage:  %d GB (10%% of available)\n", availableGB/10)
  fmt.Printf("  • Medium usage: %d GB (25%% of available)\n", availableGB/4)
  fmt.Printf("  • Heavy usage:  %d GB (50%% of available)\n", availableGB/2)
  fmt.Printf("\n")
  
  for {
    fmt.Printf("Enter storage allocation in GB (1-%d): ", availableGB-1)
    input, _ := reader.ReadString('\n')
    input = strings.TrimSpace(input)
    
    if input == "" {
      continue
    }
    
    storageGB, err := strconv.ParseInt(input, 10, 64)
    if err != nil {
      fmt.Printf("❌ Invalid input. Please enter a number.\n")
      continue
    }
    
    if storageGB < 1 {
      fmt.Printf("❌ Storage allocation must be at least 1 GB.\n")
      continue
    }
    
    if storageGB >= availableGB {
      fmt.Printf("❌ Storage allocation must be less than available space (%d GB).\n", availableGB)
      continue
    }
    
    // Confirm allocation
    fmt.Printf("\n✅ You want to allocate %d GB to CloudNode.\n", storageGB)
    fmt.Printf("This will use approximately %.1f%% of your available disk space.\n", float64(storageGB)/float64(availableGB)*100)
    fmt.Printf("Confirm? (y/n): ")
    
    confirm, _ := reader.ReadString('\n')
    confirm = strings.TrimSpace(strings.ToLower(confirm))
    
    if confirm == "y" || confirm == "yes" {
      fmt.Printf("🎉 Storage allocation confirmed: %d GB\n\n", storageGB)
      return storageGB
    } else if confirm == "n" || confirm == "no" {
      fmt.Printf("Let's try again...\n\n")
      continue
    } else {
      fmt.Printf("Please enter 'y' for yes or 'n' for no.\n")
    }
  }
}

func promptStorageUpdate(currentGB int64, availableGB int64) int64 {
  reader := bufio.NewReader(os.Stdin)
  
  fmt.Printf("\n📊 CloudNode Storage Management\n")
  fmt.Printf("===============================\n")
  fmt.Printf("Current allocation: %d GB\n", currentGB)
  fmt.Printf("Available disk space: %d GB\n", availableGB)
  fmt.Printf("\nWould you like to:\n")
  fmt.Printf("  1. Keep current allocation (%d GB)\n", currentGB)
  fmt.Printf("  2. Increase storage allocation\n")
  fmt.Printf("  3. View storage usage details\n")
  fmt.Printf("\nEnter choice (1-3): ")
  
  for {
    input, _ := reader.ReadString('\n')
    input = strings.TrimSpace(input)
    
    switch input {
    case "1":
      fmt.Printf("✅ Keeping current allocation: %d GB\n\n", currentGB)
      return currentGB
      
    case "2":
      fmt.Printf("\nCurrent allocation: %d GB\n", currentGB)
      fmt.Printf("Maximum you can allocate: %d GB\n", availableGB-1)
      
      for {
        fmt.Printf("Enter new allocation in GB (%d-%d): ", currentGB, availableGB-1)
        newInput, _ := reader.ReadString('\n')
        newInput = strings.TrimSpace(newInput)
        
        newGB, err := strconv.ParseInt(newInput, 10, 64)
        if err != nil {
          fmt.Printf("❌ Invalid input. Please enter a number.\n")
          continue
        }
        
        if newGB < currentGB {
          fmt.Printf("❌ New allocation must be at least %d GB (current allocation).\n", currentGB)
          continue
        }
        
        if newGB >= availableGB {
          fmt.Printf("❌ Allocation must be less than available space (%d GB).\n", availableGB)
          continue
        }
        
        fmt.Printf("\n✅ Increasing allocation from %d GB to %d GB\n", currentGB, newGB)
        fmt.Printf("Additional space: %d GB\n", newGB-currentGB)
        fmt.Printf("Confirm? (y/n): ")
        
        confirm, _ := reader.ReadString('\n')
        confirm = strings.TrimSpace(strings.ToLower(confirm))
        
        if confirm == "y" || confirm == "yes" {
          fmt.Printf("🎉 Storage allocation updated: %d GB\n\n", newGB)
          return newGB
        } else if confirm == "n" || confirm == "no" {
          continue
        }
      }
      
    case "3":
      fmt.Printf("\n📈 Storage Details:\n")
      fmt.Printf("  • Current allocation: %d GB\n", currentGB)
      fmt.Printf("  • Percentage of disk: %.1f%%\n", float64(currentGB)/float64(availableGB)*100)
      fmt.Printf("  • Can increase by: %d GB\n", availableGB-currentGB-1)
      fmt.Printf("\nPress Enter to continue...")
      reader.ReadString('\n')
      fmt.Printf("Enter choice (1-3): ")
      
    default:
      fmt.Printf("Please enter 1, 2, or 3: ")
    }
  }
}

func saveConfigWithStorage(cfg Config, configFile string) error {
  data, err := json.MarshalIndent(cfg, "", "  ")
  if err != nil {
    return err
  }
  return os.WriteFile(configFile, data, 0644)
}

func getDirSize(path string) (int64, error) {
  var size int64
  err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
    if err != nil {
      return err
    }
    if !info.IsDir() {
      size += info.Size()
    }
    return nil
  })
  return size, err
}

func loadOrCreateKey() (ed25519.PublicKey, ed25519.PrivateKey, error) {
  if _, err := os.Stat("agent.key"); err == nil {
    b, _ := os.ReadFile("agent.key")
    priv := ed25519.PrivateKey(b)
    return priv.Public().(ed25519.PublicKey), priv, nil
  }
  pub, priv, err := ed25519.GenerateKey(rand.Reader)
  if err != nil { return nil, nil, err }
  os.WriteFile("agent.key", priv, 0600)
  return pub, priv, nil
}

func httpGetJSON(url string, out any) error {
  resp, err := http.Get(url)
  if err != nil { return err }
  defer resp.Body.Close()
  return json.NewDecoder(resp.Body).Decode(out)
}

func postJSON(url string, body any, out any) error {
  buf := new(bytes.Buffer)
  json.NewEncoder(buf).Encode(body)
  resp, err := http.Post(url, "application/json", buf)
  if err != nil { return err }
  defer resp.Body.Close()
  if out != nil {
    return json.NewDecoder(resp.Body).Decode(out)
  }
  io.Copy(io.Discard, resp.Body)
  return nil
}

func signPayload(priv ed25519.PrivateKey, nonce string, payload any) (string, error) {
  b, _ := json.Marshal(payload)
  h := sha256.New()
  h.Write([]byte(nonce))
  h.Write(b)
  sig := ed25519.Sign(priv, h.Sum(nil))
  return base64.StdEncoding.EncodeToString(sig), nil
}

func main() {
  // Determine config file to use
  configFile := "agent_config.json"
  if len(os.Args) > 2 && os.Args[1] == "-config" {
    configFile = os.Args[2]
  }
  
  cfg := loadConfigFrom(configFile)
  // Ensure data directories exist
  if err := ensureDir(cfg.ChunkDir); err != nil { log.Fatalf("failed to create chunk dir: %v", err) }
  if err := ensureDir(cfg.RaftDataDir); err != nil { log.Fatalf("failed to create raft dir: %v", err) }
  
  // Check if storage needs to be configured
  if cfg.EnableStorage {
    if !cfg.StorageConfigured {
      // First time setup
      fmt.Printf("🚀 Welcome to CloudNode!\n")
      fmt.Printf("This appears to be your first time running this agent.\n")
      
      // Get available disk space and prompt for initial allocation
      chunkDir := cfg.ChunkDir
      if chunkDir == "" {
        chunkDir = "."
      }
      
      availableGB, err := getAvailableDiskSpace(filepath.Dir(chunkDir))
      if err != nil {
        log.Printf("[agent] Warning: Could not determine available disk space: %v", err)
        availableGB = 100
      }
      
      allocatedGB := promptStorageAllocation(availableGB)
      cfg.MaxStorageGB = allocatedGB
      cfg.StorageConfigured = true
      
      if err := saveConfigWithStorage(cfg, configFile); err != nil {
        log.Printf("[agent] Warning: Could not save configuration: %v", err)
      } else {
        log.Printf("[agent] Configuration saved with %d GB storage allocation", allocatedGB)
      }
      
    } else {
      // Already configured - show current allocation and offer to increase
      chunkDir := cfg.ChunkDir
      if chunkDir == "" {
        chunkDir = "."
      }
      
      availableGB, err := getAvailableDiskSpace(filepath.Dir(chunkDir))
      if err != nil {
        availableGB = cfg.MaxStorageGB + 50 // Fallback
      }
      
      // Only prompt if there's room to increase
      if availableGB > cfg.MaxStorageGB + 1 {
        newAllocation := promptStorageUpdate(cfg.MaxStorageGB, availableGB)
        if newAllocation != cfg.MaxStorageGB {
          cfg.MaxStorageGB = newAllocation
          if err := saveConfigWithStorage(cfg, configFile); err != nil {
            log.Printf("[agent] Warning: Could not save updated configuration: %v", err)
          } else {
            log.Printf("[agent] Storage allocation updated to %d GB", newAllocation)
          }
        }
      } else {
        log.Printf("[agent] Current storage allocation: %d GB (no room to increase)", cfg.MaxStorageGB)
      }
    }
  }
  
  pub, _, err := loadOrCreateKey()
  if err != nil { panic(err) }
  pubPem := "PUB:" + base64.StdEncoding.EncodeToString(pub)

  log.Printf("[host-agent] Starting CloudNode Host Agent: %s", pubPem)
  log.Printf("[host-agent] Election enabled: %v", cfg.EnableElection)
  if cfg.EnableStorage {
    log.Printf("[host-agent] Storage enabled: %d GB allocated", cfg.MaxStorageGB)
  }

  var raftNode *election.RaftNode
  var coordService *coordinator.Service
  var wsClient *connect.Client

  if cfg.EnableElection {
    // Initialize Raft node for leader election
    log.Printf("[host-agent] Initializing Raft node: %s", cfg.NodeID)
    raftNode, err = election.NewRaftNode(cfg.NodeID, cfg.RaftBindAddr, cfg.RaftDataDir, cfg.Peers)
    if err != nil {
      panic(fmt.Sprintf("Failed to create Raft node: %v", err))
    }

    // Initialize coordinator service (will start when elected leader)
    coordService = coordinator.NewService(raftNode)

    // Monitor leadership changes
    go func() {
      isLeader := false
      ticker := time.NewTicker(1 * time.Second)
      defer ticker.Stop()

      for range ticker.C {
        currentlyLeader := raftNode.IsLeader()
        
        if currentlyLeader && !isLeader {
          // Became leader - start coordinator service
          log.Printf("[agent] Elected as leader! Starting coordinator service...")
          if err := coordService.Start(cfg.CoordinatorPort); err != nil {
            log.Printf("[agent] Failed to start coordinator service: %v", err)
          }
          
          // Stop WebSocket client if running (we're now the coordinator)
          if wsClient != nil {
            wsClient.Close()
            wsClient = nil
          }
          
        } else if !currentlyLeader && isLeader {
          // Lost leadership - stop coordinator service
          log.Printf("[agent] Lost leadership, stopping coordinator service...")
          coordService.Stop()
          
          // Start WebSocket client to connect to new leader
          go startStorageAgent(cfg, pubPem)
        }
        
        isLeader = currentlyLeader
      }
    }()

    // If not initially the leader, start as storage agent
    if !raftNode.IsLeader() {
      go startStorageAgent(cfg, pubPem)
    }

  } else {
    // Traditional mode - connect to external coordinator
    go startStorageAgent(cfg, pubPem)
  }

  // Keep main goroutine alive
  select {}
}

func startStorageAgent(cfg Config, pubPem string) {
  log.Printf("[agent] Starting storage agent mode")
  
  // Find coordinator (either external or elected leader)
  coordinatorURL := cfg.Coordinator
  if cfg.EnableElection {
    // TODO: Discover current leader and connect to it
    coordinatorURL = "http://127.0.0.1:" + cfg.CoordinatorPort
  }

  // Register with coordinator
  var r1 struct{ Nonce string `json:"nonce"` }
  if err := httpGetJSON(coordinatorURL+"/nonce?pubkey="+url.QueryEscape(pubPem), &r1); err != nil {
    log.Printf("[agent] Failed to get nonce: %v", err)
    return
  }

  registerPayload := map[string]any{"pubkey": pubPem}
  if err := postJSON(coordinatorURL+"/register-host", registerPayload, nil); err != nil {
    log.Printf("[agent] Failed to register: %v", err)
    return
  }
  
  log.Printf("[agent] Registered with coordinator: %s", pubPem)

  // Start WebSocket client
  wsURL := coordinatorURL
  u, _ := url.Parse(wsURL)
  u.Scheme = "ws"
  u.Path = "/ws"
  q := u.Query()
  q.Set("host", pubPem)
  u.RawQuery = q.Encode()
  wsFull := u.String()
  
  log.Printf("[agent] Connecting to coordinator WebSocket: %s", wsFull)
  client, err := connect.New(wsFull, cfg.ChunkDir)
  if err != nil {
    log.Printf("[agent] Failed to connect WebSocket: %v", err)
    return
  }
  
  go client.Run()

  // Heartbeat loop
  ticker := time.NewTicker(10 * time.Second)
  defer ticker.Stop()
  
  for range ticker.C {
    // Calculate current storage usage
    var usedStorageGB int64 = 0
    if cfg.EnableStorage && cfg.ChunkDir != "" {
      if info, err := os.Stat(cfg.ChunkDir); err == nil && info.IsDir() {
        if size, err := getDirSize(cfg.ChunkDir); err == nil {
          usedStorageGB = size / (1024 * 1024 * 1024) // Convert bytes to GB
        }
      }
    }
    
    hb := map[string]any{
      "pubkey": pubPem,
      "metrics": map[string]any{
        "storage_enabled": cfg.EnableStorage,
        "max_storage_gb": cfg.MaxStorageGB,
        "used_storage_gb": usedStorageGB,
        "available_storage_gb": cfg.MaxStorageGB - usedStorageGB,
        "storage_utilization": float64(usedStorageGB) / float64(cfg.MaxStorageGB) * 100,
      },
    }
    
    if err := postJSON(coordinatorURL+"/heartbeat", hb, nil); err != nil {
      log.Printf("[agent] Heartbeat failed: %v", err)
    }
  }
}
