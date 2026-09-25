# AGENTS.md — Ceraa

## Module

- Module name: `ceraa` (short, no `github.com/...` prefix)
- Internal imports use `ceraa/internal/...`, not `github.com/emperormk01/ceraa/...`
- Keep GitHub path only in README clone URL, not in Go imports
- `CERAA_*` is the only supported env prefix, `~/.config/ceraa` the only data
  directory, and `ceraa` the only name anywhere. There is no compatibility
  shim for any earlier name.

## Build

- `go build -o bin/ceraa .`
- Go 1.27.0 (`go 1.27`), single binary, no Node/Bun
- System prompt only from `prompt/system.txt` (vendored from the upstream
  TypeScript project; edit it there, never inline)

## Style

- Go only, no TypeScript
- Async-first coordinator with concurrent tool dispatch
- Web tools (webfetch, websearch) via Exa/Parallel MCP
