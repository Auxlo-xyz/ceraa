# Soraa Agent

Go coding harness + Telegram bridge. System prompt only from `soraacode`.

Built from scratch in Go. Single `11M` binary. No Node, no Bun.

## What it is

- **Harness**: LLM agent loop with 6 tools (`read`, `write`, `edit`, `bash`, `glob`, `grep`), 10 rounds max, OpenAI-compatible API.
- **Telegram bridge**: polling bot that combines directly into the harness, same as `soraacode` does (`soraacode serve` + `telegram-bridge`).
- **Prompt**: sole system prompt is `prompt/system.txt`, taken verbatim from `soraacode/agent/soraacode/src/session/prompt/default.txt` and rebranded `Soraa Code -> Soraa Agent`.

## Quick start

```bash
go build -o bin/soraa-agent .
./bin/soraa-agent version
./bin/soraa-agent "list files in ."
```

## Config

| Env | Default | Description |
|-----|---------|-------------|
| `SORAA_API_URL` | `https://api.atria-asi.ai/v1` | OpenAI-compatible base URL |
| `SORAA_API_KEY` | `OPENAI_API_KEY` | API key |
| `SORAA_MODEL` | `atria-dawn-preview` | Model ID |
| `TELEGRAM_BOT_TOKEN` | - | Telegram bot token |
| `TELEGRAM_ALLOWED_USER_ID` | - | Allowlisted user/chat ID |

```bash
export SORAA_API_URL=https://api.atria-asi.ai/v1
export SORAA_API_KEY=atr_...
export SORAA_MODEL=atria-dawn-preview

# harness only
./bin/soraa-agent "fix bug in main.go"

# telegram bridge + harness (polling)
export TELEGRAM_BOT_TOKEN=123:ABC
export TELEGRAM_ALLOWED_USER_ID=5967460976
./bin/soraa-agent telegram
```

## How it works

```
Telegram message -> polling (getUpdates) -> auth check -> agent.Run(prompt)
  -> LLM chat/completions with tools -> read/write/edit/bash/glob/grep loop
  -> reply to Telegram (Markdown, 4k chunked)
```

Reference: `soraacode/telegram-bridge` uses `grammy` + `@soraacode/sdk` + `soraacode serve` headless. This port reimplements the same flow in pure Go with `net/http` polling and direct `chat/completions` calls.

## Project layout

```
prompt/system.txt          # sole system prompt (from soraacode)
internal/prompt/prompt.go  # embed
internal/llm/client.go     # OpenAI-compatible client
internal/tools/tools.go    # 6 tools
internal/agent/agent.go    # 10-round loop
internal/telegram/bot.go   # polling bridge
cmd/root.go, cmd/telegram.go
main.go
```

## License

MIT - Emperor M.K
