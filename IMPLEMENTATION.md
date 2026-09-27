# IMPLEMENTATION.md — Ceraa Extraction from Soraacode

> Source analysis: `/workspace/soraacode` (Bun 1.3 + Effect, 400+ TS files, `agent/core`, `agent/llm`, `agent/soraacode`, `telegram-bridge`) vs `/workspace/ceraa` (Go 1.27 single binary).

## 1. Overview

Soraacode is a full Effect-based headless agent with SSE server, Drizzle SQLite, 12 tools, 8 LLM protocols, plugin/MCP/LSP/PTY, scheduled tasks, compaction/revert. Ceraa is minimal async harness with 6 tools, JSON sessionstore, OpenAI-only streaming, raw net/http Telegram poll.

Gap is largest in bridge sync: soraacode bridge is 120+ compiled modules vs Ceraa `internal/telegram` 8 files. Harness, session, LLM, config are all richer in soraacode.

## 2. Telegram Bridge — How Sync Works

### 2.1 Runtime

- `telegram-bridge/dist/index.js` entry, `cli.js` daemon with PID/statefile, `config.js` builds `TELEGRAM_BOT_TOKEN`, `ALLOWED_USER_ID`, `SORAACODE_API_URL` (127.0.0.1:4097), `MESSAGE_MERGE_WINDOW_MS=1500`, `BASH_TOOL_DISPLAY_MAX_LENGTH=128`, `TRACK_BACKGROUND_SESSIONS`.
- `runtime/bootstrap.js` wizard from `.env.example`, `runtime/paths.js` `appHome/logFile`, `service/manager.js` daemon start/stop.
- `package.json` `soraacode-telegram@0.25.0` with `grammY@1.45`, `@grammyjs/menu`, `@soraacode/sdk@1.18`, `better-sqlite3`, `ws`.

Ceraa equiv: `internal/telegram/bot.go:130` long-poll `getUpdates?timeout=30`, `internal/config/config.go:66` env overrides. No daemon, no wizard, no proxy support.

### 2.2 Sync Bridge <-> Server

Flow:

```
Phone --getUpdates?timeout=30--> Bot (grammY) --authMiddleware--> promptQueue
      --BasicAuth--> Soraacode Server (Effect Stream SSE /global/event or /event/subscribe) --> Atria/OpenRouter
      <--SSE 30s idle, reconnect 1s->15s exponential--> event-subscription-service --> summaryAggregator
      --editMessageText/sendDocument--> Telegram --> Phone
      --pinnedMessageManager--> pinned status (tokens/cost)
```

Key files:

- `soraacode/client.js` SDK client `createSoraacodeClient({baseUrl, BasicAuth})` — all bridge calls go here.
- `soraacode/events.js` SSE core `subscribeToEvents(directory, cb)` tries `globalEvents.event()` then fallback `legacy event.subscribe`, `30s` idle timeout, `RECONNECT_BASE 1s->15s`, `normalizeEvent()` for payload differences, `setImmediate` yield to not block grammY.
- `soraacode/ready-lifecycle.js` `onReady()` -> `restoreAttachedCurrentSession()` or `trackBackgroundSessions`.
- `soraacode/auto-restart.js` monitor `300s` interval.
- `bot/services/event-subscription-service.js` 980+ lines aggregator: `summaryAggregator.setOnPartial/Complete/Tool/ToolFile/Subagent/Question/Permission/Thinking/Tokens/Cost/SessionCompacted/Idle/Error` + `ResponseStreamer`, `ToolCallStreamer`, `CompactProgressStreamer`, `ToolMessageBatcher`, `RunningToolTracker`, `assistantRunState`, `pinnedMessageManager`.

Ceraa equiv: `internal/telegram/agent-bridge.go:38` `runAgent` does `llm.Stream` loop with `sessionstore` and `operation.LocalManager`, callbacks `onReasoning/onTool/onAnswer` -> `bot.go:288` handlePrompt edits thinking message. No SSE, no summaryAggregator fanout.

Extraction: port SSE fallback + reconnect into `agent-bridge.go`, extend `coordinator.go` callbacks with `OnThinking/OnPermission/OnQuestion/OnToolFile`.

### 2.3 Managers (State Machines)

- `app/managers/attach-manager.js` followed session tracking.
- `assistant-run-state-manager.js` `startRun/finishRun`, `hasCompletedResponse`, `elapsedMs`.
- `background-session-manager.js` `trackBackgroundSessions` -> `buildBackgroundSessionOpenKeyboard`.
- `foreground-session-state-manager.js` `markIdle/Busy`.
- `prompt-queue-manager.js` FIFO `dispatchNextQueuedPrompt` after `sessionIdle`.
- `interaction-manager.js` + `permission-manager.js` generation `resolveRequest` + `question-manager.js` poll.
- `abort-suppression-manager.js` `USER_ABORT 90s` window.
- `summary-aggregation-manager.js` central fanout.

