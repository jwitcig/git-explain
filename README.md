# git-explain

A Go CLI tool that analyzes git commit history using Claude Code CLI and speaks the response via macOS text-to-speech.

## Quick Start

```bash
# In any git repository
git-explain "What changed this week?"
git-explain "Summarize the latest commits"
git-explain --text-only "Describe recent work"  # Print only, no speech
```

## Installation

Already installed at: `~/.local/bin/git-explain`

To reinstall or update:

```bash
cd /Users/developer/Documents/Engineering/projects/git-explain
go install
```

## How It Works

1. Reads last 50 commits from current git branch
2. Sends commit history to Claude Code CLI for analysis
3. Prints Claude's response to stdout
4. Speaks the response using macOS `say` command (Samantha voice, 200 wpm)

## Requirements

- Go 1.23+
- Git repository (must run from within a repo)
- Claude Code CLI (`claude` command) - install from https://claude.ai/code
- macOS (for text-to-speech)

## Command Line Options

- `--text-only` - Print response only, skip speech output

## Examples

```bash
# Get a summary of recent work
git-explain "What have I been working on?"

# Understand feature development
git-explain "What features were added this week?"

# Silent mode for piping or logging
git-explain --text-only "Summarize all commits" > summary.txt

# Ask about specific changes
git-explain "What bug fixes were made?"
```

## Development

```bash
# Build and test
go build ./...
go test ./...

# Run tests for specific packages
go test ./internal/git/...
go test ./internal/claude/...

# Build binary
go build -o git-explain main.go
```

## Architecture

- **internal/git** - Git log collection and formatting
- **internal/claude** - Claude Code CLI integration
- **internal/tts** - macOS text-to-speech wrapper
- **internal/cli** - Cobra command-line interface

See `CLAUDE.md` for detailed architecture documentation.

## Troubleshooting

**Error: "not in a git repository"**
- Run the command from within a git repository directory

**Error: "claude CLI not found"**
- Install Claude Code CLI from https://claude.ai/code
- Ensure `claude` is in your PATH

**Error: "no commits found"**
- Verify your repository has commits: `git log`

**Speech not working**
- Use `--text-only` flag to get text output
- Verify macOS `say` command works: `say "test"`
