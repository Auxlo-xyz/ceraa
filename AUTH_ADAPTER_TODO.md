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

Freebuff will be implemented later as a hosted provider that mirrors the public CLI behavior exactly:

- [ ] Reproduce the device-code login flow.
- [ ] Reproduce `credentials.json` storage with restrictive permissions.
- [ ] Reproduce the `Authorization: Bearer` API client behavior.
- [ ] Reproduce the `/api/v1/me` validation request.
- [ ] Reproduce hosted session admission and heartbeat headers.
- [ ] Reproduce hosted chat-completions headers and metadata.
- [ ] Reproduce optional `CODEBUFF_BYOK_OPENROUTER` forwarding.
- [ ] Reproduce direct BYOK behavior and credential redaction.
- [ ] Reproduce Freebuff logout and expired-credential handling.
- [ ] Reproduce sponsored-run capability tokens only if required.

Freebuff’s hosted provider keys are server-side and are not available in the public repository. Sooraa must treat Freebuff as a hosted API client, not as a local subscription-passthrough adapter.