Ceraa has `harness/inbox/inbox.go:18` dedup `RequestID` and `bot.go:213` `allowID` check, no queue, no suppression.

### 2.4 Bot Layer

- Commands 24 files (`start/new/sessions/open/models/projects/mcp/skills/worktree/task/compaction/delete/rename/ls/messages/settings/status/help/abort/detach`).
- Callbacks 18 files (`agent/model/permission/question/file-browser/project`).
- Handlers 10 files (`text-message` merge window `1500ms`, `document/photo/voice` STT via `whisper-large-v3-turbo`, `media-group`, `rich-message` via `remark-gfm`).
- Menus 13 files (`inline-menu` builder, `agent/model/project/session/question/permission/file-browser/settings/context-control/worktree`).
- Middleware 4 (`auth`, `interaction-guard`, `stale-update`, `unknown-command`).
- Rendering 12 files (`pipeline`, `block-parser`, `chunker`, `markdown-to-telegram-v2`, `limits 4096` chunking).
- Streaming 6 (`response-streamer` edit vs draft, `tool-call-streamer`, `running-tool-tracker` tick `10s` max `2h`, `stream-throttle`, `compact-progress`).
- Pinned 3 (`pinned-message-manager` tokens/cost/context/files).

Ceraa: `bot.go:224` switch on `/start/help/menu/new/model/agent`, `callback.go:11` handles `close/menu`, `menus.Hub()` stub, `keyboard.Main()` reply, no STT/TTS, no chunker beyond `4000` truncate.

## 3. Full Feature Inventory — Ceraa vs Soraacode

### 3.1 Session Engine

Soraacode: `agent/core/src/session.ts` `Session.Service` with `list/create/get/messages/context/events/history/switchAgent/switchModel/prompt/shell/skill/compact/wait/interrupt/revert`, Drizzle `SessionTable/MessageTable`, `message-updater.ts` streaming, `execution/local.ts`, `runner/llm.ts` `toLlmMessage`, `run-coordinator.ts` concurrent tools, `compaction.ts` + `context-epoch.ts` summarization, `revert.ts` + `snapshot.ts` undo, `todo.ts` persisted `TodoWrite`.

Ceraa: `harness/sessionstore/store.go` JSON `Session{ID,Messages,Operations,Version,ParentID}` `Load/Save/Fork`, `harness/coordinator/coordinator.go` `RunAsync` event loop. Missing SQL history, compaction, revert, todo, token tracking.

### 3.2 Tool System (12 vs 6)

Soraacode: `tool/registry.ts` permission-filtered `whollyDisabled`, `bash`, `read`+`read-filesystem`, `write`+`edit`+`apply_patch`, `glob`, `grep` via `ripgrep/binary.ts`, `webfetch` Exa, `websearch`, `question` poll, `todowrite`, `skill` discovery, `shell` PTY with ID, `tool-output-store.ts` bounding + `outputPaths` -> `InputFile`.

Ceraa: `harness/tool/registry.go:240` `bash/read/write/glob/grep/view_image/webfetch/websearch/fts_search`, `harness/operation/operation.go:119` goroutines, `harness/primitives/primitives.go:18` bounded. Missing `edit/apply_patch`, `question`, `skill`, `todowrite`, permission, output store. New `fts_search` via `harness/search/fts.go` is Ceraa-only advantage.

### 3.3 LLM Layer

Soraacode: `agent/llm/src/llm.ts` `request/stream/generateObject`, `route/client.ts` `executor.ts`, protocols 7 files `anthropic/openai/openai-compatible/openai-responses/gemini/bedrock/shared`, providers 8 `anthropic/openai/google/azure/bedrock/openrouter/xai/cloudflare/github-copilot`, `schema/LLMRequest`.

Ceraa: `harness/llm/client.go:110` OpenAI-compatible `Stream` with retry `3`, `model.go`. Missing protocol translation, `generateObject`, Bedrock/Gemini.

### 3.4 Filesystem/Workspace

Soraacode: `filesystem.ts` via `@ff-labs/fff-bun` Parcel watcher, `ignore`/`protected`, `workspace.ts` `ProjectV2.resolve`, `location.ts`, `worktree` adapter, `file-mutation.ts`, `ripgrep.ts`.

Ceraa: `harness/primitives` + `harness/search` only.

### 3.5 Config & Auth

Soraacode: `config.ts` layered `global ~/.config/soraacode` + `project soraacode.jsonc` + `.soraacode` dirs, 15 sub-configs `agent/attachments/command/compaction/mcp/provider/permission`, `credential.ts` + `account.ts` SQL.

Ceraa: `internal/config/config.go:10` `CERAA_API_URL/KEY/MODEL`, `internal/secret/secret.go` AES `secret.key/secrets.json`, `internal/codexauth/codexauth.go` polling.

### 3.6 Prompting

Soraacode: `prompt/system.txt`, `session/system.ts` + `instruction.ts` + `reminders.ts`, `instruction-context.ts` registry, `agent.ts` Plan/Build.

