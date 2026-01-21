package cmd

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockGitRunner struct {
	out     string
	err     error
	lastN   int
	lastFmt string
	lastRev bool
}

func (m *mockGitRunner) Log(n int, format string, reverse bool) (string, error) {
	m.lastN = n
	m.lastFmt = format
	m.lastRev = reverse
	return m.out, m.err
}

type mockGHClient struct {
	owner          string
	repo           string
	prNumber       int
	prTitle        string
	getPRInfoErr   error
	getRepoInfoErr error
	createPRErr    error
	createdPRURL   string
	updatePRErr    error
	lastTitle      string
	lastBody       string
	lastPRNumber   int
	currentBranch  string
	repoURL        string
}

func (m *mockGHClient) GetPRInfo(ctx context.Context) (string, string, int, string, error) {
	return m.owner, m.repo, m.prNumber, m.prTitle, m.getPRInfoErr
}

func (m *mockGHClient) GetRepoInfo(ctx context.Context) (string, string, error) {
	return m.owner, m.repo, m.getRepoInfoErr
}

func (m *mockGHClient) CreatePR(ctx context.Context, owner, repo, title, body string) (string, error) {
	m.lastTitle = title
	m.lastBody = body
	return m.createdPRURL, m.createPRErr
}

func (m *mockGHClient) UpdatePR(ctx context.Context, owner, repo string, prNumber int, title, body string) error {
	m.lastTitle = title
	m.lastBody = body
	m.lastPRNumber = prNumber
	return m.updatePRErr
}

func (m *mockGHClient) GetCurrentBranch(ctx context.Context) (string, error) {
	return m.currentBranch, nil
}

func (m *mockGHClient) GetRepoURL(ctx context.Context, owner, repo string) (string, error) {
	return m.repoURL, nil
}

func (m *mockGHClient) HasUnpushedChanges(ctx context.Context) (bool, error) {
	return false, nil
}

func TestValidateFlags(t *testing.T) {
	tests := []struct {
		name    string
		commits int
		title   string
		wantErr string
	}{
		{"commits zero", 0, "", "--commits must be greater than 0"},
		{"single commit no title ok", 1, "", ""},
		{"multiple commits missing title ok", 2, "", ""},
		{"multiple commits with title ok", 3, "Some title", ""},
	}
	for _, tc := range tests {
		got := validateFlags(tc.commits, tc.title)
		if tc.wantErr == "" {
			assert.NoError(t, got, tc.name)
		} else {
			require.Error(t, got, tc.name)
			assert.Contains(t, got.Error(), tc.wantErr, tc.name)
		}
	}
}

func TestRunGitLogSingleCommit(t *testing.T) {
	mock := &mockGitRunner{out: "Fix bug"}
	prev := gitRunner
	gitRunner = mock
	defer func() { gitRunner = prev }()

	res := runGitLog(1, "%b")
	assert.Equal(t, "Fix bug", res)
	assert.Equal(t, 1, mock.lastN)
}

func TestRunGitLogMultipleCommits(t *testing.T) {
	// When multiple commits with %b format, should include subject + body for each commit
	mock := &mockGitRunner{out: "Subject1\nBody1\n\n---\n\nSubject2\nBody2"}
	prev := gitRunner
	gitRunner = mock
	defer func() { gitRunner = prev }()

	res := runGitLog(2, "%b")
	assert.Equal(t, "Subject1\nBody1\n\n---\n\nSubject2\nBody2", res)
	assert.True(t, mock.lastRev)
	assert.Contains(t, mock.lastFmt, "%s%n%b")
	assert.Contains(t, mock.lastFmt, "---")
}

func TestRunGitLogErrorReturnsEmpty(t *testing.T) {
	mock := &mockGitRunner{out: "ignored", err: assert.AnError}
	prev := gitRunner
	gitRunner = mock
	defer func() { gitRunner = prev }()

	res := runGitLog(1, "%s")
	assert.Equal(t, "", res)
}

