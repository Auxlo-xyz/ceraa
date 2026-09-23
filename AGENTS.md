# AGENTS.md — Sooraa

## Module

- Module name: `sooraa` (short, no `github.com/...` prefix)
- Internal imports use `sooraa/internal/...`, not `github.com/emperormk01/sooraa/...`
- Keep GitHub path only in README clone URL, not in Go imports

## Build

- `go build -o bin/sooraa .`
- Go 1.27.0 (`go 1.27`), single binary, no Node/Bun
- System prompt only from `prompt/system.txt` (from sooraacode)

## Style

- Go only, no TypeScript
- Async-first coordinator with concurrent tool dispatch
- Web tools (webfetch, websearch) via Exa/Parallel MCP
