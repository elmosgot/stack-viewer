# stack-viewer

A Midnight Commander–style terminal UI for reviewing git and pull-request changes with the same IntelliJ-style word alignment Zooid uses ([jbdiff-ts](https://github.com/elmosgot/jbdiff-ts)).

## Status

Read-only navigator:

- Left: source group (**F1** local / **F2** worktrees / **F3** branches / **F4** PRs), then the indented file list for the selected source
- Right: Zooid-style side-by-side word diff (embedded jbdiff engine; no external `jbdiff` process)
- **Tab** cycles focus: sources → files → diff

## Requirements

- Go 1.26+ (to build from source)
- `git` on `PATH`
- `gh` on `PATH` for pull-request sources (optional; missing `gh` marks PRs unavailable)

## Install from release

GitHub Actions publishes binaries for **Linux** (Debian/WSL), **macOS**, and **Windows** when a version tag is pushed.

1. Open the [latest release](https://github.com/elmosgot/stack-viewer/releases/latest).
2. Download the asset for your OS/arch, for example:

```bash
# Linux amd64 (Debian, Ubuntu, WSL)
VERSION=v0.1.0   # or use the tag from the releases page
curl -fsSL -o stack-viewer \
  "https://github.com/elmosgot/stack-viewer/releases/download/${VERSION}/stack-viewer_${VERSION}_linux_amd64"
chmod +x stack-viewer
./stack-viewer --version
```

Other assets: `linux_arm64`, `darwin_amd64`, `darwin_arm64`, `windows_amd64.exe`. Each release also includes `checksums.txt`.

### Cut a release (maintainers)

```bash
git tag v0.1.0
git push origin v0.1.0
```

That runs the **Release** workflow and creates a GitHub Release with the binaries.

## Build

```bash
go build -o bin/stack-viewer ./cmd/stack-viewer
./bin/stack-viewer
```

Run from inside a git repository (or pass `--repo /path/to/repo`).

To refresh the embedded diff engine after jbdiff-ts changes, see [`internal/diff/BUILD.md`](internal/diff/BUILD.md).

## Code quality

```bash
golangci-lint run ./...
golangci-lint fmt ./...
go test ./...
```

Standards live in `../elunium/agreements` — see [AGENTS.md](AGENTS.md).
