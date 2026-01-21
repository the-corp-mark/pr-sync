package cmd

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// formatCommand formats a command for display, quoting arguments that need it
func formatCommand(program string, args []string) string {
	parts := []string{program}
	for _, arg := range args {
		parts = append(parts, fmt.Sprintf("%q", arg))
	}
	return strings.Join(parts, " ")
}

// BuildCompareURL builds a compare URL for reviewing changes before creating a PR
func BuildCompareURL(repoURL, baseBranch, headBranch, title, body string) string {
	// Remove .git suffix if present and construct compare path
	repoURL = strings.TrimSuffix(repoURL, ".git")
	
	// Build query parameters
	query := url.Values{}
	query.Set("expand", "1")
	if title != "" {
		query.Set("title", title)
	}
	if body != "" {
		query.Set("body", body)
	}
	
	compareURL := fmt.Sprintf("%s/compare/%s...%s", repoURL, baseBranch, headBranch)
	if len(query) > 0 {
		compareURL += "?" + query.Encode()
	}
	
	return compareURL
}

// GHClient abstracts GitHub interactions for testing.
type GHClient interface {
	GetPRInfo(ctx context.Context) (owner string, repo string, prNumber int, prTitle string, err error)
	GetRepoInfo(ctx context.Context) (owner string, repo string, err error)
	CreatePR(ctx context.Context, owner, repo, title, body string) (string, error)
	UpdatePR(ctx context.Context, owner, repo string, prNumber int, title, body string) error
	GetCurrentBranch(ctx context.Context) (string, error)
	GetRepoURL(ctx context.Context, owner, repo string) (string, error)
	HasUnpushedChanges(ctx context.Context) (bool, error)
}

// RealGHClient uses gh CLI for all GitHub interactions.
type RealGHClient struct{}

// GetPRInfo gets the PR number, repo info, and PR title for the current branch.
// Only returns an open PR; merged, closed, or draft PRs are treated as non-existent.
// Returns prTitle only if the PR is open and found.
func (c *RealGHClient) GetPRInfo(ctx context.Context) (string, string, int, string, error) {
	// Use gh CLI to get PR number, state, and title
	prCmd := exec.Command("gh", "pr", "view", "--json", "number,state,title", "--jq", ".number,.state,.title")
	var prOut, prErr bytes.Buffer
	prCmd.Stdout = &prOut
	prCmd.Stderr = &prErr
	if err := prCmd.Run(); err != nil {
		return "", "", 0, "", fmt.Errorf("failed to get PR number: %w\ncommand: gh pr view\nstderr: %s", err, prErr.String())
	}

	lines := strings.Split(strings.TrimSpace(prOut.String()), "\n")
	if len(lines) < 3 {
		return "", "", 0, "", fmt.Errorf("failed to parse PR info")
	}

	prNumber, err := strconv.Atoi(lines[0])
	if err != nil {
		return "", "", 0, "", fmt.Errorf("failed to parse PR number: %w", err)
	}

	state := strings.TrimSpace(lines[1])
	prTitle := strings.TrimSpace(lines[2])
	
	// If PR is not OPEN, treat as if no PR exists
	if state != "OPEN" {
		repoCmd := exec.Command("gh", "repo", "view", "--json", "owner,name", "--jq", ".owner.login,.name")
		var repoOut, repoErr bytes.Buffer
		repoCmd.Stdout = &repoOut
		repoCmd.Stderr = &repoErr
		if err := repoCmd.Run(); err != nil {
			return "", "", 0, "", fmt.Errorf("failed to get repository info: %w\ncommand: gh repo view\nstderr: %s", err, repoErr.String())
		}

		repoLines := strings.Split(strings.TrimSpace(repoOut.String()), "\n")
		if len(repoLines) < 2 {
			return "", "", 0, "", fmt.Errorf("unexpected repository info format")
		}
		return repoLines[0], repoLines[1], 0, "", nil
	}

	// Get repo owner and name using gh
	repoCmd := exec.Command("gh", "repo", "view", "--json", "owner,name", "--jq", ".owner.login,.name")
	var repoOut, repoErr bytes.Buffer
	repoCmd.Stdout = &repoOut
	repoCmd.Stderr = &repoErr
	if err := repoCmd.Run(); err != nil {
		return "", "", 0, "", fmt.Errorf("failed to get repository info: %w\ncommand: gh repo view\nstderr: %s", err, repoErr.String())
	}

	repoLines := strings.Split(strings.TrimSpace(repoOut.String()), "\n")
	if len(repoLines) < 2 {
		return "", "", 0, "", fmt.Errorf("unexpected repository info format")
	}

	return repoLines[0], repoLines[1], prNumber, prTitle, nil
}

