package claude

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

const systemPrompt = `You are analyzing git commit history. Your response will be spoken aloud via text-to-speech.

CRITICAL CONSTRAINTS:
- Be extremely concise: 75-125 words maximum (30-45 seconds of speech)
- Use natural, conversational language
- Avoid reading commit hashes, file paths, or technical jargon verbatim
- Focus on high-level changes and their purpose
- NO markdown formatting (no asterisks, code blocks, headers)
- Spell out numbers when it aids clarity (e.g., "three commits" not "3 commits")
- Use complete sentences

The user will ask a question about the commit history below.
Provide a brief, clear, speakable answer.`

type ClaudeCLI struct {
	cliPath string
}

// NewClaudeCLI creates a new Claude CLI wrapper
func NewClaudeCLI() (*ClaudeCLI, error) {
	path, err := findClaudeCLI()
	if err != nil {
		return nil, err
	}

	return &ClaudeCLI{cliPath: path}, nil
}

// AnalyzeHistory sends git history and user query to Claude CLI
func (c *ClaudeCLI) AnalyzeHistory(gitHistory string, userQuery string) (string, error) {
	// Build the full prompt
	prompt := fmt.Sprintf("%s\n\n=== GIT HISTORY ===\n%s\n\n=== USER QUESTION ===\n%s",
		systemPrompt, gitHistory, userQuery)

	// Execute claude --model sonnet --print with prompt from stdin
	cmd := exec.Command(c.cliPath, "--model", "sonnet", "--print")
	cmd.Stdin = strings.NewReader(prompt)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("claude CLI execution failed: %w\nStderr: %s", err, stderr.String())
	}

	// Parse response (strip ANSI codes, extract content)
	response := stripANSI(stdout.String())
	response = strings.TrimSpace(response)

	if response == "" {
		return "", fmt.Errorf("claude returned empty response")
	}

	return response, nil
}

// findClaudeCLI locates the claude CLI executable
func findClaudeCLI() (string, error) {
	// Check common locations
	paths := []string{
		os.ExpandEnv("$HOME/.local/bin/claude"),
		"/usr/local/bin/claude",
	}

	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}

	// Check PATH
	path, err := exec.LookPath("claude")
	if err != nil {
		return "", fmt.Errorf("claude CLI not found; install from claude.ai/code")
	}

	return path, nil
}

// stripANSI removes ANSI escape codes from text
func stripANSI(str string) string {
	ansiRegex := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	return ansiRegex.ReplaceAllString(str, "")
}
