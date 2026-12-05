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
