# Agent guidance — stack-viewer

## Agreements source of truth

Treat the sibling `../elunium/agreements` repository as the source of truth for project standards, practices, and commitments.

## Before non-trivial work

Read **accepted** agreements only from:

- `../elunium/agreements/shared/accepted/`
- `../elunium/agreements/go/accepted/` (when present)
- `../elunium/agreements/stack-viewer/accepted/` (when present)

Do not treat `proposals/` as in force.

## Recording new decisions

When you make a lasting decision, record it under the right scope’s `proposals/` using `../elunium/agreements/TEMPLATE.md`:

- **Go tooling / conventions** (e.g. gofumpt, golangci-lint) → `../elunium/agreements/go/proposals/`
- **Cross-repo / universal** → `../elunium/agreements/shared/proposals/`
- **This repo only** → `../elunium/agreements/stack-viewer/proposals/`

Do not bury lasting decisions only in this repo’s README or in chat.

## Prefer superseding over duplicating

Prefer updating or superseding an existing agreement over creating a duplicate. Use the template’s **Supersedes** field and mark the prior agreement’s status as `Superseded` when replacing it.
