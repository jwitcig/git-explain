# commit-speaker

A Go CLI tool that analyzes git commit history using Claude Code CLI and speaks the response via macOS text-to-speech.

## Architecture

**Flow:** User Query → Git History → Claude Code CLI → TTS Playback

- **Git Integration:** Reads last 50 commits from current branch
- **Claude Integration:** Uses Claude Code CLI (`claude --print`) for analysis
- **TTS:** macOS `say` command with Samantha voice at 200 wpm
- **Platform:** macOS only

## Project Structure

```
commit-speaker/
├── main.go                         # Entry point
├── internal/
│   ├── cli/root.go                 # Cobra CLI interface
│   ├── git/history.go              # Git log gathering & formatting
│   ├── claude/cli.go               # Claude Code CLI wrapper
│   └── tts/speaker.go              # macOS say command wrapper
├── debug/                          # Persistent debug tools
└── tmp/                            # Temporary artifacts
```

## Build & Install

```bash
# Install dependencies
go mod tidy

# Build and test
go build ./...
go test ./...

# Install to $GOPATH/bin (typically ~/.local/bin or ~/go/bin)
go install

# Or manual installation
go build -o commit-speaker main.go
mv commit-speaker ~/.local/bin/
```

## Usage

```bash
# Basic usage (prints and speaks response)
commit-speaker "What changed this week?"
commit-speaker "Summarize the latest commits"

# Text-only mode (no speech)
commit-speaker --text-only "Describe recent work"
```

## Requirements

- Go 1.23+
- Git repository (run from within a repo)
- Claude Code CLI installed (`claude` command available)
- macOS (for `say` command)

## Testing

```bash
# Run all tests
go test ./...

# Test specific packages
go test ./internal/git/...
go test ./internal/claude/...
go test ./internal/tts/...
go test ./internal/cli/...
```

## Key Design Constraints

1. **Brevity:** Claude responses limited to 75-125 words for speakable output
2. **Git Safety:** Read-only operations (no repository modifications)
3. **Hardcoded Defaults:** 50 commits, Samantha voice, 200 wpm (no configuration file)
4. **Simple CLI:** Single positional argument (query) + optional `--text-only` flag

## Error Handling

- Clear error messages with actionable suggestions
- Graceful TTS failure (warns but doesn't exit if speech fails)
- Git repository validation before execution
- Claude CLI detection with installation instructions