Ceraa: `internal/prompt/prompt.go` reads `prompt/system.txt` at startup as the single copy (no embedded duplicate), `harness/contextbuilder/builder.go` truncates.

### 3.7 Permissions/Skills/Plugins/MCP/LSP/PTY

Soraacode: `permission.ts` `Ruleset deny/allow`, `question.ts` interview, `skill.ts` discovery, `plugin.ts` host `github-copilot/openai codex`, `lsp/client.ts`, `pty.ts` tickets, `catalog.ts` slash commands.

Ceraa: none.

### 3.8 Database & Observability

Soraacode: `database/database.ts` Drizzle `~/.local/share/soraacode`, migrations, `observability/logging.ts` OTLP, `util/retry` `effect-flock` `ripgrep/binary`.

Ceraa: `harness/redact`, `harness/search` FTS, no OTLP.

### 3.9 Server API

Soraacode: `agent/soraacode/src/server/server.ts` headless `soraacode serve` with 12 route groups `config/control/event/file/instance/mcp/permission/project/provider/pty/question/session/sync/workspace` + SSE `global.event` + WebSocket tracker.

Ceraa: no server, only the `bin/ceraa start` poller.

## 4. Prioritized Extraction Plan

### P0 — Bridge Sync Parity

1. **SSE subscription** Port `soraacode/events.js` fallback + `30s` idle + `1s->15s` reconnect into `internal/telegram/agent-bridge.go:38`. Replace raw `getUpdates` poll with `subscribeToEvents` talking to harness.

2. **Summary fanout** Port `event-subscription-service.js` `setOn*` into `harness/coordinator/coordinator.go` extend `OnContent/OnReasoning/OnToolDone` with `OnThinking/OnPermission/OnQuestion/OnToolFile`.

3. **Prompt queue + guards** Port `prompt-queue-manager` FIFO + `interaction-manager` + `abort-suppression 90s` into `internal/telegram/bot.go:182` `IsDuplicate` + `allowID` check. Add channel queue.

4. **Rendering pipeline** Port `bot/render/limits.js` `4096` chunking + `markdown-to-telegram-v2` + `telegram-text.js` dedup into `internal/telegram` `sendWithKeyboard:62`. Add `pinned-message-manager` tokens/cost.

### P1 — Harness Richness

5. **Tool registry** Permission `whollyDisabled` + stale-tool guard -> `harness/tool/registry.go:32`.

6. **Output store** Bounding + `outputPaths` -> `harness/operation/operation.go:196` `ResultEvent.Output` + Telegram `InputFile` `sendDocument`.

7. **Compaction** `session/compaction.ts` summarization -> `harness/contextbuilder/builder.go:25` replace truncate with summary.

8. **Question/Permission flows** Inline poll + `allowOnce/Always/deny` -> `internal/telegram/menus/menus.go` + `callback.go:11`.

9. **Catalogs** `skills/command/mcp` discovery -> `harness/tool` skill.

### P2 — Ops

10. **Scheduled tasks** 5-file cron `TASK_LIMIT 10` `timeout 120m` -> new `harness/scheduler`.

11. **STT/TTS** `whisper-large-v3-turbo` + `edge-tts` + `voice-handler` -> Ceraa stub `Voice received` `bot.go:207`.

12. **File handling** `file-browser` + `document-extractor` + `photo/document` real download `sendDownloadedFile` -> `bot.go:195`.

13. **Workspace** `ProjectV2.resolve` + `LocationServiceMap` -> `harness/primitives` cwd paths plus `PROJECTS_EXCLUDED_PATHS`.

### P3 — Observability

14. **Logging** `logger.js` `~/.soraacode/logs/bridge.log` + `safeBackgroundTask` -> `~/.config/ceraa`.

15. **Utils** `retry` backoff, `effect-flock`, `ripgrep/binary`, `session/todo`, `session/revert` snapshot.

## 5. Implementation Notes for Go

- Keep module `ceraa` short per `AGENTS.md:5`, imports `ceraa/internal/...`.
- Binary `go build -o bin/ceraa .` Go 1.27 single.
- System prompt only from `prompt/system.txt`, one copy, read at startup, not embedded.
- Async-first coordinator already exists, extend dispatch to concurrent.
- Web tools via Exa/Parallel MCP already via `webfetch/websearch`.
- Use `modernc.org/sqlite` for FTS (already added), keep `WAL` mode, batch in transactions.
- Rate limit wrapper `withTelegramRateLimitRetry` max 5 for `editMessageText` already partially in `bot.go:71` `http.Post`.

## 6. Next Steps

1. Implement P0 1-4 first — gives Ceraa same reliability as soraacode bridge.
2. Then P1 5-9 for tool parity.
3. P2/P3 as needed.

All paths above are absolute under `/workspace/soraacode` or `/workspace/ceraa` ready for `Read`/`Grep`.
