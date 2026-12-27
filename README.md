# precis

Personal software for reviewing a change as a guided story instead of a flat alphabetical diff.

`precis` builds a **review brief**: ordered narrative chapters, a Mermaid map of the changed components, expandable surrounding file context, and a follow-up Q&A panel. The first milestone runs entirely offline against a local git range.

## Quick start

```bash
make build
./bin/precis review HEAD~1..HEAD
./bin/precis review main..HEAD --json
```

`precis review` binds a loopback UI on `127.0.0.1` and opens a browser unless `--no-open` is set.

## Development

```bash
make check
make dev
make build-darwin-arm64
```

See `AGENTS.md` for architecture boundaries and `EXPERIMENT_LOG.md` for the running experiment notes.

## Providers

Defaults need no API keys:

- Forge: local git (`base..head` or `base...head`)
- Issues: noop
- LLM: deterministic offline analyzer

Config types and env vars (`PRECIS_FORGE`, `PRECIS_ISSUES`, `PRECIS_LLM`) are in place for GitHub, Jira, Anthropic, OpenAI-compatible, and local CLI providers.
