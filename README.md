# pr-sync

Sync recent git commits to a GitHub Pull Request with an interactive TUI.
- If an open PR exists for the branch, it is **updated** with the commit details.
- If no open PR exists (or if an existing PR is already merged), a **new PR is created directly** and the URL is returned.
- Interactive menus guide you through commit selection, push confirmation, and PR creation.
- Supports non-interactive mode with flags for CI/CD automation.

## Requirements

- Git installed
- GitHub CLI (`gh`) installed and authenticated
- Go 1.24+ (to build from source)
- Optional: `fzf` (for enhanced terminal UI, though not currently required)

**Note:** When you first run `pr-sync`, it will automatically check if the GitHub CLI is installed and provide installation instructions if needed.

## Installation

### Homebrew (macOS/Linux)

```bash
brew install <owner>/tap/pr-sync
pr-sync --help
```

### Binary Download

Download the latest release from [GitHub Releases](https://github.com/<owner>/<repo>/releases) and add it to your `PATH`.

### From Source

```bash
git clone <repo-url> && cd pr-sync
make build
./pr-sync --help
```

Or with `go install`:

```bash
go install github.com/<owner>/pr-sync@latest
```

Ensure `$HOME/go/bin` is on your `PATH`:

```bash
export PATH="$HOME/go/bin:$PATH"
```

## Building

### Local Build (Current Platform)

```bash
make build          # Build pr-sync binary
make build-all      # Build for all platforms (macOS, Linux, Windows)
make clean          # Clean build artifacts
```

### View Version

```bash
./pr-sync --version
```

## Versioning

- Development builds show version as `dev`
- Release builds embed the version tag from git
- View current version with `--version` flag

## Usage

```
pr-sync --commits <N> [--title <title>] [--push <true|false>] [--create <true|false>] [--force-push/-F]
```

### Flags

- **`--commits, -c` (required)**: Number of commits from HEAD to include.
  - `1` uses only the latest commit subject as the PR title if `--title` not provided.
  - `>1` prompts an interactive menu to select from commit titles, or allows custom input.
  - No title required - will prompt interactively.

- **`--title, -t`**: Title for the pull request. 
  - If omitted with `--commits 1`, latest commit subject is used.
  - If omitted with `--commits > 1`, an interactive menu appears to select from available commit titles.
  - You can also select "Custom" to type a custom title with full support for spaces and special characters.

- **`--push`**: Skip push confirmation prompt (non-interactive mode).
  - `--push=true`: Always push changes (default is yes, so just press Enter in interactive mode).
  - `--push=false`: Never push changes (default is yes, so select "No" in interactive mode).
  - Omit to use interactive mode.

- **`--create`**: Skip create confirmation prompt (non-interactive mode).
  - `--create=true`: Always create/update PR (default is no for new PRs, so you must confirm).
  - `--create=false`: Never create/update PR.
  - Omit to use interactive mode.

- **`--force, -f`**: Force push with `--force-with-lease` (safer option).
  - Use when your branch has diverged or when you need to overwrite remote changes safely.
  - Automatically enables pushing (implies `--push=true`).
  - Always uses `--force-with-lease` (not `--force`) for safety.

- **`--force, -F`**: Force push with `--force` (aggressive option).
  - Use with caution as this can potentially lose force-pushed changes from others.
  - Automatically enables pushing (implies `--push=true`).
  - May overwrite remote history more aggressively than `--force-with-lease`.

### Exit Conditions

- Exits with error if `--commits < 1`.
- Exits gracefully if user cancels any interactive prompt (press `q`).
- Exits gracefully if no title is provided and user cancels selection.
- Exits with error if pushing changes fails.

## Examples

### Interactive Mode (Default)

#### Single commit, auto title with interactive prompts
Use the latest commit subject as the PR title:
```bash
pr-sync --commits 1
```

Interactive flow:
1. Checks for unpushed changes → prompts "Push changes?" (Yes/No, default Yes)
2. If creating new PR → prompts "Create PR now?" (No/Yes, default No) 
3. Shows PR URL

Sample output:
```
⚠ --push was not provided. Please select an option:

Push changes?

▶ Yes
  No

[... git push output ...]

✓ PR created
https://github.com/owner/repo/pull/42
```

#### Multiple commits, interactive title selection
```bash
pr-sync --commits 3
```

Interactive flow:
1. Shows menu of last 3 commit titles with "Custom" option
   - If updating an open PR, the existing PR title appears as the first option
2. Select a title (use arrow keys or j/k, press Enter)
3. Prompts push confirmation
4. Prompts PR creation confirmation
5. Shows PR URL

Sample menu:
```
⚠ --title / -t was not provided. Please select one:

Select a PR title:

▶ Current title: Current title (if updating existing PR)
  feat(WIA-213): add SQL migration for Postgres RLS
  refactor(WIA-213): update service_user_table_permissions
  Custom

Controls: ↑/k up, ↓/j down, enter select, q quit
```

#### Custom title input
When you select "Custom" from the title menu:
```
Enter custom PR title:

> My custom title here

Press Enter to confirm, Ctrl+C to cancel
```

Supports full text input including spaces and special characters.

### Non-Interactive Mode (CI/CD)

#### Fully automated with explicit flags
```bash
pr-sync --commits 2 --title "Release v1.0" --push=true --create=true
```

Sample output:
```
✓ PR created
https://github.com/owner/repo/pull/42
```

#### Skip push prompt
```bash
pr-sync --commits 1 --push=true
```

#### Skip create prompt
```bash
pr-sync --commits 1 --create=false
```

#### Full pipeline example
```bash
pr-sync --commits 3 --title "Feature: Add auth" --push=true --create=true
```

#### Force push when branch has diverged
```bash
pr-sync --commits 1 --force=lease
```

Or using the short form:
```bash
pr-sync -c1 -f
```

For aggressive force push (use with caution):
```bash
pr-sync --commits 1 --force=force
# or
pr-sync -c1 -F
```

This automatically runs `git fetch` before pushing to avoid "stale info" errors.

## Interactive Controls

When in menus (title selection, push confirmation, create confirmation):
- **Arrow keys** or **j/k**: Navigate up/down
- **Enter**: Confirm selection
- **q** or **Ctrl+C**: Cancel and exit gracefully
- **Type**: Enter custom text (when in text input mode)
- **Backspace**: Delete character (when in text input mode)

## Behavior Details

### Title and Body Calculation

**Single commit** (`--commits 1`):
- Title: Latest commit subject (or `--title` if provided)
- Body: Latest commit body (if any)

**Multiple commits** (`--commits > 1`):
- Title: Selected from menu, custom input, or `--title` flag
- Body: Each commit subject is formatted as a level-3 markdown heading (`### Subject`), followed by the commit body. Commits are joined with `---` delimiter, oldest-first.

### Update vs. Create

- **Existing PR**: Updated automatically via `gh pr edit` → Shows: `✓ Successfully updated PR #N` + URL
  - When updating, the existing PR title is offered as the first option in the commit title menu
- **New PR**: Created directly via `gh pr create` → Shows: `✓ PR created` + URL
  - This happens if no open PR exists, or if the previous PR is closed/merged/draft
- Your existing `gh` CLI authentication is leveraged automatically.

### Push Handling

Before creating or updating a PR, the tool checks for unpushed commits:

**Fetch Before Push**:
- Automatically runs `git fetch` before pushing to refresh remote tracking information
- This prevents "stale info" errors when the remote branch info is outdated

**Interactive Mode (default)**:
- Detects unpushed changes
- Prompts: `⚠ --push was not provided. Please select an option:` with Yes/No menu
- Default: Yes (highlighted first)
- Press Enter to accept default or navigate with arrow keys

**Non-Interactive Mode**:
- `--push=true`: Always push without prompting
- `--push=false`: Skip push without prompting
- `--force`: Automatically pushes (implies `--push=true`) with `--force-with-lease`

**Force Push**:
- `-f` or `--force-push=lease`: Uses `git push --force-with-lease` (safer, recommended)
- `-F` or `--force=force`: Uses `git push --force` (aggressive, use with caution)
- If either is set, automatically enables pushing (implies `--push=true`)

If pushing fails, the tool exits with an error.

### Create Confirmation

**Interactive Mode (default)**:
- Shows PR comparison URL (if available)
- Prompts: `⚠ --create was not provided. Please select an option:` with No/Yes menu
- Default: No (highlighted first) - requires confirmation to create
- Press Enter to keep default or navigate with arrow keys

**Non-Interactive Mode**:
- `--create=true`: Create without prompting
- `--create=false`: Skip without prompting

## How It Works

1. **Get PR Info**: Uses `gh pr view` to check if an open PR exists for the current branch. Merged, closed, or draft PRs are treated as non-existent.
2. **Determine Title**:
   - Single commit: Auto-detect from latest commit
   - Multiple commits: Show interactive menu or use `--title` flag
   - User can always select "Custom" to type custom title
3. **Check for Unpushed Changes**: 
   - Uses `git status` to detect unpushed commits
   - Interactive prompt or `--push` flag determines action
4. **Update or Create**:
   - If an open PR exists: Uses `gh pr edit` to update title and body
   - If no open PR exists (or PR is not open): Uses `gh pr create` to create new PR
5. **Get PR URL**: Uses `gh pr view` to fetch actual PR URL
6. **Return Result**: Displays success message with clickable PR URL

## Testing

Run unit tests:
```bash
gotestsum ./cmd
```

Uses `stretchr/testify` for assertions and lightweight mocks for git and GitHub interactions.

All 21 tests pass including:
- Interactive menu navigation
- Text input with special characters and spaces
- Cancellation handling
- Flag parsing and validation

## Troubleshooting

- **"--title / -t was not provided. Please select one:"**: Multiple commits without title. Select from menu or provide `--title`.
- **"selection cancelled by user"**: You pressed 'q' or Ctrl+C. Restart the command.
- **"no title provided"**: You cancelled text input. Try again or use `--title` flag.
- **"Error: -c, --commits must be greater than 0"**: The `--commits` flag must be at least 1.
- **"Push changes?" menu**: Your branch has unpushed changes. Select Yes to push or No to skip.
- **"Create PR now?" menu**: Confirms PR creation with diff. Select Yes to create or No to cancel.
- **"failed to push changes"**: The git push command failed. Check branch status with `git status`.
- **"failed to create PR"** or **"failed to update PR"**: Check authentication with `gh auth login` or repository permissions.

## Future Improvements

- Support additional PR options (e.g., draft status, reviewers, labels).
- Add dry-run mode to preview changes without updating.
- Support custom GitHub Enterprise instances (improved).
- Add colors to TUI for better visual feedback.
- Support pinned/favorite commit templates.
