package cli

import (
	"fmt"
	"os"

	"commit-speaker/internal/claude"
	"commit-speaker/internal/git"
	"commit-speaker/internal/tts"

	"github.com/spf13/cobra"
)

var textOnly bool

var rootCmd = &cobra.Command{
	Use:   "commit-speaker [query]",
	Short: "Analyze git commit history using Claude and speak the response",
	Long: `commit-speaker analyzes your git commit history using Claude Code CLI
and speaks the response via macOS text-to-speech.

Examples:
  commit-speaker "What changed this week?"
  commit-speaker "Summarize the latest commits"
  commit-speaker --text-only "Describe recent work"`,
	Args: cobra.ExactArgs(1),
	RunE: run,
}

func init() {
	rootCmd.Flags().BoolVar(&textOnly, "text-only", false, "Print response only, skip speech output")
}

// Execute runs the root command
func Execute() error {
	return rootCmd.Execute()
}

func run(cmd *cobra.Command, args []string) error {
	userQuery := args[0]

	// 1. Validate git repository exists
	collector, err := git.NewHistoryCollector()
	if err != nil {
		return usageError("not in a git repository", "Run this command from within a git repository")
	}

	// 2. Gather last 50 commits from current branch
	commits, err := collector.GetCommits()
	if err != nil {
		return usageError(err.Error(), "Try running 'git log' to verify repository has commits")
	}

	// 3. Format commits for Claude
	gitHistory := collector.FormatForClaude(commits)

	// 4. Send to Claude Code CLI
	claudeCLI, err := claude.NewClaudeCLI()
	if err != nil {
		return usageError(err.Error(), "Install from: https://claude.ai/code")
	}

	response, err := claudeCLI.AnalyzeHistory(gitHistory, userQuery)
	if err != nil {
		return fmt.Errorf("claude analysis failed: %w", err)
	}

	// 5. Print response to stdout
	fmt.Println(response)

	// 6. Speak response via say (unless --text-only)
	if !textOnly {
		speaker := tts.NewSpeaker()
		if err := speaker.Speak(response); err != nil {
			// Don't fail completely if TTS fails, just warn
			fmt.Fprintf(os.Stderr, "Warning: %v\n", err)
		}
	}

	return nil
}

func usageError(msg string, suggestion string) error {
	return fmt.Errorf("%s\n  → %s", msg, suggestion)
}
