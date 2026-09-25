# AGENTS.md — Ceraa

## Module

- Module name: `ceraa` (short, no `github.com/...` prefix)
- Internal imports use `ceraa/internal/...`, not `github.com/emperormk01/sooraa/...`
- Keep GitHub path only in README clone URL, not in Go imports
- The project shipped as `sooraa` and was renamed to `ceraa` for launch. Backward
  compatibility is deliberate: `CERAA_*` env vars are canonical with `SOORAA_*`
  still read as a fallback, `internal/paths` resolves a pre-rename data directory
  when no Ceraa one exists, and the two encrypted secret entry names
  (`sooraa_native_hermes_*`, `sooraa_native_freebuff_default`) keep their old keys
  so live credentials are not stranded. Do not "tidy" those up.

## Build

- `go build -o bin/ceraa .`
- Go 1.27.0 (`go 1.27`), single binary, no Node/Bun
- System prompt only from `prompt/system.txt` (from sooraacode)

## Style

- Go only, no TypeScript
- Async-first coordinator with concurrent tool dispatch
- Web tools (webfetch, websearch) via Exa/Parallel MCP
