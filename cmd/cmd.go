package cmd

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var (
	title      string
	commits    int
	pushFlag   string // "", "true", or "false"
	createFlag string // "", "true", or "false"
	forceMode  string // "", "lease" (--force-with-lease), or "force" (--force)
	version    string
	commit     string
)

// gitRunner allows mocking git interactions in tests.
var gitRunner GitRunner = &RealGitRunner{}
var ghClient GHClient = &RealGHClient{}

var rootCmd = &cobra.Command{
	Use:     "pr-sync",
	Short:   "Sync commit contents to a GitHub PR.",
	Version: version,
	PreRun: func(cmd *cobra.Command, args []string) {
		// Handle -F shorthand for --force=force
		if f, _ := cmd.Flags().GetBool("F"); f {
			forceMode = "force"
		}
		if err := validateFlags(commits, title); err != nil {
			log.Fatalf("Error: %v", err)
		}
	},
	Run: func(cmd *cobra.Command, args []string) {
		ctx := context.Background()

		// Get PR info for current branch (or create if doesn't exist)
		owner, repo, prNumber, existingTitle, err := ghClient.GetPRInfo(ctx)
		if err != nil {
			// No PR exists, get repo info for creating one
			var repoErr error
			owner, repo, repoErr = ghClient.GetRepoInfo(ctx)
			if repoErr != nil {
				log.Fatalf("Error getting repository info: %v", repoErr)
			}
			prNumber = 0
			existingTitle = ""
		}

		// Determine title
		if title == "" {
			if commits > 1 {
				// Multiple commits without title - show warning and prompt for selection
				fmt.Println("⚠ --title / -t was not provided. Please select one:")
				fmt.Println()
				selectedTitle, err := selectTitleInteractive(commits, existingTitle)
				if err != nil {
					fmt.Printf("⚠ %v\n", err)
					os.Exit(0)
				}
				title = selectedTitle
			} else {
				// Use latest commit subject
				latestSubject := runGitLog(1, "%s")
				if latestSubject != "" {
					title = latestSubject
				}
			}
		}

		// Build body from commits
		bodyStr := runGitLog(commits, "%b")

		// Either create or update PR
		if prNumber == 0 {
			// No PR exists, check for unpushed changes and ask user if they want to push
			if err := promptAndPushIfNeeded(ctx); err != nil {
				log.Fatalf("Error: %v", err)
			}

			// Get compare URL for review
			compareURL, err := ghClient.GetRepoURL(ctx, owner, repo)
			if err == nil {
				branch, err := ghClient.GetCurrentBranch(ctx)
				if err == nil {
					compareURL = BuildCompareURL(compareURL, "main", branch, title, bodyStr)
				}
			}

			// Ask user for confirmation
			fmt.Println("\nReview changes before creating PR:")
			if compareURL != "" {
				fmt.Printf("\n%s\n\n", compareURL)
			}

			shouldCreate := false
			// If --create flag is explicitly set, use that value
			if createFlag != "" {
				shouldCreate = (createFlag == "true")
			} else {
				// Otherwise prompt interactively
				fmt.Println("⚠ --create was not provided. Please select an option:")
				fmt.Println()
				options := []string{"No", "Yes"}
				choice, err := selectOption("Create PR now?", options)
				if err != nil {
					// User cancelled - exit gracefully
					fmt.Printf("⚠ %v\n", err)
					os.Exit(0)
				}
				shouldCreate = (choice == "Yes")
			}

			if !shouldCreate {
				fmt.Println("PR creation cancelled.")
				os.Exit(0)
			}

			// Create the PR
			prURL, err := ghClient.CreatePR(ctx, owner, repo, title, bodyStr)
			if err != nil {
				log.Fatalf("Error creating PR: %v", err)
			}
			fmt.Println("\n✓ PR created")
			fmt.Println(prURL)
		} else {
			// Update existing PR
			// Check for unpushed changes and ask user if they want to push first
			if err := promptAndPushIfNeeded(ctx); err != nil {
				log.Fatalf("Error: %v", err)
			}

			if err := ghClient.UpdatePR(ctx, owner, repo, prNumber, title, bodyStr); err != nil {
				log.Fatalf("Error updating PR: %v", err)
			}

			// Get PR URL using gh
			fmt.Printf("✓ Successfully updated PR #%d\n", prNumber)
			getPRURLCmd := exec.Command("gh", "pr", "view", strconv.Itoa(prNumber), "--json", "url", "-q", ".url")
			if urlOutput, err := getPRURLCmd.Output(); err == nil {
				fmt.Println(strings.TrimSpace(string(urlOutput)))
			}
		}
	},
}

// validateFlags checks logical constraints on input flags.
func validateFlags(commits int, title string) error {
	if commits < 1 {
		return fmt.Errorf("%s must be greater than 0", "-c, --commits")
	}
	// Note: We now allow multiple commits without a title and will prompt interactively
	return nil
}

func runGitLog(n int, format string) string {
	reverse := false
	if n > 1 && format == "%b" {
		// Show subject + bodies oldest first separated by delimiter
		// %s = subject, %b = body. Include both so commits with only titles aren't lost.
		// Add "#### " prefix to each subject for markdown heading
		format = `### %s%n%b

---

`
		reverse = true
	}
	out, err := gitRunner.Log(n, format, reverse)
	if err != nil {
		// Non-fatal; return empty string
		return ""
	}
	return strings.TrimSpace(out)
}

