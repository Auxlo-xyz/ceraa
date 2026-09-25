# AGENTS.md — Ceraa

## Module

- Module name: `ceraa` (short, no `github.com/...` prefix)
- Internal imports use `ceraa/internal/...`, not `github.com/emperormk01/ceraa/...`
- Keep GitHub path only in README clone URL, not in Go imports
- The project shipped briefly under a placeholder name and was renamed to
  `ceraa` for launch. Two encrypted secret entry names
  (`sooraa_native_hermes_*`, `sooraa_native_freebuff_default`) deliberately keep
  their original keys so live credentials are not stranded. Do not "tidy" those
  up. `CERAA_*` is the canonical env prefix; the old prefix is still read as a
  fallback for deployments that have not been updated.

## Build

- `go build -o bin/ceraa .`
- Go 1.27.0 (`go 1.27`), single binary, no Node/Bun
- System prompt only from `prompt/system.txt` (from sooraacode)

## Style

- Go only, no TypeScript
- Async-first coordinator with concurrent tool dispatch
- Web tools (webfetch, websearch) via Exa/Parallel MCP
