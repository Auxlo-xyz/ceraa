# Sooraa

Async-first Go coding harness + Telegram bridge.

## What it is

- **Harness**: async agent loop with 6 tools (`bash`, `read`, `write`, `glob`, `grep`, `view_image`).
  Tools execute concurrently via goroutines in `harness/operation`.
  The coordinator (`harness/coordinator`) runs an event loop selecting over
  inbox events, operation results, and heartbeats.
- **Telegram bridge**: long-polling bot, no open ports, strict user ID whitelist.
- **Session persistence**: append-only JSON store in `sessions/` with fork/resume.
- **Providers**: OpenAI-compatible (default: Poolside `poolside/laguna-xs-2.1`).

## Quick start

```bash
go build -o bin/sooraa .
./bin/sooraa version
./bin/sooraa "list files in ."

# with telegram bridge
export TELEGRAM_BOT_TOKEN=123:ABC
export TELEGRAM_ALLOWED_USER_ID=5967460976
./bin/sooraa telegram
```

## Config

| Env | Default | Description |
|-----|---------|-------------|
| `SOORAA_API_URL` | `https://inference.poolside.ai/v1` | OpenAI-compatible base URL |
| `SOORAA_API_KEY` | (none) | API key for the provider |
| `SOORAA_MODEL` | `poolside/laguna-xs-2.1` | Model ID |
| `SOORAA_MODEL_MAX_RETRIES` | `3` | Max API retries |
| `SOORAA_MODEL_CATALOG_URL` | `https://openrouter.ai/api/v1/models` | Model pricing and metadata catalog |
| `SOORAA_MODEL_CATALOG_CACHE` | `~/.config/sooraa/model-catalog.json` | Local catalog cache |
| `SOORAA_MODEL_CATALOG_REFRESH_HOURS` | `24` | Maximum catalog age before refresh |
| `TELEGRAM_BOT_TOKEN` | - | Telegram bot token |
| `TELEGRAM_ALLOWED_USER_ID` | - | Allowlisted user/chat ID |

## Architecture

```
Telegram (phone) -> getUpdates (long-poll, 30s)
    |
    v
telegram/bot.go (auth check + inbox dedup)
    |
    v
coordinator.RunAsync -> LLM (streaming) -> tool dispatch (concurrent)
    |                    -> operation.LocalManager (goroutines) -> primitives (shell/file)
    v                    -> sessionstore (JSON persistence)
harness/llm, harness/tool, harness/operation, harness/contextbuilder, harness/primitives
```

### Components

| Package | Responsibility |
|---------|----------------|
| `harness/inbox` | Per-session deduplication with control messages (stop, heartbeat, settings) |
| `harness/coordinator` | Async event loop: inbox + operation results + heartbeat + grace period |
| `harness/sessionstore` | JSON file persistence with versioned items and fork support |
| `harness/contextbuilder` | Assembles LLM request, truncates, adds system prompt |
| `harness/llm` | OpenAI-compatible streaming client with retry logic |
| `harness/tool` | Registry of tools + translators that produce operation specs |
| `harness/operation` | Concurrent operation executor with cancel support |
| `harness/primitives` | Low-level primitives: shell, file read, glob (bounded output, timeouts) |

## Development

```bash
make build     # build binary
make test      # test with race detector
make check     # vet + gofmt
make fuzz      # run fuzz tests
make clean     # clean artifacts
```

Docker:
```bash
docker build -t sooraa .
docker run --rm sooraa version
```

## License

MIT - Emperor M.K
