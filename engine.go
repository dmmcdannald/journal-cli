package main

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
	_ "modernc.org/sqlite"
)

type Frontmatter struct {
	Date    string         `yaml:"date"`
	Tags    []string       `yaml:"tags"`
	Metrics map[string]any `yaml:",inline"`
}

type Entry struct {
	ID       string
	Path     string
	Metadata Frontmatter
	Body     string
}

func parseMarkdownFile(path string) (*Entry, error) {
	contentBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// 1. Normalize line endings
	content := strings.ReplaceAll(string(contentBytes), "\r\n", "\n")
	id := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))

	// 2. Ensure the file actually has frontmatter separators
	// We look for the first index, but clean up leading whitespace/newlines first
	trimmedContent := strings.TrimSpace(content)
	if !strings.HasPrefix(trimmedContent, "---") {
		// No frontmatter header at all, treat whole file as body
		return &Entry{ID: id, Path: path, Body: content}, nil
	}

	// 3. Split by "---" safely by stripping the very first prefix first
	// This guarantees parts[0] is strictly the inner YAML block
	rawYAMLAndBody := strings.TrimPrefix(trimmedContent, "---")
	parts := strings.SplitN(rawYAMLAndBody, "\n---", 2)

	if len(parts) < 2 {
		// Found an opening --- but no closing ---
		return &Entry{ID: id, Path: path, Body: content}, nil
	}

	yamlBlock := strings.TrimSpace(parts[0])
	bodyBlock := strings.TrimSpace(parts[1])

	// 4. Parse the isolated YAML block
	var fm Frontmatter
	if err := yaml.Unmarshal([]byte(yamlBlock), &fm); err != nil {
		return nil, fmt.Errorf("yaml block content:\n%s\nerror: %w", yamlBlock, err)
	}

	if fm.Date != "" {
		id = fm.Date
	}

	return &Entry{
		ID:       id,
		Path:     path,
		Metadata: fm,
		Body:     bodyBlock,
	}, nil
}

func initDB(db *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS entries (id TEXT PRIMARY KEY, file_path TEXT, body TEXT);`,
		`CREATE TABLE IF NOT EXISTS metrics (entry_id TEXT, metric_name TEXT, metric_value REAL, PRIMARY KEY(entry_id, metric_name));`,
		`CREATE TABLE IF NOT EXISTS tags (entry_id TEXT, tag TEXT, PRIMARY KEY(entry_id, tag));`,
	}
	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func syncCache(db *sql.DB, notesDir string) error {
	fmt.Println("Clearing cache tables...")
	db.Exec("DELETE FROM entries;")
	db.Exec("DELETE FROM metrics;")
	db.Exec("DELETE FROM tags;")

	// Check if directory actually exists
	if _, err := os.Stat(notesDir); os.IsNotExist(err) {
		return fmt.Errorf("notes directory does not exist: %s", notesDir)
	}

	err := filepath.Walk(notesDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		fmt.Printf("Found file: %s\n", path)

		// Ensure extension check isn't failing on hidden or capital extensions
		if !strings.HasSuffix(strings.ToLower(path), ".md") {
			fmt.Printf("-> Skipping %s (Not a .md file)\n", path)
			return nil
		}

		entry, err := parseMarkdownFile(path)
		if err != nil {
			fmt.Printf("-> Error parsing %s: %v\n", path, err)
			return nil
		}

		// Let's verify what was actually extracted
		fmt.Printf("-> Parsed ID: %s | Tags: %v | Metrics found: %d\n", entry.ID, entry.Metadata.Tags, len(entry.Metadata.Metrics))

		// Insert into SQLite
		_, err = db.Exec("INSERT OR REPLACE INTO entries (id, file_path, body) VALUES (?, ?, ?);", entry.ID, entry.Path, entry.Body)
		if err != nil {
			return fmt.Errorf("failed inserting entry %s: %w", entry.ID, err)
		}

		for _, tag := range entry.Metadata.Tags {
			db.Exec("INSERT OR IGNORE INTO tags (entry_id, tag) VALUES (?, ?);", entry.ID, strings.ToLower(tag))
		}

		for k, v := range entry.Metadata.Metrics {
			// Check if the type is being read as float64 or int
			var floatVal float64
			switch val := v.(type) {
			case float64:
				floatVal = val
			case int:
				floatVal = float64(val)
			default:
				fmt.Printf("   -> Metric '%s' skipped (Value %v is not a number)\n", k, v)
				continue
			}

			_, err = db.Exec("INSERT OR REPLACE INTO metrics (entry_id, metric_name, metric_value) VALUES (?, ?, ?);", entry.ID, k, floatVal)
			if err != nil {
				fmt.Printf("   -> Error saving metric %s: %v\n", k, err)
			} else {
				fmt.Printf("   -> Saved metric: %s = %f\n", k, floatVal)
			}
		}

		return nil
	})
	return err
}

func openInNeovim(filePath string) error {
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		initialTemplate := []byte("---\ndate: " + time.Now().Format("2006-01-02") + "\ntags: []\n---\n\n")
		if err := os.WriteFile(filePath, initialTemplate, 0644); err != nil {
			return fmt.Errorf("failed to create initial file template: %w", err)
		}
	}

	cmd := exec.Command("nvim", filePath)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("Opening %s in Neovim...\n", filepath.Base(filePath))
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("neovim exited with an error: %w", err)
	}
	return nil
}
