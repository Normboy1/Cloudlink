package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Database struct {
	db *sql.DB
}

type FileRecord struct {
	ID          string    `json:"id"`
	OwnerID     string    `json:"owner_id"`
	Filename    string    `json:"filename"`
	TotalSize   int64     `json:"total_size"`
	ChunkCount  int       `json:"chunk_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ChunkRecord struct {
	ID        string    `json:"id"`
	FileID    string    `json:"file_id"`
	Index     int       `json:"index"`
	Hash      string    `json:"hash"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"created_at"`
}

type ChunkLocation struct {
	ChunkID   string    `json:"chunk_id"`
	HostID    string    `json:"host_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type HostRecord struct {
	ID        string                 `json:"id"`
	Pubkey    string                 `json:"pubkey"`
	Address   string                 `json:"address"`
	Online    bool                   `json:"online"`
	LastSeen  time.Time              `json:"last_seen"`
	Metrics   map[string]interface{} `json:"metrics"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

func NewDatabase(dbPath string) (*Database, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}

	database := &Database{db: db}
	if err := database.createTables(); err != nil {
		return nil, fmt.Errorf("failed to create tables: %v", err)
	}

	return database, nil
}

func (d *Database) createTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS files (
			id TEXT PRIMARY KEY,
			owner_id TEXT NOT NULL,
			filename TEXT NOT NULL,
			total_size INTEGER NOT NULL,
			chunk_count INTEGER NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS chunks (
			id TEXT PRIMARY KEY,
			file_id TEXT,
			chunk_index INTEGER NOT NULL,
			hash TEXT NOT NULL,
			size INTEGER NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (file_id) REFERENCES files(id)
		)`,
		`CREATE TABLE IF NOT EXISTS chunk_locations (
			chunk_id TEXT,
			host_id TEXT,
			status TEXT DEFAULT 'pending',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (chunk_id, host_id),
			FOREIGN KEY (chunk_id) REFERENCES chunks(id),
			FOREIGN KEY (host_id) REFERENCES hosts(id)
		)`,
		`CREATE TABLE IF NOT EXISTS hosts (
			id TEXT PRIMARY KEY,
			pubkey TEXT UNIQUE NOT NULL,
			address TEXT,
			online BOOLEAN DEFAULT FALSE,
			last_seen DATETIME,
			metrics TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_files_owner ON files(owner_id)`,
		`CREATE INDEX IF NOT EXISTS idx_chunks_file ON chunks(file_id)`,
		`CREATE INDEX IF NOT EXISTS idx_chunks_hash ON chunks(hash)`,
		`CREATE INDEX IF NOT EXISTS idx_chunk_locations_chunk ON chunk_locations(chunk_id)`,
		`CREATE INDEX IF NOT EXISTS idx_chunk_locations_host ON chunk_locations(host_id)`,
		`CREATE INDEX IF NOT EXISTS idx_hosts_pubkey ON hosts(pubkey)`,
	}

	for _, query := range queries {
		if _, err := d.db.Exec(query); err != nil {
			return fmt.Errorf("failed to execute query %s: %v", query, err)
		}
	}

	return nil
}

// File operations
func (d *Database) CreateFile(file *FileRecord) error {
	query := `INSERT INTO files (id, owner_id, filename, total_size, chunk_count) 
			  VALUES (?, ?, ?, ?, ?)`
	_, err := d.db.Exec(query, file.ID, file.OwnerID, file.Filename, file.TotalSize, file.ChunkCount)
	return err
}

