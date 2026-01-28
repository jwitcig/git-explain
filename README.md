# commit-speaker

A Go CLI tool that analyzes git commit history using Claude Code CLI and speaks the response via macOS text-to-speech.

## Quick Start

```bash
# In any git repository
commit-speaker "What changed this week?"
commit-speaker "Summarize the latest commits"
commit-speaker --text-only "Describe recent work"  # Print only, no speech
```

## Installation

Already installed at: `~/.local/bin/commit-speaker`

To reinstall or update:

```bash
cd /Users/developer/Documents/Engineering/projects/commit-speaker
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
commit-speaker "What have I been working on?"

# Understand feature development
commit-speaker "What features were added this week?"

# Silent mode for piping or logging
commit-speaker --text-only "Summarize all commits" > summary.txt

# Ask about specific changes
commit-speaker "What bug fixes were made?"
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
go build -o commit-speaker main.go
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
