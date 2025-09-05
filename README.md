# GitHub Comments CLI

A command-line tool for fetching and replying to GitHub comments, designed to simplify GitHub comment interactions for AI assistants and automated workflows.

## Purpose

This tool was developed specifically to address issues AI assistants encounter when working with the GitHub CLI directly. Many AI assistants struggle with the complexity of GitHub CLI commands and authentication flows. This wrapper provides a simplified interface that's easier for AI systems to use reliably.

**Key benefits for AI assistance:**
- Simple, predictable command interface
- Clear error messages and responses
- Handles GitHub URL parsing automatically
- Abstracts away complex `gh` CLI arguments

## What it does

- **Fetch comment details**: Get metadata and content from GitHub PR discussion comments and issue comments
- **Reply to comments**: Add responses to existing GitHub comments
- **URL parsing**: Automatically extracts repository, comment ID, and comment type from GitHub URLs
- **Unified interface**: Works with both PR discussion comments and issue comments through the same commands

## Prerequisites

1. **Go** (version 1.16 or later)
2. **GitHub CLI (`gh`)** - must be installed and authenticated
   ```bash
   # Install GitHub CLI (macOS)
   brew install gh

   # Or install via other methods: https://cli.github.com/

   # Authenticate with GitHub
   gh auth login
   ```

## Installation

### Option 1: Install directly with go install
```bash
go install github.com/your-username/github-comments-cli@latest
```

### Option 2: Build from source
```bash
# Clone the repository
git clone https://github.com/your-username/github-comments-cli.git
cd github-comments-cli

# Build the binary
go build -o github-comments-cli main.go

# Optionally, move to your PATH
mv github-comments-cli /usr/local/bin/
```

### Option 3: Download dependencies and build locally
```bash
# Get dependencies
go mod tidy

# Build
go build -o github-comments-cli main.go
```

## Usage

### Fetch a comment
```bash
github-comments-cli fetch <GitHub-comment-URL>

# Examples:
github-comments-cli fetch https://github.com/owner/repo/pull/123#discussion_r456789
github-comments-cli fetch https://github.com/owner/repo/issues/456#issuecomment-789123
```

### Reply to a comment
```bash
github-comments-cli reply <GitHub-comment-URL> "Your response text"

# Examples:
github-comments-cli reply https://github.com/owner/repo/pull/123#discussion_r456789 "Thanks for the feedback!"
github-comments-cli reply https://github.com/owner/repo/issues/456#issuecomment-789123 "I'll look into this issue."
```

### Backward compatibility
For convenience, you can also use a GitHub comment URL directly as the only argument (treated as a fetch operation):
```bash
github-comments-cli https://github.com/owner/repo/pull/123#discussion_r456789
```

## Supported Comment Types

- **PR Discussion Comments**: URLs with `#discussion_r<id>` format
- **Issue Comments**: URLs with `#issuecomment-<id>` format

## Output Format

The tool returns structured JSON output containing comment metadata:
- Author information
- Comment body/content
- Timestamps
- Repository details
- Comment URLs

## Error Handling

The tool provides clear error messages for common issues:
- Invalid GitHub URLs
- Authentication problems
- Network connectivity issues
- Missing comments or repositories

## Development

### Project Structure
- `main.go` - Single-file application containing all functionality
- `go.mod` - Go module dependencies
- Core data structure: `CommentInfo` struct for comment metadata

### Testing the build
```bash
go build
```

## Why This Tool Exists

AI assistants often struggle with the GitHub CLI because:
1. Complex authentication flows
2. Inconsistent command syntax
3. Difficult error interpretation
4. Multiple steps required for simple operations

This tool provides a consistent, simple interface that AI systems can use reliably, making GitHub comment interactions more accessible for automated workflows and AI-assisted development.
