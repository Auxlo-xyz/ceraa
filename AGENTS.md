# AGENTS.md — Soraa Agent

## Module

- Module name: `soraa-agent` (short, no `github.com/...` prefix)
- Internal imports use `soraa-agent/internal/...`, not `github.com/emperormk01/soraa-agent/...`
- Keep GitHub path only in README clone URL, not in Go imports

## Build

- `go build -o bin/soraa-agent .`
- Go 1.27.0 (`go 1.27`), single binary, no Node/Bun
- System prompt only from `prompt/system.txt` (from soraacode)

## Style

- Go only, no TypeScript
- Async-first coordinator with concurrent tool dispatch
- Web tools (webfetch, websearch) via Exa/Parallel MCP
