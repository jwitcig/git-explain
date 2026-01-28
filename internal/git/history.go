package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type Commit struct {
	Hash    string
	Author  string
	Date    time.Time
	Subject string
	Body    string
}

type HistoryCollector struct {
	repoPath string
}

// NewHistoryCollector creates a new collector for the current directory
func NewHistoryCollector() (*HistoryCollector, error) {
	// Verify we're in a git repository
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("not in a git repository")
	}

	return &HistoryCollector{repoPath: "."}, nil
}

// GetCommits retrieves the last 50 commits from the current branch
func (h *HistoryCollector) GetCommits() ([]Commit, error) {
	// Get commit metadata (hash, author, date, subject)
	cmd := exec.Command("git", "log",
		"--pretty=format:%H|%an|%ai|%s",
		"--max-count", "50")
	cmd.Dir = h.repoPath

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git log failed: %w: %s", err, stderr.String())
	}

	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) == 0 || (len(lines) == 1 && lines[0] == "") {
		return nil, fmt.Errorf("no commits found in repository")
	}

	commits := make([]Commit, 0, len(lines))
	for _, line := range lines {
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "|", 4)
		if len(parts) != 4 {
			continue
		}

		date, err := time.Parse("2006-01-02 15:04:05 -0700", parts[2])
		if err != nil {
			// If parsing fails, use zero time
			date = time.Time{}
		}

		commit := Commit{
			Hash:    parts[0],
			Author:  parts[1],
			Date:    date,
			Subject: parts[3],
		}

		// Get commit body
		bodyCmd := exec.Command("git", "show", "--no-patch", "--format=%b", commit.Hash)
		bodyCmd.Dir = h.repoPath
		bodyOutput, err := bodyCmd.Output()
		if err == nil {
			commit.Body = strings.TrimSpace(string(bodyOutput))
		}

		commits = append(commits, commit)
	}

	return commits, nil
}

// FormatForClaude formats commits into a readable text format for Claude
func (h *HistoryCollector) FormatForClaude(commits []Commit) string {
	var buf bytes.Buffer

	buf.WriteString("=== Git Commit History ===\n")
	buf.WriteString(fmt.Sprintf("Total commits: %d\n\n", len(commits)))

	for i, commit := range commits {
		buf.WriteString(fmt.Sprintf("[Commit %d/%d]\n", i+1, len(commits)))
		buf.WriteString(fmt.Sprintf("Hash: %s\n", commit.Hash[:7])) // Abbreviated hash
		buf.WriteString(fmt.Sprintf("Author: %s\n", commit.Author))
		buf.WriteString(fmt.Sprintf("Date: %s\n", commit.Date.Format("2006-01-02")))
		buf.WriteString(fmt.Sprintf("Subject: %s\n", commit.Subject))

		if commit.Body != "" {
			buf.WriteString(fmt.Sprintf("Body: %s\n", commit.Body))
		}

		buf.WriteString("\n")
	}

	return buf.String()
}
