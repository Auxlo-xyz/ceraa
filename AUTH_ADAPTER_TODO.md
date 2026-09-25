# Provider Auth Adapter TODO

## Hermes

- [x] Read Hermes `auth.json` without copying credentials into Sooraa.
- [x] Resolve API-key pool entries and provider state entries.
- [x] Normalize common Hermes provider aliases.
- [x] Refresh expiring credentials through native HTTP token endpoints.
- [x] Remove the runtime dependency on the Hermes CLI.
- [x] Add a Telegram onboarding option for Hermes-backed chat providers.
- [x] Add Sooraa-native Nous Portal device login with encrypted credential storage.
- [x] Keep credentials in memory only.
- [ ] Add native Responses API transport for `openai-codex`.
- [ ] Add native Anthropic Messages transport for `minimax-oauth`.
- [ ] Add Hermes profile selection when multiple Hermes providers are configured.
- [ ] Add explicit Hermes credential status and rotation commands in Sooraa.

## Freebuff

Freebuff is a hosted API client. The login flow, credential handling, and `/api/v1/me` validation are implemented natively in `internal/freebuff`; session admission and completions metadata are tracked below.

Implemented (mirrors the public CLI where client-side):

- [x] Reproduce the device-code login flow (`POST /api/auth/cli/code` + `GET /api/auth/cli/status`).
- [x] Echo `expiresAt` byte-for-byte and never reformat it (it is an HMAC input).
- [x] Use the CLI's 5-minute poll timeout and 5s interval; only a `user` object ends polling.
- [x] Store the Freebuff CLI "default" profile in Sooraa's encrypted secret store (no plaintext `credentials.json` mirror).
- [x] Read-only import of an existing Freebuff CLI `credentials.json` (including `null` name handling); never write it.
- [x] Stable `codebuff-cli-`-prefixed fingerprint id; reuse the CLI's when imported.
- [x] Reproduce the `Authorization: Bearer` API client with bounded retries, jittered backoff, and no retry on TLS failures.
- [x] Reproduce the `/api/v1/me` validation request (404 normalized to an auth failure; 5xx never clears state).
- [x] Reproduce Freebuff logout semantics (remote failure never blocks the local clear; always idempotent).
- [x] Add `/freebuff-login`, `/freebuff-status`, `/freebuff-logout` and an onboarding option.
- [x] Resolve the Freebuff credential for both the Telegram agent and the CLI runner.

Still open:

- [x] Reproduce hosted session admission and heartbeat headers (single-session profile; `GET` first, `POST` only when `GET` is `none`; POST retried only on 408/429/503).
- [x] Reproduce hosted chat-completions metadata (`codebuff_metadata` with `cost_mode: "free"`, `run_id`, `client_id`, `freebuff_instance_id`).
- [x] Handle the completion gate codes (`waiting_room_required` 428, `session_expired` 410, `session_superseded` 409, `session_model_mismatch` 409, `waiting_room_queued` 429, `model_unavailable` 410) by code **and** status, and wire recovery into the transport.
- [x] Distinguish `429 free_mode_capacity_deferred` (transient capacity) from a real rate limit.
- [ ] Reproduce optional `CODEBUFF_BYOK_OPENROUTER` forwarding.
- [ ] Reproduce direct BYOK behavior and credential redaction.
- [ ] Blocked: sponsored-run capability tokens are minted and verified server-side and are not in the public repository.
- [ ] Blocked: `x-freebuff-acting-user-id` / privileged user headers are honored only for the Freebuff Web service account.
- [ ] Optional: Desktop-style multi-session (`cli:`-prefixed instance ids, purchase continuity, attempt route). A single-user Telegram bot has no tabs or purchases, so the single-session profile is correct for launch.

### How quota is consumed

Quota is granted per **hosted session**, not per token. The sequence Sooraa runs:

1. `GET /api/v1/freebuff/session` — probe for a live row before committing.
2. `POST /api/v1/freebuff/session/admission` with `x-freebuff-model` — claim the slot.
3. `POST /api/v1/chat/completions` with `codebuff_metadata` (`cost_mode: "free"`, `run_id`, `client_id`, `freebuff_instance_id`) — spend the allowance.
4. Re-poll the session every ~30s to hold liveness and refresh the quota snapshot; `DELETE` on release so the slot returns immediately.

A gate rejection ending the session (`session_expired` 410 and friends) is recovered by re-admitting on the **same instance id** and re-issuing the request, bounded to two recoveries. A gate that does not end the session (`model_unavailable` 410) is never retried.

### Live-production findings (verified, not inferred)

- The API host is **`https://www.codebuff.com`**. The bare `codebuff.com` host answers a 301 to `www`, and Go strips `Authorization` on a cross-host redirect — so using the bare host makes every authenticated call arrive unauthenticated and look like a revoked token. Released Freebuff binaries bake in the `www` host. Sooraa does too, plus a redirect guard that re-attaches the credential only on an exact host:port match and refuses anything else.
- `/api/auth/cli/code` answers HTTP 200 even on failures; only a `user` object in `/api/auth/cli/status` means approved.
- `expiresAt` is epoch-millis as a JSON **number** in production, despite the TypeScript types declaring a string.
- `codebuff_metadata` is a **top-level** request-body field, not a nested provider object: the reference spreads `providerOptions["codebuff"]` into the body.
- The official CLI starts in `LITE` agent mode, which maps to `cost_mode: "free"`. Declaring any other cost mode alongside a Freebuff agent is the documented escalation shape, so Sooraa sends `free` and accepts the free-tier enforcement regime.
- Sooraa advertises `Freebuff-CLI/<version>` on hosted requests, matching the official CLI's `getCliAdRequestUserAgent` format, at the operator's request so traffic is not treated as an unrecognized client. The version tracks a published CLI release and is overridable with `SOORAA_FREEBUFF_CLI_VERSION`; an override that is not version-shaped or exceeds 16 characters falls back to the tracked default, because the server silently discards a version it cannot parse. Note that the server treats this header as a *lead for analysis*, not as enforcement — gating and throttling are driven by `cost_mode` and the hosted session, so this header changes how traffic is classified rather than what it is allowed to do.

Freebuff's hosted provider keys, session admission, quota, purchase, and country gating are server-side and are not available in the public repository. Sooraa treats Freebuff as a hosted API client, not as a local subscription-passthrough adapter. The hosted API base URL is a compile-time constant and is intentionally not env-overridable, because a process that can set one variable could otherwise redirect a bearer token to a host of its choosing.