func (d *Database) GetFile(fileID string) (*FileRecord, error) {
	query := `SELECT id, owner_id, filename, total_size, chunk_count, created_at, updated_at 
			  FROM files WHERE id = ?`
	row := d.db.QueryRow(query, fileID)

	file := &FileRecord{}
	err := row.Scan(&file.ID, &file.OwnerID, &file.Filename, &file.TotalSize, 
					&file.ChunkCount, &file.CreatedAt, &file.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return file, nil
}

func (d *Database) GetFilesByOwner(ownerID string) ([]*FileRecord, error) {
	query := `SELECT id, owner_id, filename, total_size, chunk_count, created_at, updated_at 
			  FROM files WHERE owner_id = ? ORDER BY created_at DESC`
	rows, err := d.db.Query(query, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []*FileRecord
	for rows.Next() {
		file := &FileRecord{}
		err := rows.Scan(&file.ID, &file.OwnerID, &file.Filename, &file.TotalSize,
						&file.ChunkCount, &file.CreatedAt, &file.UpdatedAt)
		if err != nil {
			return nil, err
		}
		files = append(files, file)
	}

	return files, nil
}

// Chunk operations
func (d *Database) CreateChunk(chunk *ChunkRecord) error {
	query := `INSERT INTO chunks (id, file_id, chunk_index, hash, size) 
			  VALUES (?, ?, ?, ?, ?)`
	_, err := d.db.Exec(query, chunk.ID, chunk.FileID, chunk.Index, chunk.Hash, chunk.Size)
	return err
}

func (d *Database) GetChunk(chunkID string) (*ChunkRecord, error) {
	query := `SELECT id, file_id, chunk_index, hash, size, created_at 
			  FROM chunks WHERE id = ?`
	row := d.db.QueryRow(query, chunkID)

	chunk := &ChunkRecord{}
	err := row.Scan(&chunk.ID, &chunk.FileID, &chunk.Index, &chunk.Hash, &chunk.Size, &chunk.CreatedAt)
	if err != nil {
		return nil, err
	}

	return chunk, nil
}

func (d *Database) GetChunksByFile(fileID string) ([]*ChunkRecord, error) {
	query := `SELECT id, file_id, chunk_index, hash, size, created_at 
			  FROM chunks WHERE file_id = ? ORDER BY chunk_index`
	rows, err := d.db.Query(query, fileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chunks []*ChunkRecord
	for rows.Next() {
		chunk := &ChunkRecord{}
		err := rows.Scan(&chunk.ID, &chunk.FileID, &chunk.Index, &chunk.Hash, &chunk.Size, &chunk.CreatedAt)
		if err != nil {
			return nil, err
		}
		chunks = append(chunks, chunk)
	}

	return chunks, nil
}

// Host operations
func (d *Database) UpsertHost(host *HostRecord) error {
	metricsJSON, _ := json.Marshal(host.Metrics)
	
	query := `INSERT INTO hosts (id, pubkey, address, online, last_seen, metrics) 
			  VALUES (?, ?, ?, ?, ?, ?)
			  ON CONFLICT(pubkey) DO UPDATE SET
			  address = excluded.address,
			  online = excluded.online,
			  last_seen = excluded.last_seen,
			  metrics = excluded.metrics,
			  updated_at = CURRENT_TIMESTAMP`
	
	_, err := d.db.Exec(query, host.ID, host.Pubkey, host.Address, host.Online, host.LastSeen, string(metricsJSON))
	return err
}

func (d *Database) GetHost(hostID string) (*HostRecord, error) {
	query := `SELECT id, pubkey, address, online, last_seen, metrics, created_at, updated_at 
			  FROM hosts WHERE id = ?`
	row := d.db.QueryRow(query, hostID)

	host := &HostRecord{}
	var metricsJSON string
	err := row.Scan(&host.ID, &host.Pubkey, &host.Address, &host.Online, &host.LastSeen,
					&metricsJSON, &host.CreatedAt, &host.UpdatedAt)
	if err != nil {
		return nil, err
	}

	json.Unmarshal([]byte(metricsJSON), &host.Metrics)
	return host, nil
}

func (d *Database) GetAllHosts() ([]*HostRecord, error) {
	query := `SELECT id, pubkey, address, online, last_seen, metrics, created_at, updated_at 
			  FROM hosts ORDER BY created_at`
	rows, err := d.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hosts []*HostRecord
	for rows.Next() {
		host := &HostRecord{}
		var metricsJSON string
		err := rows.Scan(&host.ID, &host.Pubkey, &host.Address, &host.Online, &host.LastSeen,
						&metricsJSON, &host.CreatedAt, &host.UpdatedAt)
		if err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(metricsJSON), &host.Metrics)
		hosts = append(hosts, host)
	}

	return hosts, nil
}

// Chunk location operations
func (d *Database) AddChunkLocation(location *ChunkLocation) error {
	query := `INSERT INTO chunk_locations (chunk_id, host_id, status) 
			  VALUES (?, ?, ?)
			  ON CONFLICT(chunk_id, host_id) DO UPDATE SET
			  status = excluded.status,
			  updated_at = CURRENT_TIMESTAMP`
	_, err := d.db.Exec(query, location.ChunkID, location.HostID, location.Status)
	return err
}

func (d *Database) GetChunkLocations(chunkID string) ([]*ChunkLocation, error) {
	query := `SELECT chunk_id, host_id, status, created_at, updated_at 
			  FROM chunk_locations WHERE chunk_id = ?`
	rows, err := d.db.Query(query, chunkID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var locations []*ChunkLocation
	for rows.Next() {
		location := &ChunkLocation{}
		err := rows.Scan(&location.ChunkID, &location.HostID, &location.Status,
						&location.CreatedAt, &location.UpdatedAt)
		if err != nil {
			return nil, err
		}
		locations = append(locations, location)
	}

	return locations, nil
}

// Cleanup operations
func (d *Database) CleanupStaleHosts(timeout time.Duration) error {
	query := `UPDATE hosts SET online = FALSE 
			  WHERE last_seen < ? AND online = TRUE`
	cutoff := time.Now().Add(-timeout)
	_, err := d.db.Exec(query, cutoff)
	if err != nil {
		log.Printf("[db] Failed to cleanup stale hosts: %v", err)
	}
	return err
}

func (d *Database) GetStorageStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total files
	var totalFiles int64
	d.db.QueryRow("SELECT COUNT(*) FROM files").Scan(&totalFiles)
	stats["total_files"] = totalFiles

	// Total chunks
	var totalChunks int64
	d.db.QueryRow("SELECT COUNT(*) FROM chunks").Scan(&totalChunks)
	stats["total_chunks"] = totalChunks

	// Total storage
	var totalStorage int64
	d.db.QueryRow("SELECT COALESCE(SUM(total_size), 0) FROM files").Scan(&totalStorage)
	stats["total_storage_bytes"] = totalStorage

	// Online hosts
	var onlineHosts int64
	d.db.QueryRow("SELECT COUNT(*) FROM hosts WHERE online = TRUE").Scan(&onlineHosts)
	stats["online_hosts"] = onlineHosts

	// Total hosts
	var totalHosts int64
	d.db.QueryRow("SELECT COUNT(*) FROM hosts").Scan(&totalHosts)
	stats["total_hosts"] = totalHosts

	return stats, nil
}

func (d *Database) Close() error {
	return d.db.Close()
}
