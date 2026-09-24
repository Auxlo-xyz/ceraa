# Sooraa

Async-first Go coding agent with a durable Telegram bridge.

## What it is

- **Shared agent engine:** CLI and Telegram use the same `harness/coordinator.Runner`.
- **Durable execution:** sessions, model steps, tool operations, and recovery checkpoints are persisted as JSON.
- **Concurrent tools:** tool calls from one model response run concurrently with cancellation, permissions, and durable result records.
- **Telegram bridge:** long polling, no inbound port, strict user/chat allowlist, inline keyboards, callback controls, and a persistent Menu button.
- **Adaptive workflows:** compact project memory, approval-based skill proposals, evaluation baselines, and durable scheduled jobs.
- **Cost visibility:** provider usage is tracked by input, output, cached input, cache writes, reasoning, and total tokens. OpenRouter pricing is refreshed daily and stale prices are never used silently.
- **Providers:** OpenAI-compatible APIs, with no automatic provider or model default; choose a provider during Telegram onboarding.

## Quick start
```bash
go build -o bin/sooraa .
./bin/sooraa setup
./bin/sooraa doctor
./bin/sooraa start
./bin/sooraa version
./bin/sooraa "list files in ."
```

`setup` asks only for the Telegram bot token. Start the service with `sooraa start`, then choose a provider and complete provider/model/API-key setup in Telegram onboarding. Credentials supplied through environment variables are not copied into the config file. `doctor` checks configuration, provider reachability, Telegram connectivity, workspace access, and writable storage.

Run the Telegram bridge with environment variables:

```bash
export SOORAA_API_URL=https://your-provider.example/v1
export SOORAA_API_KEY=your-provider-key
export SOORAA_MODEL=provider/model-id
export TELEGRAM_BOT_TOKEN=123:ABC
./bin/sooraa start
```

The unified `sooraa start` command runs the Telegram service in the foreground. The systemd unit is `sooraa.service`.

## Configuration

Environment variables override `sooraa.json` and `~/.config/sooraa/config.json`.

| Variable | Default | Description |
|-----|---------|-------------|
| `SOORAA_API_URL` | none | OpenAI-compatible provider base URL |
| `SOORAA_API_KEY` | none | Provider API key |
| `SOORAA_MODEL` | none | Model ID |
| `SOORAA_CONTEXT_LIMIT` | `236000` | Maximum request context size |
| `SOORAA_MAX_OUTPUT_TOKENS` | `8192` | Maximum response tokens |
| `SOORAA_MAX_STEPS` | `10` | Maximum model/tool rounds per run |
| `SOORAA_SESSION_FILE` | `sessions` | Session JSON directory |
| `SOORAA_TOOL_OUTPUT_DIR` | OS temporary directory | Directory for saved large tool outputs |
| `SOORAA_MAX_TOOL_RESULT_CHARS` | `12000` | Model-visible tool result limit |
| `SOORAA_MEMORY_FILE` | `~/.config/sooraa/memory` | Compact project/session memory store |
| `SOORAA_SKILL_FILE` | `~/.config/sooraa/skills` | Versioned skills and proposals |
| `SOORAA_EVALUATION_FILE` | `~/.config/sooraa/evaluations.json` | Run metrics and cost baseline |
| `SOORAA_SCHEDULER_FILE` | `~/.config/sooraa/scheduler.json` | Durable scheduled jobs |
| `SOORAA_MODEL_CATALOG_URL` | `https://openrouter.ai/api/v1/models` | Public model metadata and pricing catalog |
| `SOORAA_MODEL_CATALOG_CACHE` | `~/.config/sooraa/model-catalog.json` | Local model catalog cache |
| `SOORAA_MODEL_CATALOG_REFRESH_HOURS` | `24` | Maximum catalog age before refresh |
| `TELEGRAM_BOT_TOKEN` | none | Telegram bot token |
| `TELEGRAM_ALLOWED_USER_ID` | none | Allowed Telegram user/chat ID |

The OpenRouter catalog endpoint requires no authentication. Pricing is calculated only when the exact model ID has a current, non-provider-variable price. A missing, stale, or uncertain catalog entry produces an explicit unavailable status rather than a guessed cost.

## Telegram controls

Open the control hub with `/menu`, the persistent `📋 Menu` button, or the inline hub shown after `/start`.

The hub provides buttons for status, sessions, model, agent mode, project, tools, todos, context, compaction, snapshots, permissions, memory, skill proposals, evaluations, schedules, and workspace files.

