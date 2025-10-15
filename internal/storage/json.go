package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/vairabarath/tdo/internal/models"
)

// AppData represents the complete application state
type AppData struct {
	Projects  []models.Project `json:"projects"`
	Todos     []models.Todo    `json:"todos"`
	LastSaved time.Time        `json:"last_saved"`
	Version   string           `json:"version"`
}

const (
	// AppVersion is the current version of the data format
	AppVersion = "1.0.0"

	// DefaultFilename is the default name for the data file
	DefaultFilename = "todo-data.json"

	// BackupSuffix is appended to backup files
	BackupSuffix = ".backup"
)

// GetDataFilePath returns the full path to the data file
func GetDataFilePath(filename string) (string, error) {
	// Get user's home directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	// Create .todo-tui directory if it doesn't exist
	dataDir := filepath.Join(homeDir, ".tdo")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create data directory: %w", err)
	}

	return filepath.Join(dataDir, filename), nil
}

// Save writes the current application state to a JSON file
func Save(projects []models.Project, todos []models.Todo, filename string) error {
	if filename == "" {
		filename = DefaultFilename
	}

	filePath, err := GetDataFilePath(filename)
	if err != nil {
		return err
	}

	// Create backup if file exists
	if _, err := os.Stat(filePath); err == nil {
		if err := CreateBackup(filePath); err != nil {
			// Log warning but continue with save
			fmt.Printf("Warning: failed to create backup: %v\n", err)
		}
	}

	// Prepare data structure
	data := AppData{
		Projects:  projects,
		Todos:     todos,
		LastSaved: time.Now(),
		Version:   AppVersion,
	}

	// Marshal with indentation for readability
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	// Write to file with secure permissions (user read/write only)
	if err := os.WriteFile(filePath, jsonData, 0600); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// Load reads application state from a JSON file
func Load(filename string) ([]models.Project, []models.Todo, error) {
	if filename == "" {
		filename = DefaultFilename
	}

	filePath, err := GetDataFilePath(filename)
	if err != nil {
		return nil, nil, err
	}

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		// Return empty data instead of error for new installations
		return []models.Project{}, []models.Todo{}, nil
	}

	// Read file
	jsonData, err := os.ReadFile(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Validate JSON before unmarshaling
	if !json.Valid(jsonData) {
		return nil, nil, fmt.Errorf("invalid JSON data in file")
	}

	// Unmarshal data
	var data AppData
	if err := json.Unmarshal(jsonData, &data); err != nil {
		return nil, nil, fmt.Errorf("failed to unmarshal data: %w", err)
	}

	// Version check (can be extended for migrations)
	if data.Version != AppVersion {
		fmt.Printf("Warning: data version mismatch (file: %s, app: %s)\n",
			data.Version, AppVersion)
	}

	return data.Projects, data.Todos, nil
}

// CreateBackup creates a backup of the current data file
func CreateBackup(filePath string) error {
	// Read existing file
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file for backup: %w", err)
	}

	// Create backup filename with timestamp
	timestamp := time.Now().Format("20060102_150405")
	backupPath := fmt.Sprintf("%s%s_%s", filePath, BackupSuffix, timestamp)

	// Write backup
	if err := os.WriteFile(backupPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write backup: %w", err)
	}

	return nil
}

// Export exports data to a custom location
func Export(projects []models.Project, todos []models.Todo, exportPath string) error {
	data := AppData{
		Projects:  projects,
		Todos:     todos,
		LastSaved: time.Now(),
		Version:   AppVersion,
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	if err := os.WriteFile(exportPath, jsonData, 0600); err != nil {
		return fmt.Errorf("failed to export file: %w", err)
	}

	return nil
}

// Import imports data from a custom location
func Import(importPath string) ([]models.Project, []models.Todo, error) {
	jsonData, err := os.ReadFile(importPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read import file: %w", err)
	}

	if !json.Valid(jsonData) {
		return nil, nil, fmt.Errorf("invalid JSON in import file")
	}

	var data AppData
	if err := json.Unmarshal(jsonData, &data); err != nil {
		return nil, nil, fmt.Errorf("failed to unmarshal import data: %w", err)
	}

	return data.Projects, data.Todos, nil
}

// ListBackups returns a list of available backup files
func ListBackups(filename string) ([]string, error) {
	if filename == "" {
		filename = DefaultFilename
	}

	filePath, err := GetDataFilePath(filename)
	if err != nil {
		return nil, err
	}

	dir := filepath.Dir(filePath)
	pattern := filepath.Base(filePath) + BackupSuffix + "_*"

	matches, err := filepath.Glob(filepath.Join(dir, pattern))
	if err != nil {
		return nil, fmt.Errorf("failed to list backups: %w", err)
	}

	return matches, nil
}

// CleanOldBackups removes backup files older than the specified number of days
func CleanOldBackups(filename string, daysToKeep int) error {
	backups, err := ListBackups(filename)
	if err != nil {
		return err
	}

	cutoff := time.Now().AddDate(0, 0, -daysToKeep)

	for _, backup := range backups {
		info, err := os.Stat(backup)
		if err != nil {
			continue
		}

		if info.ModTime().Before(cutoff) {
			if err := os.Remove(backup); err != nil {
				fmt.Printf("Warning: failed to remove old backup %s: %v\n", backup, err)
			}
		}
	}

	return nil
}

// AutoSave provides automatic saving functionality
type AutoSaver struct {
	filename    string
	interval    time.Duration
	stopChan    chan struct{}
	getDataFunc func() ([]models.Project, []models.Todo)
}

// NewAutoSaver creates a new AutoSaver instance
func NewAutoSaver(filename string, interval time.Duration,
	getDataFunc func() ([]models.Project, []models.Todo)) *AutoSaver {
	return &AutoSaver{
		filename:    filename,
		interval:    interval,
		stopChan:    make(chan struct{}),
		getDataFunc: getDataFunc,
	}
}

// Start begins automatic saving
func (as *AutoSaver) Start() {
	ticker := time.NewTicker(as.interval)
	go func() {
		for {
			select {
			case <-ticker.C:
				projects, todos := as.getDataFunc()
				if err := Save(projects, todos, as.filename); err != nil {
					fmt.Printf("Auto-save failed: %v\n", err)
				}
			case <-as.stopChan:
				ticker.Stop()
				return
			}
		}
	}()
}

// Stop halts automatic saving
func (as *AutoSaver) Stop() {
	close(as.stopChan)
}

// GetStats returns statistics about the data file
func GetStats(filename string) (map[string]interface{}, error) {
	if filename == "" {
		filename = DefaultFilename
	}

	filePath, err := GetDataFilePath(filename)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]interface{}{
				"exists": false,
			}, nil
		}
		return nil, err
	}

	projects, todos, err := Load(filename)
	if err != nil {
		return nil, err
	}

	completed := 0
	for _, todo := range todos {
		if todo.Completed {
			completed++
		}
	}

	return map[string]any{
		"exists":         true,
		"path":           filePath,
		"size":           info.Size(),
		"modified":       info.ModTime(),
		"total_projects": len(projects),
		"total_todos":    len(todos),
		"completed":      completed,
		"pending":        len(todos) - completed,
	}, nil
}
