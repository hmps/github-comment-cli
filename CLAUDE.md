# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a GitHub comments CLI tool written in Go that allows fetching and replying to GitHub comments (both PR discussion comments and issue comments). The tool uses the GitHub CLI (`gh`) as a dependency for API interactions.

## Architecture

- **Single-file Go application** (`main.go`) containing all functionality
- **Core data structure**: `CommentInfo` struct that represents GitHub comment metadata
- **Two main operations**: 
  - Fetch comment details using GitHub API
  - Reply to comments via GitHub API
- **URL parsing**: Regex-based parsing to extract repo, comment ID, and comment type from GitHub URLs
- **External dependency**: Requires `gh` (GitHub CLI) to be installed and authenticated

## Development Commands

**Build the application:**
```bash
go build -o github-comments-cli main.go
```

**Run the application:**
```bash
# Fetch a comment
./github-comments-cli fetch <GitHub-comment-URL>

# Reply to a comment  
./github-comments-cli reply <GitHub-comment-URL> <response-text>
```

**Test the build:**
```bash
go build
```

**Get dependencies:**
```bash
go mod tidy
```

## Key Implementation Details

- Uses `os/exec` to shell out to `gh` command rather than direct GitHub API calls
- Supports two comment types: PR discussion comments (`discussion_r<id>`) and issue comments (`issuecomment-<id>`)
- Uses `jq` filtering to extract specific fields from GitHub API responses
- Includes backward compatibility for direct URL usage (treats single URL argument as fetch command)

## Important Notes

- Do not try to run the CLI yourself, as it requires a TTY, which you can't provide. Tell the user what command to run instead.
- The tool requires `gh` CLI to be installed and authenticated with GitHub
- Comment URLs must follow specific GitHub URL patterns for proper parsing