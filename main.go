package main

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

type CommentInfo struct {
	Repo       string
	CommentID  string
	Type       string // "discussion" or "issue"
	Number     string // PR or Issue number
}

func parseGitHubURL(url string) (*CommentInfo, error) {
	// Pattern for PR discussion comments: https://github.com/owner/repo/pull/123#discussion_r456
	discussionPattern := regexp.MustCompile(`https://github\.com/([^/]+/[^/]+)/pull/(\d+)#discussion_r(\d+)`)
	
	// Pattern for issue comments: https://github.com/owner/repo/issues/123#issuecomment-456
	issuePattern := regexp.MustCompile(`https://github\.com/([^/]+/[^/]+)/issues/(\d+)#issuecomment-(\d+)`)

	if matches := discussionPattern.FindStringSubmatch(url); matches != nil {
		return &CommentInfo{
			Repo:      matches[1],
			Number:    matches[2],
			CommentID: matches[3],
			Type:      "discussion",
		}, nil
	}

	if matches := issuePattern.FindStringSubmatch(url); matches != nil {
		return &CommentInfo{
			Repo:      matches[1],
			Number:    matches[2],
			CommentID: matches[3],
			Type:      "issue",
		}, nil
	}

	return nil, fmt.Errorf("invalid GitHub comment URL format")
}

func fetchComment(info *CommentInfo) error {
	var apiEndpoint string
	if info.Type == "discussion" {
		apiEndpoint = fmt.Sprintf("repos/%s/pulls/comments/%s", info.Repo, info.CommentID)
	} else {
		apiEndpoint = fmt.Sprintf("repos/%s/issues/comments/%s", info.Repo, info.CommentID)
	}

	jqFilter := `{
  body, 
  author: .user.login, 
  created_at, 
  path, 
  line, 
  diff_hunk
}`

	cmd := exec.Command("gh", "api", apiEndpoint, "--jq", jqFilter)
	output, err := cmd.Output()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			return fmt.Errorf("gh command failed: %s", string(exitError.Stderr))
		}
		return fmt.Errorf("failed to execute gh command: %v", err)
	}

	fmt.Print(string(output))
	return nil
}

func replyToComment(info *CommentInfo, replyText string) error {
	var apiEndpoint string

	if info.Type == "discussion" {
		// For PR review comments, we need to create a reply
		apiEndpoint = fmt.Sprintf("repos/%s/pulls/%s/comments/%s/replies", info.Repo, info.Number, info.CommentID)
	} else {
		// For issue comments, we just create a new comment on the issue
		apiEndpoint = fmt.Sprintf("repos/%s/issues/%s/comments", info.Repo, info.Number)
	}

	// Create JSON payload
	payload := fmt.Sprintf(`{"body":%q}`, replyText)

	cmd := exec.Command("gh", "api", "--method", "POST", apiEndpoint, "--input", "-")
	cmd.Stdin = strings.NewReader(payload)
	output, err := cmd.Output()
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			return fmt.Errorf("gh command failed: %s", string(exitError.Stderr))
		}
		return fmt.Errorf("failed to execute gh command: %v", err)
	}

	fmt.Println("Reply posted successfully")
	fmt.Printf("Response: %s\n", string(output))
	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("  Fetch comment:  ./github-comments-cli fetch <GitHub-comment-URL>")
		fmt.Println("  Reply to comment: ./github-comments-cli reply <GitHub-comment-URL> <response-text>")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "fetch":
		if len(os.Args) < 3 {
			fmt.Println("Usage: ./github-comments-cli fetch <GitHub-comment-URL>")
			os.Exit(1)
		}
		url := os.Args[2]
		info, err := parseGitHubURL(url)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		if err := fetchComment(info); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}

	case "reply":
		if len(os.Args) < 4 {
			fmt.Println("Usage: ./github-comments-cli reply <GitHub-comment-URL> <response-text>")
			os.Exit(1)
		}
		url := os.Args[2]
		replyText := os.Args[3]
		info, err := parseGitHubURL(url)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		if err := replyToComment(info, replyText); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}

	default:
		// For backward compatibility, treat as fetch if it's a URL
		url := command
		info, err := parseGitHubURL(url)
		if err != nil {
			fmt.Printf("Error: Invalid command or URL. %v\n", err)
			fmt.Println("\nUsage:")
			fmt.Println("  Fetch comment:  ./github-comments-cli fetch <GitHub-comment-URL>")
			fmt.Println("  Reply to comment: ./github-comments-cli reply <GitHub-comment-URL> <response-text>")
			os.Exit(1)
		}
		if err := fetchComment(info); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
	}
}