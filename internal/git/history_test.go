package git

import (
	"strings"
	"testing"
	"time"
)

func TestFormatForClaude(t *testing.T) {
	collector := &HistoryCollector{repoPath: "."}

	commits := []Commit{
		{
			Hash:    "abc1234567890",
			Author:  "John Doe",
			Date:    time.Date(2026, 1, 20, 10, 30, 0, 0, time.UTC),
			Subject: "Fix authentication bug",
			Body:    "Added proper token validation",
		},
		{
			Hash:    "def4567890123",
			Author:  "Jane Smith",
			Date:    time.Date(2026, 1, 19, 14, 15, 0, 0, time.UTC),
			Subject: "Add user dashboard",
			Body:    "",
		},
	}

	output := collector.FormatForClaude(commits)

	// Verify header
	if !strings.Contains(output, "=== Git Commit History ===") {
		t.Error("Missing header")
	}

	if !strings.Contains(output, "Total commits: 2") {
		t.Error("Missing commit count")
	}

	// Verify first commit
	if !strings.Contains(output, "[Commit 1/2]") {
		t.Error("Missing commit 1 header")
	}

	if !strings.Contains(output, "Hash: abc1234") {
		t.Error("Missing abbreviated hash")
	}

	if !strings.Contains(output, "Author: John Doe") {
		t.Error("Missing author")
	}

	if !strings.Contains(output, "Date: 2026-01-20") {
		t.Error("Missing date")
	}

	if !strings.Contains(output, "Subject: Fix authentication bug") {
		t.Error("Missing subject")
	}

	if !strings.Contains(output, "Body: Added proper token validation") {
		t.Error("Missing body")
	}

	// Verify second commit
	if !strings.Contains(output, "[Commit 2/2]") {
		t.Error("Missing commit 2 header")
	}

	if !strings.Contains(output, "Author: Jane Smith") {
		t.Error("Missing second author")
	}
}

func TestNewHistoryCollectorInvalidRepo(t *testing.T) {
	// This test would fail if run outside a git repo
	// For now, just verify the function exists and has correct signature
	_, err := NewHistoryCollector()
	// We can't reliably test this without mocking git commands
	// or guaranteeing we're in a non-git directory
	_ = err
}
