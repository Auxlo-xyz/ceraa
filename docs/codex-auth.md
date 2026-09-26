# Codex device authentication

Ceraa signs in to ChatGPT/Codex with a device code, stores the resulting tokens
in the encrypted secret store, and refreshes them as they expire. There is no
Codex CLI and no local `codex` install involved; Ceraa speaks the same HTTPS
protocol the Codex clients use.

## User flow

1. `/codex-login` in Telegram, or the Codex button in the hub.
2. Ceraa replies with a verification URL and a short user code.
3. Open the URL, sign in to ChatGPT, and approve the code.
4. Ceraa polls, completes the exchange, and confirms the account is linked.

The flow expires after 15 minutes. `/codex-status` reports whether a credential
is currently stored and when the access token expires.

## Prerequisite

Device code authorization must be enabled for the account **before** the login
starts. In ChatGPT settings, open **Codex → Security → Enable device code
authorization for Codex**.

If this is off, approval fails and the only fix is the account setting. Ceraa
cannot detect it from the token endpoint, so it says so in the error hint.

## Protocol

This is not RFC 8628. The endpoints are account-scoped and the pending state
arrives as an error body, not a 428.

| Step | Request |
| --- | --- |
| Mint | `POST https://auth.openai.com/api/accounts/deviceauth/usercode` |
| Poll | `POST https://auth.openai.com/api/accounts/deviceauth/token` |
| Exchange | `POST https://auth.openai.com/oauth/token` |
| Verify in browser | `https://auth.openai.com/codex/device` |

The client id is `app_EMoamEEZ73f0CkXaXp7hrann` and the redirect URI is
`https://auth.openai.com/deviceauth/callback`.

Mint returns `device_auth_id`, `user_code`, `interval`, and `expires_at`. Note
that `interval` is a **string**, and `expires_at` carries microseconds with a
zone offset. Both are parsed tolerantly rather than by a single strict layout.

Poll responses:

- Pending: HTTP 403 (sometimes 404 or 429) with
  `error.deviceauth_authorization_pending`. Retry at the server's `interval`.
- Approved: `authorization_code` plus a `code_verifier` for PKCE.
- Terminal: `expired_token`, `access_denied`, or `code_already_used`. Do not
  retry; the user must start a new login.

## Token storage and refresh

| Secret name | Contents |
| --- | --- |
| `codex_access_token` | access token (JWT) |
| `codex_refresh_token` | refresh token |
| `codex_expires_at` | Unix expiry, seconds |

All three are encrypted with the store key in `~/.config/ceraa/secret.key`.
Access tokens are short lived; the refresh token is long lived and **rotates**,
so every refresh invalidates the previous one.

Refresh is serialised behind a mutex. Two concurrent refreshes would race, and
the loser would persist a token the server had already revoked, which looks
exactly like an invalid-credential bug. Refresh runs 5 minutes before expiry.

## Testing

The fake suite covers the whole protocol against an in-process OpenAI stub:
mint, repeated pending responses, approval, PKCE exchange, encrypted storage,
each terminal error, expiry, cancellation, and a rotated refresh.

```
go test ./internal/codexauth/
go test -race ./internal/codexauth/
```

A live probe exists for verifying a real account. It needs a human to approve a
code, and it writes real credentials, so it is skipped unless explicitly
enabled, and it refuses to run without `CERAA_HOME` set:

```
CERAA_LIVE_CODEX=1 CERAA_HOME=$HOME/.config/ceraa \
  go test ./internal/codexauth/ -run TestLiveCodexDeviceAuth -v -timeout 20m
```

It prints the URL and code, then reports token sizes and expiry. It never prints
token values. `CERAA_HOME` is mandatory on purpose: with an empty value the
store resolves relative to the package directory and drops a decryptable
credential into the working tree. `secret.key` and `secrets.json` are
gitignored for the same reason.