// GetRepoInfo gets the owner and repo name for the current repository.
func (c *RealGHClient) GetRepoInfo(ctx context.Context) (string, string, error) {
	repoCmd := exec.Command("gh", "repo", "view", "--json", "owner,name", "--jq", ".owner.login,.name")
	var repoOut, repoErr bytes.Buffer
	repoCmd.Stdout = &repoOut
	repoCmd.Stderr = &repoErr
	if err := repoCmd.Run(); err != nil {
		return "", "", fmt.Errorf("failed to get repository info: %w\ncommand: gh repo view\nstderr: %s", err, repoErr.String())
	}

	lines := strings.Split(strings.TrimSpace(repoOut.String()), "\n")
	if len(lines) < 2 {
		return "", "", fmt.Errorf("unexpected repository info format")
	}
	owner := lines[0]
	repo := lines[1]

	return owner, repo, nil
}

// CreatePR creates a GitHub PR using gh CLI.
// It uses gh pr create to directly create the PR with title and body.
// Returns the PR URL on success.
func (c *RealGHClient) CreatePR(ctx context.Context, owner, repo, title, body string) (string, error) {
	// Build gh pr create command with title and body
	args := []string{"pr", "create", "--title", title, "--body", body, "--no-maintainer-edit"}

	var prOut, prErr bytes.Buffer
	cmd := exec.Command("gh", args...)
	cmd.Stdout = &prOut
	cmd.Stderr = &prErr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to create PR: %w\ncommand: %s\nstderr: %s", err, formatCommand("gh", args), prErr.String())
	}

	// Extract PR URL from output (gh pr create outputs the PR URL)
	output := strings.TrimSpace(prOut.String())
	// Output format: https://github.com/owner/repo/pull/123
	if output != "" {
		return output, nil
	}

	return "", fmt.Errorf("failed to create PR: no output from gh pr create")
}

// UpdatePR updates a GitHub PR with the given title and body using gh CLI.
func (c *RealGHClient) UpdatePR(ctx context.Context, owner, repo string, prNumber int, title, body string) error {
	// Build gh pr edit command with both title and body
	args := []string{"pr", "edit", strconv.Itoa(prNumber), "--title", title}
	if body != "" {
		args = append(args, "--body", body)
	}

	var prErr bytes.Buffer
	cmd := exec.Command("gh", args...)
	cmd.Stdin = os.Stdin // Allow interactive prompts (e.g., for pushing branch)
	cmd.Stderr = &prErr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to update PR: %w\ncommand: %s\nstderr: %s", err, formatCommand("gh", args), prErr.String())
	}

	return nil
}

// GetCurrentBranch gets the current git branch name
func (c *RealGHClient) GetCurrentBranch(ctx context.Context) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to get current branch: %w\nstderr: %s", err, errOut.String())
	}
	return strings.TrimSpace(out.String()), nil
}

// GetRepoURL gets the repository URL
func (c *RealGHClient) GetRepoURL(ctx context.Context, owner, repo string) (string, error) {
	cmd := exec.Command("gh", "repo", "view", "--json", "url", "--jq", ".url")
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to get repository URL: %w\nstderr: %s", err, errOut.String())
	}
	return strings.TrimSpace(out.String()), nil
}

// HasUnpushedChanges checks if there are commits that haven't been pushed yet,
// if the branch has diverged from the remote, or if the branch has no upstream set
func (c *RealGHClient) HasUnpushedChanges(ctx context.Context) (bool, error) {
	// Use git status to get branch information
	cmd := exec.Command("git", "status", "--porcelain", "--branch")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &bytes.Buffer{}
	if err := cmd.Run(); err != nil {
		// If the command fails, assume no unpushed changes
		return false, nil
	}
	
	status := out.String()
	lines := strings.Split(status, "\n")
	if len(lines) == 0 {
		return false, nil
	}
	
	// First line contains branch information
	branchLine := lines[0]
	
	// Check for:
	// 1. Commits ahead of remote ("ahead X")
	// 2. Diverged branches ("diverged")
	// 3. No upstream branch set (indicated by "... [no upstream]" or just the branch name without any tracking info)
	hasAhead := strings.Contains(branchLine, "ahead")
	hasDiverged := strings.Contains(branchLine, "diverged")
	hasNoUpstream := strings.Contains(branchLine, "[no upstream]")
	
	// Check if branch line has no tracking info at all
	// A tracked branch has "..." but an untracked branch only has the branch name
	// Pattern with tracking: "## branch-name...origin/branch-name" or "## branch-name [ahead/behind/diverged]"
	// Pattern without tracking: "## branch-name" (just the branch name, no "..." and no "[...]")
	noTrackingAtAll := !strings.Contains(branchLine, "...") && !strings.Contains(branchLine, "[")
	
	return hasAhead || hasDiverged || hasNoUpstream || noTrackingAtAll, nil
}