// selectTitleWithBubbletea uses bubbletea to let the user interactively select a PR title
// from the last n commits. Returns the selected title or an error.
// If existingTitle is provided, it will be prepended as the first option with "Current PR title: " prefix in the UI.
func selectTitleInteractive(n int, existingTitle string) (string, error) {

	// Get commit titles using git log
	out, err := gitRunner.Log(n, "%s", true)
	if err != nil {
		return "", fmt.Errorf("failed to get commit titles: %w", err)
	}

	titles := strings.Split(strings.TrimSpace(out), "\n")
	if len(titles) == 0 {
		return "", fmt.Errorf("no commits found")
	}

	const currentTitlePrefix = "Current title: "
	// Prepend existing PR title if available with display prefix
	if existingTitle != "" {
		titles = append([]string{currentTitlePrefix + existingTitle}, titles...)
	}

	// Use menu selector with custom option
	selected, err := selectTitleWithCustomOption(titles)
	if err != nil {
		return "", err
	}

	// Empty string means user selected "Custom"
	if selected == "" {
		// Prompt for custom title
		customTitle, err := getCustomText("Enter custom PR title:")
		if err != nil {
			return "", err
		}
		return customTitle, nil
	}

	// Strip "Current title: " prefix if present
	selected = strings.TrimPrefix(selected, currentTitlePrefix)

	return selected, nil
}

// promptAndPushIfNeeded checks for unpushed changes and prompts the user to push them.
// If the user confirms, it pushes with the appropriate force option:
// - forceMode == "lease": uses --force-with-lease (safe)
// - forceMode == "force": uses --force (aggressive, may lose data)
// If --push flag is set, it respects that value without prompting.
// Returns an error if the push fails.
func promptAndPushIfNeeded(ctx context.Context) error {
	hasUnpushed, err := ghClient.HasUnpushedChanges(ctx)
	if err == nil && hasUnpushed {
		shouldPush := true

		// If --push flag is explicitly set, use that value
		if pushFlag != "" {
			shouldPush = (pushFlag == "true")
		} else if forceMode != "" {
			// If force mode is set, always push
			shouldPush = true
		} else {
			// Otherwise prompt interactively
			fmt.Println("⚠ --push/-p and --force options were not provided. Please select an option:")
			fmt.Println()
			options := []string{"Force Push with Lease", "Push", "No"}
			choice, err := selectOption("Push changes?", options)
			if err != nil {
				// User cancelled - exit gracefully
				fmt.Printf("⚠ %v\n", err)
				os.Exit(0)
			}
			if choice == "Force Push with Lease" {
				forceMode = "lease"
				shouldPush = true
			} else if choice == "Push" {
				shouldPush = true
			} else {
				shouldPush = false
			}
		}

		if shouldPush {
			// Fetch latest remote info to avoid stale info errors
			fetchCmd := exec.Command("git", "fetch")
			if err := fetchCmd.Run(); err != nil {
				return fmt.Errorf("failed to fetch from remote: %w", err)
			}

			// Build push command with force option if specified
			pushArgs := []string{"push"}
			if forceMode == "lease" {
				pushArgs = append(pushArgs, "--force-with-lease")
			} else if forceMode == "force" {
				pushArgs = append(pushArgs, "--force")
			}

			pushCmd := exec.Command("git", pushArgs...)
			pushCmd.Stdout = os.Stdout
			pushCmd.Stderr = os.Stderr
			if err := pushCmd.Run(); err != nil {
				return fmt.Errorf("failed to push changes: %w", err)
			}
		}
	}
	return nil
}

func Execute() {
	// Check for required dependencies
	checkDependencies()

	rootCmd.Flags().StringVarP(&title, "title", "t", "", "PR title; leave blank to use the latest commit subject for a single commit, or to interactively select from multiple commits")
	rootCmd.Flags().IntVarP(&commits, "commits", "c", 0, "Number of commits from HEAD; 1 refers to the latest commit; if greater than 1 and no title provided, you'll be prompted to select one interactively")
	rootCmd.Flags().StringVar(&pushFlag, "push", "", "Skip push prompt: 'true' to always push, 'false' to skip pushing")
	rootCmd.Flags().StringVar(&createFlag, "create", "", "Skip create prompt: 'true' to always create PR, 'false' to skip creating PR")
	rootCmd.Flags().StringVarP(&forceMode, "force", "f", "", "Force push mode: 'lease' for --force-with-lease (safer), 'force' for --force (aggressive)")

	// Handle -F shorthand for --force=force
	rootCmd.Flags().BoolP("F", "F", false, "Shorthand for --force=force (aggressive force push)")

	if err := rootCmd.MarkFlagRequired("commits"); err != nil {
		log.Fatalf("Error marking commits flag required: %v", err)
	}
	cobra.CheckErr(rootCmd.Execute())
}

func SetVersion(v, c string) {
	version = v
	commit = c
	if version == "" || version == "dev" {
		rootCmd.Version = fmt.Sprintf("dev (commit: %s)", commit)
	} else {
		rootCmd.Version = fmt.Sprintf("%s (commit: %s)", version, commit)
	}
}

// checkDependencies verifies that required CLI tools are installed
func checkDependencies() {
	// Check for gh CLI
	if _, err := exec.LookPath("gh"); err != nil {
		fmt.Println("⚠️  Error: GitHub CLI (gh) is not installed or not in PATH")
		fmt.Println()
		fmt.Println("pr-sync requires the GitHub CLI to work. Please install it:")
		fmt.Println("  - macOS: brew install gh")
		fmt.Println("  - Linux: https://github.com/cli/cli/blob/trunk/docs/install_linux.md")
		fmt.Println("  - Windows: choco install gh")
		fmt.Println()
		fmt.Println("After installation, authenticate with: gh auth login")
		fmt.Println()
		os.Exit(1)
	}
}
