package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type CloudNodeClient struct {
	coordinatorURL string
	client         *http.Client
}

type UploadResponse struct {
	FileID   string `json:"file_id"`
	Chunks   int    `json:"chunks"`
	Size     int64  `json:"size"`
	Hash     string `json:"hash"`
	Message  string `json:"message"`
}

type FileInfo struct {
	FileID   string    `json:"file_id"`
	Name     string    `json:"name"`
	Size     int64     `json:"size"`
	Hash     string    `json:"hash"`
	Chunks   int       `json:"chunks"`
	Uploaded time.Time `json:"uploaded"`
}

func NewCloudNodeClient(coordinatorURL string) *CloudNodeClient {
	return &CloudNodeClient{
		coordinatorURL: coordinatorURL,
		client:         &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *CloudNodeClient) uploadFile(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	// Get file info
	stat, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to get file info: %v", err)
	}

	// Read file content
	content, err := io.ReadAll(file)
	if err != nil {
		return fmt.Errorf("failed to read file: %v", err)
	}

	// Calculate hash
	hash := sha256.Sum256(content)
	hashStr := base64.StdEncoding.EncodeToString(hash[:])

	// Prepare upload data
	uploadData := map[string]interface{}{
		"file_name": filepath.Base(filePath),
		"file_size": stat.Size(),
		"file_hash": hashStr,
		"content":   base64.StdEncoding.EncodeToString(content),
	}

	jsonData, err := json.Marshal(uploadData)
	if err != nil {
		return fmt.Errorf("failed to marshal upload data: %v", err)
	}

	// Send upload request
	resp, err := c.client.Post(c.coordinatorURL+"/upload", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to upload file: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("upload failed with status: %d", resp.StatusCode)
	}

	var uploadResp UploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&uploadResp); err != nil {
		return fmt.Errorf("failed to decode response: %v", err)
	}

	fmt.Printf("✅ File uploaded successfully!\n")
	fmt.Printf("   File ID: %s\n", uploadResp.FileID)
	fmt.Printf("   Size: %d bytes\n", uploadResp.Size)
	fmt.Printf("   Chunks: %d\n", uploadResp.Chunks)
	fmt.Printf("   Hash: %s\n", uploadResp.Hash)

	return nil
}