- **Memory:** add compact facts through the Add Memory button, then send the fact as the next normal message. Saved entries can be removed with buttons.
- **Skills:** feedback can create a versioned skill proposal through the agent. Approve or reject proposals with inline buttons. Approved versions can be rolled back from the skill store.
- **Evaluations:** the Eval button shows runs, success rate, average tokens, requests, and known cost per task. Candidate harness changes are guarded against quality drops, unknown costs, and cost-per-task regressions.
- **Schedules:** choose an interval button, then send the task as the next normal message. Jobs survive restarts, are locked against duplicate execution, and send results back to Telegram.

Text commands remain available for compatibility, but the normal user flow is the inline control hub and buttons.

## Architecture

```text
Telegram / CLI
     |
     v
coordinator.Runner
     |                    +----------------------+
     |                    | OpenRouter catalog  |
     |                    | daily price refresh  |
     v                    +----------------------+
sessionstore + memory + approved skills
     |
     v
contextbuilder -> llm.StreamingClient -> provider /chat/completions
     |
     v
operation.LocalManager -> concurrent tools -> durable results
     |
     v
evaluation baseline + scheduler + Telegram callbacks
```

The runner persists the system/setup prefix, conversation, assistant tool calls, tool results, run status, operation state, usage, cost, pricing status, and recovery metadata.

## Packages

| Package | Responsibility |
|---------|----------------|
| `harness/coordinator` | Shared durable runner, tool dispatch, callbacks, and recovery |
| `harness/llm` | OpenAI-compatible streaming, retries, usage parsing, pricing catalog, and cost calculation |
| `harness/sessionstore` | Atomic JSON sessions, operations, runs, usage, and crash recovery |
| `harness/contextbuilder` | Request assembly, system/context setup, and token budgeting |
| `harness/operation` | Concurrent tool execution and cancellation |
| `harness/tool` | Built-in tools, catalog tools, memory, and skill proposal tools |
| `harness/compaction` | Conversation summarization and tool-output pruning |
| `harness/memory` | Compact project and session memory |
| `harness/skills` | Versioned skills, feedback proposals, approval, and rollback |
| `harness/evaluation` | Per-run metrics, baselines, and quality/cost guards |
| `harness/scheduler` | Durable interval/one-time jobs and restart recovery |
| `harness/permission` | Human approval and remembered tool permissions |
| `harness/primitives` | Bounded shell, file, and glob primitives |
| `internal/telegram` | Long polling, inline menus, callbacks, scheduler execution, and notifications |

## Tool behavior

The default registry includes shell, read, write, glob, grep, view image, web fetch, web search, FTS search, question, todo, and catalog tools. Memory and skill-proposal tools are exposed only when the request contains a relevant intent, keeping the normal request schema small.

Large tool results are written to a file and replaced in the model context with a short path/size/tail summary. Web-search context limits are enforced. Snapshot, todo, permission, and operation state remain durable across restarts.

## Docker

The image is a long-polling service, so it does not expose an HTTP port. It includes CA certificates for provider, Telegram, and web-tool HTTPS requests, runs as a non-root user, and keeps runtime state under `/data/sooraa`.

Build the image:

```bash
docker build -t sooraa .
```

Run interactive setup once and persist the configuration/state volume:

```bash
docker volume create sooraa-data
docker run --rm -it -v sooraa-data:/data/sooraa sooraa setup
```

Start the Telegram service with the project directory mounted at `/workspace`:

```bash
docker run -d \\
  --name sooraa \\
  --restart unless-stopped \\
  -v sooraa-data:/data/sooraa \\
  -v "$PWD:/workspace" \\
  sooraa
```

`/data/sooraa` persists configuration, sessions, memory, skills, evaluations, schedules, model pricing cache, and the encrypted secret store. `/workspace` is the project the agent operates on. Use `docker logs -f sooraa` for process logs. Provider and Telegram environment variables remain supported as overrides; the normal onboarding path configures them from Telegram.

## Development

```bash
make build     # build the single binary
make test      # run tests with the race detector
make check     # run vet and gofmt checks
make fuzz      # run coordinator fuzz tests
make clean     # remove build and runtime artifacts
```

Direct validation commands:

```bash
go test -race ./...
go vet ./...
go build -o bin/sooraa .
```

The system prompt is maintained in `prompt/system.txt`. The project is Go-only and uses the short module path `sooraa`.

## License

MIT - Emperor M.K
