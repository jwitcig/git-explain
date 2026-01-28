package claude

import (
	"strings"
	"testing"
)

func TestStripANSI(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "no ANSI codes",
			input:    "plain text",
			expected: "plain text",
		},
		{
			name:     "color codes",
			input:    "\x1b[31mred text\x1b[0m",
			expected: "red text",
		},
		{
			name:     "multiple codes",
			input:    "\x1b[1m\x1b[32mbold green\x1b[0m normal",
			expected: "bold green normal",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := stripANSI(tt.input)
			if result != tt.expected {
				t.Errorf("stripANSI() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestSystemPrompt(t *testing.T) {
	// Verify system prompt contains critical constraints
	constraints := []string{
		"75-125 words",
		"conversational language",
		"NO markdown formatting",
		"speakable",
	}

	for _, constraint := range constraints {
		if !strings.Contains(systemPrompt, constraint) {
			t.Errorf("System prompt missing constraint: %s", constraint)
		}
	}
}

func TestFindClaudeCLI(t *testing.T) {
	// This test verifies the function exists
	// Actual behavior depends on system configuration
	_, err := findClaudeCLI()
	// We can't reliably test this without mocking the filesystem
	// Just ensure it returns a string or error
	_ = err
}
