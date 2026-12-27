# precis

`precis` is a local-first PR review tool. It turns a flat git diff into a guided review brief: narrative chapters, a Mermaid change map, expandable surrounding context, and follow-up Q&A.

## Architecture boundaries

- **Single binary.** CLI, loopback HTTP/SSE API, and the embedded React UI ship in one `precis` executable via `//go:embed`. Do not add a separate daemon or require Node at runtime.
- **Pure Go.** Keep `CGO_ENABLED=0` so Linux CI can cross-compile `darwin/arm64`.
- **Read-only git.** `internal/forge/localgit` must never mutate the target working tree. Invoke `git` with explicit argv slices, never a shell string.
- **Provider seams.** Work vs home is config-driven:
  - `forge.DiffSource` / `forge.Forge` — diffs and file contents (`localgit` today; GitHub/GHE later)
  - `issue.Tracker` — intent/context (`noop` today; Jira / GitHub Issues later)
  - `llm.Provider` — narrative + Q&A (`offline` today; Anthropic / OpenAI-compatible / CLI later)
- **Domain first.** `internal/domain` holds `ReviewBrief` and related types. HTTP and CLI are adapters.

## Package layout

- `cmd/precis` — process entrypoint
- `internal/cli` — flags and `review` command
- `internal/domain` — brief, hunk, chapter, and answer types
- `internal/diffparse` — unified diff parser
- `internal/forge` — range parsing and forge interfaces
- `internal/forge/localgit` — local git implementation
- `internal/issue` — issue tracker interface + noop
- `internal/llm` — LLM interface + config types
- `internal/llm/offline` — deterministic analyzer
- `internal/review` — brief assembly
- `internal/api` — loopback HTTP API
- `internal/webui` — embedded frontend assets
- `web/` — TypeScript/React/Vite UI

## Domain invariants

- A `ReviewBrief` always has summary, ordered chapters, a diagram, metadata, and provider info.
- Chapters group hunks by component/story order, not alphabetical path order.
- Offline mode must remain 100% deterministic and work with zero API keys.
- File context lookups are read-only and keyed by the resolved base/head SHAs.
- The HTTP server binds to `127.0.0.1` only.

## Testing standards

- Parser changes need unit coverage and the golden fixture in `internal/diffparse/testdata/`.
- Forge tests use temporary git repos with synthetic files only. Never commit real work diffs, tokens, or private Jira URLs.
- Frontend tests use Vitest. Keep TypeScript `strict` and `noUncheckedIndexedAccess`.
- Prefer table-driven Go tests. Run the race detector.

## Verification

```bash
make check                 # gofmt, go vet, go test -race ./cmd ./internal, tsc, lint, vitest, embedded build
make build-darwin-arm64    # cross-compile check
golangci-lint run          # strict Go lint
```

`make check` is the required local and CI gate.
