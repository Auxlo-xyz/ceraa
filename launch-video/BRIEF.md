---
workflow: product-launch-video
flow: automation
storyboard: no
message: "Close the laptop. The agent keeps working."
aspect: 1920x1080
language: en
length: 45s
audience: developers who already run coding agents and are tired of losing a session when the terminal closes
angle: durable-execution
---

## Intent

Ceraa is an async-first Go coding agent with a durable Telegram bridge. It has no
marketing site to capture, so the video rebuilds the product surface for camera
rather than screen-recording one: the real terminal, the real Mini App, using the
repo's own design tokens.

The one claim: work outlives the terminal. Everything else in the cut is evidence
for that line. Confident, technical, unhurried. No hype language, no stock-photo
aesthetic, no invented numbers.

## Assets

- assets/mascot.png - the Ceraa mark: a winking cloud, white on pure black (1254x1254). Brand outro and hook.
- assets/fonts/ - Fredoka (variable) + DejaVu Sans Mono, shipped so type renders identically in headless Chrome.

## Customizations

- Ceraa's own `--accent: #3b6ff5` is used only for live/running state, matching the Mini App rule that accent is scarce and never decoration.
- Scene 3 (durable execution) must show a disconnect and a resume. That is the differentiator, not a nice-to-have.

## Notes

- Design tokens copied from `ceraa/miniapp/index.html` `:root`: bg `#000`, surface `#0c0c0c`, raised `#161616`, line `#1f1f1f`, text `#ededed`, muted `#8a8a8a`, faint `#5a5a5a`, accent `#3b6ff5`, warn `#d9a441`, radius pill 999 / card 16 / input 10, ease `cubic-bezier(0.23,1,0.32,1)`.
- Claims must stay inside the README: shared engine across CLI and Telegram, durable JSON sessions/steps/checkpoints, concurrent tools with cancellation, Telegram bridge with allowlist and Mini App, cost visibility. No invented metrics.
- No em dashes anywhere in on-screen copy.
- Terminal-native look: flat, hairlines for structure, no stacked grey panels.