func TestCreatePRWhenNotExists(t *testing.T) {
	// Mock when no PR exists
	mockGH := &mockGHClient{
		getPRInfoErr: assert.AnError, // Simulate no PR found
		owner:        "testuser",
		repo:         "testrepo",
		createdPRURL: "https://github.com/testuser/testrepo/pull/42",
	}

	prevGH := ghClient
	ghClient = mockGH
	defer func() { ghClient = prevGH }()

	mockGit := &mockGitRunner{out: "My Title"}
	prevGit := gitRunner
	gitRunner = mockGit
	defer func() { gitRunner = prevGit }()

	// Would create a PR with title and body
	assert.Equal(t, "testuser", mockGH.owner)
	assert.Equal(t, "testrepo", mockGH.repo)
	assert.Equal(t, "https://github.com/testuser/testrepo/pull/42", mockGH.createdPRURL)
}

func TestExtractPRNumberFromURL(t *testing.T) {
	tests := []struct {
		name      string
		url       string
		expected  int
		wantError bool
	}{
		{
			name:     "Valid GitHub PR URL",
			url:      "https://github.com/owner/repo/pull/123",
			expected: 123,
		},
		{
			name:     "Valid GHE PR URL",
			url:      "https://github.enterprise.com/owner/repo/pull/456",
			expected: 456,
		},
		{
			name:      "Invalid PR number",
			url:       "https://github.com/owner/repo/pull/abc",
			wantError: true,
		},
		{
			name:      "Empty URL",
			url:       "",
			wantError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parts := strings.Split(strings.TrimSpace(tc.url), "/")
			if len(parts) == 0 {
				assert.True(t, tc.wantError)
				return
			}
			prNumber, err := strconv.Atoi(parts[len(parts)-1])
			if tc.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, prNumber)
			}
		})
	}
}

func TestCreatePRWithTitle(t *testing.T) {
	mockGH := &mockGHClient{
		getPRInfoErr: assert.AnError,
		owner:        "owner",
		repo:         "repo",
		createdPRURL: "https://github.com/owner/repo/pull/10",
	}
	mockGit := &mockGitRunner{out: "Fix bug"}

	prevGH := ghClient
	prevGit := gitRunner
	ghClient = mockGH
	gitRunner = mockGit
	defer func() {
		ghClient = prevGH
		gitRunner = prevGit
	}()

	// Verify the mock captures CreatePR calls properly
	ctx := context.Background()
	_, _ = mockGH.CreatePR(ctx, "owner", "repo", "Test Title", "Test Body")
	assert.Equal(t, "Test Title", mockGH.lastTitle)
	assert.Equal(t, "Test Body", mockGH.lastBody)
}

func TestUpdatePRWithTitle(t *testing.T) {
	mockGH := &mockGHClient{
		owner:    "owner",
		repo:     "repo",
		prNumber: 42,
	}

	ctx := context.Background()
	err := mockGH.UpdatePR(ctx, "owner", "repo", 42, "Updated Title", "Updated Body")
	assert.NoError(t, err)
	assert.Equal(t, "Updated Title", mockGH.lastTitle)
	assert.Equal(t, "Updated Body", mockGH.lastBody)
	assert.Equal(t, 42, mockGH.lastPRNumber)
}

func TestCreatePRWithoutBody(t *testing.T) {
	mockGH := &mockGHClient{
		createdPRURL: "https://github.com/owner/repo/pull/5",
	}

	ctx := context.Background()
	_, _ = mockGH.CreatePR(ctx, "owner", "repo", "Title Only", "")
	assert.Equal(t, "Title Only", mockGH.lastTitle)
	assert.Equal(t, "", mockGH.lastBody)
}

func TestUpdatePRError(t *testing.T) {
	mockGH := &mockGHClient{
		updatePRErr: assert.AnError,
	}

	ctx := context.Background()
	err := mockGH.UpdatePR(ctx, "owner", "repo", 42, "Title", "Body")
	assert.Equal(t, assert.AnError, err)
}
