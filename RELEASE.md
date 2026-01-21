# Release Process

This project uses [GoReleaser](https://goreleaser.com) for automated builds and releases.

## Quick Start: Local Build

To build binaries locally without setting up a GitHub remote:

```bash
# Build all platforms (output in ./dist/)
goreleaser build --snapshot --clean

# Or build for your current platform only
go build -ldflags "-X main.Version=v1.0.0 -X main.Commit=$(git rev-parse --short HEAD)"
```

Check the binary:
```bash
./dist/pr-sync_*/pr-sync --version
# or
./pr-sync --version
```

## Full Release (with GitHub remote)

Once you've set up a GitHub repository:

### 1. Configure Git Remote

```bash
git remote add origin https://github.com/YOUR_USERNAME/pr-sync.git
```

### 2. Tag the Release

```bash
git tag v1.2.3 -m "Release v1.2.3"
git push origin v1.2.3
```

### 3. Run GoReleaser

```bash
# Requires GITHUB_TOKEN environment variable
export GITHUB_TOKEN=ghp_xxxxxxxxxxxxxxxxxxxx
goreleaser release --clean
```

This will:
- Build binaries for macOS (amd64, arm64), Linux (amd64, arm64), and Windows (amd64, arm64)
- Create release archives (tar.gz for Unix, zip for Windows)
- Publish to GitHub Releases
- Generate changelog

### 4. Verify

Check [GitHub Releases](https://github.com/YOUR_USERNAME/pr-sync/releases)

## Development Build

Build without publishing:

```bash
goreleaser release --snapshot --skip=publish --clean
```

Binaries will be in `./dist/`

## Version Format

- Use semantic versioning: `vX.Y.Z` (e.g., `v1.0.0`, `v1.2.3`)
- Versions are embedded at build time via ldflags:
  - `main.Version`: The release tag (or "dev" for snapshots)
  - `main.Commit`: The git commit SHA

View the embedded version:
```bash
./pr-sync --version
```

## Troubleshooting

**Build fails with "no remote configured":**
- This is OK for local snapshot builds; use `--snapshot --skip=publish`
- For full releases, configure a git remote first

**"GITHUB_TOKEN not set":**
```bash
export GITHUB_TOKEN=ghp_xxxxxxxxxxxxxxxxxxxx
goreleaser release --clean
```

**Need to redo a release:**
```bash
git tag -d v1.2.3
git push origin :v1.2.3
# Fix issues, then retag and push
```

## Build Targets

The `.goreleaser.yaml` configuration builds for:
- **macOS**: amd64, arm64 (Apple Silicon)
- **Linux**: amd64, arm64
- **Windows**: amd64, arm64

