# Experiment log

## Entry 001 — 2026-12-27 — Scaffold the first vertical slice

**Goals.** Build `precis` as personal software and as an environment for agentic coding. The tool should turn alphabetical diffs into a guided review story: reordered chapters, a visual map, surrounding context, and follow-up questions about tradeoffs. The first milestone must already review a real local git diff end-to-end from a single binary.

**Stack rationale.** A Go CLI + loopback HTTP/SSE API + embedded TypeScript/React Vite UI matches the constraints already explored in the sibling `adju` experiment: one artifact, Linux and macOS, no runtime Node, and a browser UI that is easy to inspect. Go owns git/process/JSON plumbing; the frontend owns reading and navigation. Provider interfaces keep work (Enterprise GitHub, Jira, Claude) and home (other LLMs, local git) as configuration rather than forks.

**Initial agent-environment guardrails.**

- `AGENTS.md` records architecture boundaries, package layout, domain invariants, and the verification commands.
- `make check` is the single deterministic gate: gofmt, `go vet`, `go test -race ./...`, frontend `tsc --noEmit`, ESLint, Vitest, and the embedded binary build.
- CI repeats that gate and cross-compiles Linux + macOS.
- The default LLM is a deterministic offline analyzer so tests and first-run review need no API keys.
- Fixtures stay synthetic. The forge layer is read-only.

**Dogfood target.** Once this slice lands, review subsequent PRs to this repository with `precis review`.
