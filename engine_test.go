package main

import (
	"os"
	"testing"
)

func TestParseMarkdownFile(t *testing.T) {
	// 1. Setup a temporary file with mock journal data
	mockContent := `---
date: 2026-07-04
tags: [coding, test]
weight: 180.5
---
This is a test journal entry body.`

	tmpFile, err := os.CreateTemp("", "journal_test_*.md")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name()) // Clean up after the test finishes

	if _, err := tmpFile.Write([]byte(mockContent)); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	// 2. Run the actual parser function
	entry, err := parseMarkdownFile(tmpFile.Name())
	if err != nil {
		t.Fatalf("parseMarkdownFile failed: %v", err)
	}

	// 3. Assertions
	if entry.ID != "2026-07-04" {
		t.Errorf("Expected ID '2026-07-04', got '%s'", entry.ID)
	}

	if len(entry.Metadata.Tags) != 2 || entry.Metadata.Tags[0] != "coding" {
		t.Errorf("Tags parsed incorrectly: %v", entry.Metadata.Tags)
	}

	weight, ok := entry.Metadata.Metrics["weight"].(float64)
	if !ok || weight != 180.5 {
		t.Errorf("Expected metric weight to be 180.5, got %v", entry.Metadata.Metrics["weight"])
	}

	if entry.Body != "This is a test journal entry body." {
		t.Errorf("Body parsed incorrectly, got: '%s'", entry.Body)
	}
}

func TestToggleTaskInFile(t *testing.T) {
	initialContent := "Line 1\n- [ ] Fix the linear actuator\nLine 3"

	tmpFile, _ := os.CreateTemp("", "todo_test_*.md")
	defer os.Remove(tmpFile.Name())
	_ = os.WriteFile(tmpFile.Name(), []byte(initialContent), 0644)

	// Toggle line index 1 (the second line)
	toggleTaskInFile(tmpFile.Name(), 1)

	// Read content back and verify
	updatedContent, _ := os.ReadFile(tmpFile.Name())
	expected := "Line 1\n- [x] Fix the linear actuator\nLine 3"

	if string(updatedContent) != expected {
		t.Errorf("Expected:\n%s\n\nGot:\n%s", expected, string(updatedContent))
	}
}