func (c *CloudNodeClient) listFiles() error {
	resp, err := c.client.Get(c.coordinatorURL + "/files")
	if err != nil {
		return fmt.Errorf("failed to list files: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("list files failed with status: %d", resp.StatusCode)
	}

	var files []FileInfo
	if err := json.NewDecoder(resp.Body).Decode(&files); err != nil {
		return fmt.Errorf("failed to decode response: %v", err)
	}

	if len(files) == 0 {
		fmt.Printf("📁 No files stored in CloudNode network\n")
		return nil
	}

	fmt.Printf("📁 Files in CloudNode Network:\n")
	fmt.Printf("=====================================\n")
	for i, file := range files {
		fmt.Printf("%d. %s\n", i+1, file.Name)
		fmt.Printf("   ID: %s\n", file.FileID)
		fmt.Printf("   Size: %d bytes\n", file.Size)
		fmt.Printf("   Chunks: %d\n", file.Chunks)
		fmt.Printf("   Uploaded: %s\n", file.Uploaded.Format("2006-01-02 15:04:05"))
		fmt.Printf("\n")
	}

	return nil
}

func (c *CloudNodeClient) downloadFile(fileID, outputPath string) error {
	resp, err := c.client.Get(c.coordinatorURL + "/download/" + fileID)
	if err != nil {
		return fmt.Errorf("failed to download file: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	// Create output file
	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %v", err)
	}
	defer outFile.Close()

	// Copy content
	_, err = io.Copy(outFile, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to write file: %v", err)
	}

	fmt.Printf("✅ File downloaded successfully to: %s\n", outputPath)
	return nil
}

func (c *CloudNodeClient) getNetworkStatus() error {
	resp, err := c.client.Get(c.coordinatorURL + "/hosts")
	if err != nil {
		return fmt.Errorf("failed to get network status: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("network status failed with status: %d", resp.StatusCode)
	}

	var hosts []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&hosts); err != nil {
		return fmt.Errorf("failed to decode response: %v", err)
	}

	fmt.Printf("🌐 CloudNode Network Status:\n")
	fmt.Printf("============================\n")
	fmt.Printf("Connected Host Agents: %d\n\n", len(hosts))

	for i, host := range hosts {
		fmt.Printf("Host Agent %d:\n", i+1)
		if pubkey, ok := host["pubkey"].(string); ok {
			fmt.Printf("  ID: %s\n", pubkey[:20]+"...")
		}
		if online, ok := host["online"].(bool); ok {
			status := "🔴 Offline"
			if online {
				status = "🟢 Online"
			}
			fmt.Printf("  Status: %s\n", status)
		}
		if metrics, ok := host["metrics"].(map[string]interface{}); ok {
			if maxStorage, ok := metrics["max_storage_gb"].(float64); ok {
				fmt.Printf("  Storage: %.0f GB allocated\n", maxStorage)
			}
			if usedStorage, ok := metrics["used_storage_gb"].(float64); ok {
				fmt.Printf("  Used: %.0f GB\n", usedStorage)
			}
		}
		fmt.Printf("\n")
	}

	return nil
}

func printUsage() {
	fmt.Printf("🌐 CloudNode Client - Store data in the distributed network\n")
	fmt.Printf("===========================================================\n\n")
	fmt.Printf("Usage: cloudnode-client [command] [options]\n\n")
	fmt.Printf("Commands:\n")
	fmt.Printf("  upload <file>           Upload a file to CloudNode network\n")
	fmt.Printf("  download <id> <output>  Download a file by ID\n")
	fmt.Printf("  list                    List all stored files\n")
	fmt.Printf("  status                  Show network status\n")
	fmt.Printf("  interactive             Start interactive mode\n")
	fmt.Printf("\nExamples:\n")
	fmt.Printf("  cloudnode-client upload document.pdf\n")
	fmt.Printf("  cloudnode-client list\n")
	fmt.Printf("  cloudnode-client status\n")
	fmt.Printf("  cloudnode-client interactive\n")
}

func (c *CloudNodeClient) interactiveMode() {
	reader := bufio.NewReader(os.Stdin)
	
	fmt.Printf("🌐 CloudNode Interactive Client\n")
	fmt.Printf("===============================\n")
	fmt.Printf("Connected to: %s\n\n", c.coordinatorURL)
	
	for {
		fmt.Printf("CloudNode> ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		
		if input == "" {
			continue
		}
		
		parts := strings.Fields(input)
		command := parts[0]
		
		switch command {
		case "upload":
			if len(parts) < 2 {
				fmt.Printf("Usage: upload <file>\n")
				continue
			}
			if err := c.uploadFile(parts[1]); err != nil {
				fmt.Printf("❌ Upload failed: %v\n", err)
			}
			
		case "list":
			if err := c.listFiles(); err != nil {
				fmt.Printf("❌ List failed: %v\n", err)
			}
			
		case "download":
			if len(parts) < 3 {
				fmt.Printf("Usage: download <file_id> <output_path>\n")
				continue
			}
			if err := c.downloadFile(parts[1], parts[2]); err != nil {
				fmt.Printf("❌ Download failed: %v\n", err)
			}
			
		case "status":
			if err := c.getNetworkStatus(); err != nil {
				fmt.Printf("❌ Status failed: %v\n", err)
			}
			
		case "help":
			fmt.Printf("Commands: upload, download, list, status, quit\n")
			
		case "quit", "exit":
			fmt.Printf("👋 Goodbye!\n")
			return
			
		default:
			fmt.Printf("Unknown command: %s (type 'help' for commands)\n", command)
		}
		fmt.Printf("\n")
	}
}

func main() {
	coordinatorURL := "http://localhost:8080"
	
	// Allow custom coordinator URL via environment variable
	if envURL := os.Getenv("CLOUDNODE_COORDINATOR"); envURL != "" {
		coordinatorURL = envURL
	}
	
	client := NewCloudNodeClient(coordinatorURL)
	
	if len(os.Args) < 2 {
		printUsage()
		return
	}
	
	command := os.Args[1]
	
	switch command {
	case "upload":
		if len(os.Args) < 3 {
			fmt.Printf("Usage: cloudnode-client upload <file>\n")
			return
		}
		if err := client.uploadFile(os.Args[2]); err != nil {
			log.Fatalf("Upload failed: %v", err)
		}
		
	case "list":
		if err := client.listFiles(); err != nil {
			log.Fatalf("List failed: %v", err)
		}
		
	case "download":
		if len(os.Args) < 4 {
			fmt.Printf("Usage: cloudnode-client download <file_id> <output_path>\n")
			return
		}
		if err := client.downloadFile(os.Args[2], os.Args[3]); err != nil {
			log.Fatalf("Download failed: %v", err)
		}
		
	case "status":
		if err := client.getNetworkStatus(); err != nil {
			log.Fatalf("Status failed: %v", err)
		}
		
	case "interactive":
		client.interactiveMode()
		
	default:
		printUsage()
	}
}
