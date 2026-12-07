# Motion Design Runbook

A complete, reproducible recipe for building this genre of video: a dark, terminal-native product launch film made of kinetic type, hard cuts and a designed audio bed. Everything below was actually used to build and ship `launch-video/renders/ceraa-launch.mp4` (45s, 1920x1080, 30fps, -18.8 LUFS).

Read it as a specification, not a story. Every number, path, flag and command in here is live on this machine. An agent that follows it end to end should get a finished, verified, pushed video without rediscovering anything.

Load the underlying skills first. They encode framework behaviour that is not guessable from the HTML:

| Skill | Path | Use it for |
| --- | --- | --- |
| `hyperframes` | `/workspace/.claude/skills/hyperframes/SKILL.md` | Router. Confirm intent, then route to a workflow |
| `hyperframes-core` | `/workspace/.claude/skills/hyperframes-core/SKILL.md` | Data attributes, clip rules, media placement, sub-compositions |
| `hyperframes-animation` | `/workspace/.claude/skills/hyperframes-animation/SKILL.md` | GSAP timeline patterns, easing, seek safety |
| `hyperframes-audio` | `/workspace/.claude/skills/hyperframes-audio/SKILL.md` | Mixing, `data-fx-chain`, automation lanes, ducking |
| `hyperframes-cli` | `/workspace/.claude/skills/hyperframes-cli/SKILL.md` | Command surface, lint, render, preview |
| `media-use` | `/workspace/.claude/skills/media-use/SKILL.md` | Sourcing BGM, SFX, TTS, media treatments |
| `product-launch-video` | via `hyperframes` router | The workflow this genre came from |

---

## 1. Environment

### 1.1 Required exports

Run every HyperFrames command with this environment. Omit any line and the render fails or silently uses the wrong binary.

```bash
export PATH=/workspace/nodejs/bin:/workspace/.local/bin:$PATH
export LD_LIBRARY_PATH=/workspace/.local/chrome-libs/root/usr/lib/x86_64-linux-gnu
export HYPERFRAMES_BROWSER_PATH=/workspace/.config/ceraa/browser/chromium-1321438/chrome
```

### 1.2 Toolchain inventory

| Tool | Version / path | Notes |
| --- | --- | --- |
| Node | `v22.14.0`, `/workspace/nodejs/bin` | Required `>= 18` |
| HyperFrames CLI | `0.8.114`, invoked `npx --yes hyperframes@0.8.114` | Pinned in `package.json`. `npx hyperframes usage` does NOT exist |
| Chromium | `128.0.6568.0`, `/workspace/.config/ceraa/browser/chromium-1321438/chrome` | Headless capture. `browserGpuMode probe -> software` (no WebGL) |
| Chrome libs | `/workspace/.local/chrome-libs/root/usr/lib/x86_64-linux-gnu` | 10 shared objects, extracted with non-root `apt-get` + `dpkg-deb -x` |
| ffmpeg / ffprobe | static `7.0.2` (johnvansickle), `/workspace/.local/bin` | `ffmpeg -version` header says 7.0.2. Needed for render AND for all measurement |
| Python | `3.11.14` | Measurement scripts, Lyria |
| numpy | `2.3.3` | Envelope analysis |
| google-genai | `2.28.0` at `/workspace/.local/bgmvenv` | Lyria BGM generation only |
| GSAP | vendored `assets/gsap.min.js` | Never load GSAP from a CDN. Render must be offline-deterministic |

### 1.3 Machine constraints

- `/workspace` is a 9.8G virtiofs volume. Keep at least 1G free or the VM crashes.
- `HOME` is `/workspace`. `/home/assistant` is not writable.
- No `sudo`, no `gcc`, no `make`, no `xz`, no `unzip`. `apt-get` only works with the non-root directory overrides.
- `whoami` fails (UID 1000, no passwd entry). Do not assume root.

### 1.4 Python venv for audio

```bash
python3 -m venv /workspace/.local/bgmvenv
/workspace/.local/bgmvenv/bin/pip install -q google-genai   # 2.28.0
```

---

## 2. Project scaffold

```
launch-video/
  index.html            the whole composition: CSS + DOM + one GSAP timeline
  package.json          dev / check / render / publish scripts, pinned CLI
  hyperframes.json      registry, paths (blocks/compositions, assets/assets), media.autoProxy
  meta.json             id + name
  BRIEF.md              workflow frontmatter: aspect, length, audience, angle
  .gitignore            renders/*  !renders/ceraa-launch.mp4  node_modules/
  assets/
    gsap.min.js
    fonts/              Fredoka.ttf (variable), DejaVuSansMono.ttf, DejaVuSansMono-Bold.ttf
    mascot.png           source mark, 1254x1254
    mascot-alpha.png     background-removed (flood fill from border), used in the outro
    audio/               mastered WAV SFX, placed in the composition
    sfx/                 untouched library copies + manifest.json + CREDITS.md
    bgm/                 bed.mp3
  renders/
    ceraa-launch.mp4     the shipped artifact (the only render git tracks)
    launch-video_*.mp4   dated intermediates, gitignored
```

`package.json` scripts, verbatim:

```json
"dev":     "npx --yes hyperframes@0.8.114 preview",
"check":   "npx --yes hyperframes@0.8.114 check",
"render":  "npx --yes hyperframes@0.8.114 render",
"publish": "npx --yes hyperframes@0.8.114 publish"
```

---

## 3. Command surface

### 3.1 The loop

```bash
npm run check     # lint + runtime + layout + motion + contrast, one command
npm run render    # capture frames, assemble mp4
```

Run `check` after every edit to `index.html`. Fix all errors before rendering. Render costs 4 to 5.5 minutes for 1350 frames, so never render to discover a lint error.

### 3.2 Other commands

```bash
npx hyperframes lint --verbose          # info-level findings
npx hyperframes lint --json             # machine-readable, for CI
npx hyperframes preview --background     # agent-safe persistent Studio preview
npx hyperframes preview --status
npx hyperframes preview --stop           # stop it explicitly after review
npx hyperframes docs <topic>            # topics: data-attributes gsap compositions rendering examples troubleshooting
npx hyperframes auth status             # HeyGen sign-in state
npx hyperframes media-use resolve --doctor
npx hyperframes media-use resolve --type bgm --intent "dark tech launch bed" --project .
npx hyperframes normalize-audio --reference target-audio --target user-audio --write
npx hyperframes skills update            # refresh skills, then restart the agent session
```

Do not wrap `npm run dev` in a shell background runner. It dies with the session while Chrome stays up and the port starts timing out. Use `preview --background`.

### 3.3 Expected check output

```
Lint      0 error(s), 7 warning(s), 0 info(s)
Runtime   0 errors, 0 warnings
Layout    0 issues across 9 sample(s)
Motion    0 errors, 0 warnings
Contrast  39/39 text checks pass WCAG AA
Snapshots disabled
Check passed
```

The 7 warnings are structural, not defects: 1 x `composition_file_too_large` and 6 x `nested_structure_needs_subcomposition` (one per scene). They are inherent to a single-file composition and were accepted. Splitting into `compositions/sc1..sc6.html` clears them and is the only known way to clear them.

### 3.4 Expected render output

```
[INFO] [Render:trace] {... "hasAudio":true ... "captureMode":"screenshot" ... "totalFrames":1350}
[INFO] Audio lowered by 1.3 dB to stay under -1 dBTP
◇  renders/launch-video_YYYY-MM-DD_HH-MM-SS.mp4
   5.0 MB - 45.0s video - rendered in 4m 9.7s
   screenshot capture - software gpu - compile 1.8s - capture 5m 13.7s - encode (during capture) 5m 13.7s - assemble 5.3s
```

- `hasAudio:true` is the signal that the mixer picked up the `<audio>` elements. If it is false or absent, your audio is silently dropped: the usual cause is an `<audio>` without `id`.
- Capture falls back to `screenshot` because BeginFrame needs `chrome-headless-shell`, which is not installed. This is expected, not a failure.
- `Audio lowered by N dB` is the true-peak safety pass. `N` is a direct readout of how much over-limit material your mix contains. See section 9.
- Dated renders accumulate. Copy the final one over `renders/ceraa-launch.mp4` before committing.

---

## 4. Composition architecture

### 4.1 Root

```html
<div id="root"
  data-composition-id="main"
  data-start="0"
  data-duration="45"
  data-fps="30"
  data-width="1920"
  data-height="1080">
```

One root per composition. `data-duration` must equal the sum of the scene slots or the tail goes black/silent.

### 4.2 The timeline

```js
const tl = gsap.timeline({ paused: true });
/* ...all tweens added at absolute composition times... */
window.__timelines = window.__timelines || {};
window.__timelines["main"] = tl;
```

Hard rules:

- Exactly one paused root timeline per composition, registered on `window.__timelines`.
- The guard `window.__timelines = window.__timelines || {}` is mandatory. Without it a second script or a reload can throw and take the whole timeline down.
- Every tween is positioned with an absolute composition-time argument, never a relative one.
- Never tween a property that CSS also animates on the same element.
- Never tween `.clip` with `autoAlpha` or `visibility`. Visibility is owned by the runtime; opacity is yours.
- Only deterministic logic. No `Date.now()`, no `Math.random()`, no network. The caret blink is driven by timeline time, not wall clock.

### 4.3 Scenes

```html
<section id="sc1" class="clip scene" data-start="0"    data-duration="7"    data-track-index="0">
<section id="sc2" class="clip scene" data-start="7"    data-duration="6.5"  data-track-index="1">
<section id="sc3" class="clip scene" data-start="13.5" data-duration="11.5" data-track-index="2">
<section id="sc4" class="clip scene" data-start="25"   data-duration="10.5" data-track-index="3">
<section id="sc5" class="clip scene" data-start="35.5" data-duration="5.5"  data-track-index="4">
<section id="sc6" class="clip scene" data-start="41"   data-duration="4"    data-track-index="5">
```

- `data-start` marks an element as timed. Without it the element is always visible.
- `class="clip"` is a convention, not a runtime requirement, but lint warns `timed_element_missing_clip_class`. Omit it on `<video>` and `<audio>`.
- `data-track-index` is Studio display only. The render never reads it. One lane per scene, audio on lanes 6+.
- One untimed `#backdrop` div sits outside every scene and survives all hard cuts, so a cut never flashes the wrong colour.

### 4.4 Cue sheet: every animation, exact times

Copy this table when rebuilding the genre. Times are composition seconds.

**Scene 1, 0 to 7, the ask worked in a terminal**

| t | target | motion |
| --- | --- | --- |
| 0.15 | `#s1-term` | opacity 0->1, scale 0.94->1, y 26->0, 0.6s, `power3.out` |
| 0.95 | `#s1-typed` | type `ceraa ask "fix the failing test"` at 26 cps (30 chars, ends 2.104) |
| 0.9 | `#s1-caret` | solid while typing, then 0.8s square-wave blink to 6.9 |
| 2.8, 3.35, 3.9, 4.5 | `#s1-l2`..`#s1-l5` | opacity 0->1, x -22->0, 0.45s, `power2.out` |
| 6.4 | `#s1-term` | opacity 1->0, scale 1->0.9, 0.55s, `power2.in` |

**Scene 2, 7 to 13.5, the claim**

| t | target | motion |
| --- | --- | --- |
| 7.3 | `#s2-a` | y 36->0, 0.6s, `power3.out` |
| 8.7 | `#s2-b` | y 50->0, scale 0.97->1, 0.65s, `back.out(1.5)` |
| 9.9 | `#s2-rule` | scaleX 0->1, 0.5s, `power3.out`, origin `left center` |
| 11.2 | `#s2-sub` | y 20->0, 0.5s, `power2.out` |

**Scene 3, 13.5 to 25, durable execution**

| t | target | motion |
| --- | --- | --- |
| 13.8 | `#s3-eyebrow` | y 16->0, 0.45s, `power2.out` |
| 14.3 | `#s3-h` | y 28->0, 0.6s, `power3.out` |
| 15.4 | `#s3-card` | y 40->0, scale 0.975->1, 0.7s, `power3.out` |
| 16.4, 16.9, 17.4, 17.9 | `#s3-r1`..`#s3-r4` | x -26->0, 0.5s, `power2.out` |
| +0.18 each | `.. .s3-ck` | scale 0->1, 0.4s, `back.out(2.4)` |
| 18.8 | `#s3-warn` | scale 0.8->1, 0.5s, `back.out(2)` |
| 19.7 | rows | opacity 1->0.4, 0.5s, `power2.inOut` |
| 21.0 | `#s3-warn` | opacity 1->0, scale 0.9, 0.35s, `power2.in` |
| 21.3 | `#s3-acc` | scale 0.8->1, 0.5s, `back.out(2)` |
| 21.3 | rows | opacity 0.4->1, 0.5s, `power2.out` |
| 21.3 / 21.5 | `#s3-v1` out, `#s3-v2` in | y -20 / y 20->0 |
| 22.7 | `#s3-foot` | y 20->0, 0.5s, `power2.out` |

**Scene 4, 25 to 35.5, one engine two surfaces**

| t | target | motion |
| --- | --- | --- |
| 25.3 | `#s4-title` | y -40->0, 0.6s, `power3.out` |
| 26.0 | `#s4-l` | x -720, rotateY 26, scale 0.85 -> x 0, rotateY -6, scale 1, 1.1s, `power3.out` |
| 26.25 | `#s4-r` | mirrored from +720 / rotateY -26 to rotateY +6 |
| 27.6, 27.9 | `#s4-badge-l`, `#s4-badge-r` | scale 0->1, 0.5s, `back.out(2.4)` |
| 28.6 | both cards | y -11 / y +11, 1.6s, `repeat:3`, `yoyo:true`, `sine.inOut`, phase opposed |
| 29.6 | `#s4-foot` | y 20->0, 0.5s, `power2.out` |

**Scene 5, 35.5 to 41, the one command**

| t | target | motion |
| --- | --- | --- |
| 35.7 | `#s5-h` | y 26->0, 0.5s, `power3.out` |
| 36.5 | `#s5-h` | scale 1->0.6, y 0->-46, color -> `#8a8a8a`, 0.7s, `power3.inOut` (headline demotes to make room) |
| 36.9 | `#s5-pill` | scaleX 0.34->1, y 30->0, 0.6s, `back.out(1.7)` |
| 37.5 | `#s5-typed` | type `ceraa setup` at 14 cps (11 chars, ends 38.286) |
| 37.45 | `#s5-caret` | blink to 41.0 |
| 37.75 | `#s5-meta` | y 18->0, 0.45s, `power2.out` |
| 38.6 | `#s5-chips` | y 18->0, 0.45s, `power2.out` |
| 38.7 | `.chip` | y 14->0, 0.4s, `power2.out`, `stagger: { each: 0.12 }` |

**Scene 6, 41 to 45, brand outro**

| t | target | motion |
| --- | --- | --- |
| 41.2 | `#s6-glow` | opacity 0->1, 0.9s, `power2.out` |
| 41.2 | `#s6-face` | scale 0.72->1, 0.65s, `back.out(1.8)` |
| 41.9 | `#s6-word` | y 28->0, 0.5s, `power3.out` |
| 42.6 | `#s6-rule` | scaleX 0->1, 0.45s, `power3.out`, origin left |
| 43.0 | `#s6-tag` | y 18->0, 0.5s, `power2.out` |

### 4.5 Reusable motion helpers

Typewriter. The visible text is a pure function of the tween value, so a seek to any time renders the correct substring:

```js
function typeAt(sel, text, start, cps) {
  const el = document.querySelector(sel);
  const st = { n: 0 };
  tl.to(st, {
    n: text.length,
    duration: text.length / cps,
    ease: "none",
    onUpdate() { el.textContent = text.slice(0, Math.round(st.n)); },
  }, start);
}
```

Caret. Solid while typing, then a square-wave blink driven by timeline time so every rendered frame is reproducible:

```js
function caret(sel, showAt, typeEnd, sceneEnd) {
  const el = document.querySelector(sel);
  const span = sceneEnd - showAt;
  const cycles = Math.max(1, Math.round(span / 0.8));
  const st = { p: 0 };
  tl.to(st, {
    p: Math.PI * 2 * cycles,
    duration: span,
    ease: "none",
    onUpdate() {
      const t = tl.time();
      const solid = t >= showAt && t < typeEnd;
      el.style.opacity = solid || Math.sin(st.p) > 0 ? "1" : "0";
    },
  }, showAt);
}
```

Use `tl.to` on a proxy object, never `tl.fromTo` on a proxy. `gsap_repeated_fromto_without_baseline` fires on `fromTo` without a baseline and pollutes the lint.

### 4.6 Design tokens

```css
:root {
  --bg: #000;        /* pure black, never lifted */
  --surface: #0c0c0c;
  --raised: #161616;
  --line: #1f1f1f;
  --fill: #1f1f1f;
  --text: #ededed;
  --muted: #8a8a8a;
  --faint: #5a5a5a;
  --accent: #3b6ff5;  /* SCARCE. live / running states only, max one per frame */
  --warn: #d9a441;    /* failure or loss states only */
  --r-pill: 999px;  --r-card: 16px;  --r-input: 10px;
  --mono: "Ceraa Mono", monospace;
  --sans: "Ceraa Sans", sans-serif;
  --ease: cubic-bezier(0.23, 1, 0.32, 1);
}
```

Fonts are declared in-file with `@font-face` pointing at local `.ttf`. A named `font-family` without an in-file `@font-face` renders as a fallback in headless Chrome. Never depend on a system font or a web font.

`--sans` is Fredoka, shipped as the variable font `Fredoka.ttf` (axes `wdth`, `wght`; the face declares `font-weight: 300 700`, so any weight in that range resolves without a second file). `--mono` stays DejaVu Sans Mono.

Accent discipline is the single biggest visual rule: blue marks one thing, the live or running state. Scattered blue reads as decoration and kills the technical register.

### 4.7 Pacing

45 seconds, six scenes, no scene shorter than 4s and none longer than 11.5s.

| Slot | Length | Role |
| --- | --- | --- |
| 1 | 7.0s | Cold open. Real interface, real typing. Earns the claim |
| 2 | 6.5s | The claim. Two lines, one rule, one sub. Nothing else |
| 3 | 11.5s | Longest scene. Evidence: list, failure, recovery |
| 4 | 10.5s | The architecture. Two symmetric cards with opposed idle |
| 5 | 5.5s | The call to action. One command, three chips |
| 6 | 4.0s | Brand. Mark, wordmark, rule, tagline |

Hard cuts at 7, 13.5, 25, 35.5 and 41. Every cut has an audio hit on it (section 8). Between cuts, land the end state of the previous beat before the next `data-duration`, so a seek to any frame is valid.

Group stagger cap is about 0.5s. Longer reads as a conveyor belt rather than a reveal.

---

## 5. Audio attribute reference

All audio attributes are JSON-encoded in the HTML. When the attribute is double-quoted, the JSON's own quotes must be written `&quot;`. A single-quoted attribute is invisible to scripts that regex `name="..."`, and the render then refuses the whole mix rather than shipping a plausible-but-wrong dry track.

| Attribute | On | Meaning |
| --- | --- | --- |
| `id` | `<audio>`, `<video>` | REQUIRED. The mixer selects `audio[id][src]`. No id means the render is silent. Lint: `media_missing_id` (error) |
| `src` | `<audio>` | Relative path from the composition file |
| `data-start` | `<audio>` | Seconds from the start of the composition when placed at root. Scene-local when inside a sub-composition |
| `data-duration` | `<audio>` | Seconds of the clip. Can be omitted to use the file's intrinsic length |
| `data-media-start` | `<audio>` | Offset INTO the source file. Use it to play only part of a long source without trimming the file |
| `data-volume` | `<audio>` | Static gain, default 1. Range 0 to 3.98 (up to +12 dB) |
| `data-track-index` | `<audio>` | Studio display lane only. Two overlapping clips on the same index warn `duplicate_audio_track` |
| `data-automation` | `<audio>`, `<hf-audio-group>` | Envelope lanes. `t` is seconds from the CLIP start, not the composition |
| `data-fx-chain` | `<audio>`, `<hf-audio-group>` | Ordered effect rack |
| `data-fx-carve` | `<audio>` only | Duck settings for a voice bed. Clip-only, never on a bus |
| `data-audio-group` | `<audio>` | Membership in an `<hf-audio-group>` bus |
| `data-has-audio` | `<video>` | Keeps sound on the video clip. Never add `muted` alongside it |

Never add `crossorigin` to `<video>` or `<audio>`. Lint rejects it unconditionally as `media_crossorigin_breaks_preview`.

Do not call `video.play()`, `audio.play()`, `pause()` or seek in composition code. HyperFrames owns playback.

### 5.1 Automation lane

```json
{ "version": 1, "lanes": [
  { "target": "volume", "points": [
    { "t": 0, "v": 0 }, { "t": 2, "v": 0.51 }, { "t": 45, "v": 0 } ] },
  { "target": "fx.n2.gain", "points": [
    { "t": 0, "v": 0 }, { "t": 1, "v": -6, "curve": 0.4 } ] }
]}
```

- `target` is `volume` (0..1) or `fx.<nodeId>.<param>` (in the parameter's own unit: dB, Hz).
- The lane holds its first value backwards and its last value forwards.
- Max 512 points per lane.
- On an `<hf-audio-group>` bus the clock is COMPOSITION time; on a clip it is clip-local.
- Lint `audio_volume_double_automation` fires if a volume lane coexists with a GSAP `volume` tween. The lane wins, the tween is ignored. Pick one.
- Never combine a `data-volume` with a `volume` lane expecting multiplication. Use one mechanism. In this project the bed has a lane and no `data-volume`; every SFX has `data-volume` and no lane.

### 5.2 Effect rack

```html
data-fx-chain="{&quot;version&quot;:1,&quot;nodes&quot;:[
  {&quot;type&quot;:&quot;highpass&quot;,&quot;id&quot;:&quot;n1&quot;,&quot;label&quot;:&quot;Remove Rumble&quot;,&quot;params&quot;:{&quot;frequency&quot;:120,&quot;q&quot;:0.707,&quot;poles&quot;:&quot;2&quot;}},
  {&quot;type&quot;:&quot;peaking&quot;,&quot;id&quot;:&quot;n2&quot;,&quot;label&quot;:&quot;Mud Cut&quot;,&quot;params&quot;:{&quot;frequency&quot;:1600,&quot;gain&quot;:-6,&quot;q&quot;:1.4}},
  {&quot;type&quot;:&quot;limiter&quot;,&quot;id&quot;:&quot;n3&quot;,&quot;params&quot;:{&quot;limit&quot;:-1}}]}"
```

- Node order is signal order.
- `id` is a stable handle for automation. Automation addresses ids, never positions.
- `label` names the node's job in Studio. Write one whenever there are two nodes of the same type.
- `enabled: false` is bypass. Absent means enabled.
- `fromCarve: true` marks nodes a carve generated. Never set it by hand: the next carve deletes them.
- Params are in human units (dB, ms, Hz) and out-of-range values clamp on read.
- Params backed by a Web Audio `AudioParam` are automatable. The four worklet effects (`compressor`, `limiter`, `gate`, `bitcrush`) expose none at all: a lane on them is silently inert.
- Preview plays an unreadable chain dry so the composition stays workable. The render refuses the whole mix.

### 5.3 Group bus

```html
<hf-audio-group id="voiceover" data-label="Voiceover" data-volume="0.9"
  data-fx-chain="{...}"></hf-audio-group>
<audio id="vo-1" data-audio-group="voiceover" ...></audio>
```

One chain, one fader, one automation clock over every member. Use it when the same treatment belongs on several tracks. A single-member bus buys nothing except composition-time clock semantics.

---

## 6. SFX library

19 files at `assets/sfx/`, with `manifest.json` and `CREDITS.md`. Copy the credited files into `assets/audio/` when mastering them, and keep the originals plus `CREDITS.md` in the repo so attribution survives.

| File | Length | Use it for |
| --- | --- | --- |
| `whoosh` | 0.57s | Punchy whoosh/impact, fast reveal or hard transition accent |
| `whoosh-short` | 0.57s | Quick swipe, snappy transition, scene cut |
| `whoosh-cinematic` | 5.54s | Sweeping scene transition, peak lands on the cut |
| `impact-bass-1` | 2.12s | Logo or hero snap, headline slam |
| `impact-bass-2` | 2.59s | Sustained deep hit, brand sting |
| `riser` | 10.03s | Cinematic build. Real content ends at 4.5s, the rest is silence |
| `click` | 0.37s | Crisp UI click, button press |
| `click-soft` | 0.37s | Quiet tick, soft selection, checklist row |
| `key-press` | 0.4s | Single keystroke |
| `typing` | 1.5s | Typing burst behind a typewriter |
| `pop` | 0.72s | Element appear, chip, tag, badge |
| `ping` | 1.32s | Sharp accent on a key reveal |
| `chime` | 2.5s | Gentle positive beat, success, confirmation |
| `notification` | 2.46s | Alert, message-in, toast |
| `sparkle` | 1.8s | Shine highlight on a hero element |
| `error` | 1.62s | Failure state, wrong beat |
| `glitch-1` | 2.64s | Punchy digital glitch, hard-cut accent |
| `glitch-2` | 3.5s | Harsh chaotic transition |
| `glitch-3` | 3.1s | Subtle low-key glitch texture that sits under other audio |

### 6.1 Genre assignment map

What to reach for at each structural moment:

| Moment | Sound |
| --- | --- |
| Scene cut (short, snappy) | `whoosh-short`, peak on the cut |
| Scene cut (sweeping, long) | `whoosh-cinematic`, start `cut - 2.54` so the peak lands on the cut |
| Headline lands / claim slam | `impact-bass-1` |
| Checklist row or list item | `click-soft` |
| Badge, chip or tag appears | `pop` |
| Failure, disconnect, wrong | `error` |
| Success, resumed, confirmed | `chime` |
| Typing under a typewriter | `typing` |
| Build into the final sting | `riser`, trimmed to its loud tail with `data-media-start` |
| Brand mark lands | `impact-bass-2` |

---

## 7. Sourcing music

### 7.1 Preflight (mandatory)

```bash
npx hyperframes auth status
npx hyperframes media-use resolve --doctor
```

If not signed in, STOP and put the choice in front of the human: sign in for the HeyGen music catalog, or continue offline with local generation. Never silently pick for them.

### 7.2 Local generation with Lyria

Requires `$GEMINI_API_KEY` or `$GOOGLE_API_KEY`. The key is passed as an environment variable only. Never write it to a file, never commit it, never echo it.

```bash
GEMINI_API_KEY='<key>' /workspace/.local/bgmvenv/bin/python \
  /workspace/.claude/skills/media-use/audio/scripts/lyria-recipe.py \
  --output assets/bgm/raw.wav \
  --duration 45 \
  --prompt "Dark minimal technology underscore for a developer tool launch, low pulsing synth bass, glassy arpeggio, sparse restrained percussion, confident unhurried build, cinematic tech reveal, clean and premium, no vocals" \
  --negative-prompt "vocals, singing, bright acoustic piano, cheerful pop melody, ukulele, trap hats, comedy sound" \
  --bpm 100 --brightness 0.6 --density 0.45 --scale MINOR
```

| Flag | Meaning | This project |
| --- | --- | --- |
| `--duration` | Seconds of audio to collect | 45 |
| `--bpm` | Tempo | 100 |
| `--brightness` | 0..1, higher is brighter | 0.6 (dark) |
| `--density` | 0..1, higher is a fuller mix | 0.45 (sparse) |
| `--scale` | `MAJOR` `MINOR` `PENTATONIC` or empty | `MINOR` |
| `--prompt` / `--negative-prompt` | Weighted 1.0 / -1.0 | See above |

Mood guidance: default SaaS is `uplifting corporate tech, bright modern piano with synth pads` at 108 BPM. For this genre go darker: minor, 95 to 105 BPM, brightness 0.5 to 0.65, density 0.4 to 0.5, low bass plus glassy arpeggio, explicitly no vocals.

Output: 48kHz stereo 16-bit WAV, `BGM: path (45.00s)`.

The engine is `models/lyria-realtime-exp` under `api_version=v1alpha` and it prints an `ExperimentalWarning`. That is normal.

### 7.3 Full audio engine (TTS + BGM + SFX in one pass)

```bash
node /workspace/.claude/skills/media-use/audio/scripts/audio.mjs \
  --request ./audio_request.json --out ./audio_meta.json --only bgm
```

`bgm.mode` is `retrieve` (HeyGen catalog, never silently generates), `generate` (local) or `none`. If `bgm_pending: true` comes back, run `audio/scripts/wait-bgm.mjs` before the final render.

---

## 8. Placing audio against the timeline

### 8.1 Align on measured peaks, never on intuition

`data-start` is chosen so the sound's energy peak lands on the visual event. Measure the peak first:

```python
import wave, numpy as np
w = wave.open(path); a = np.frombuffer(w.readframes(w.getnframes()), dtype=np.int16).astype(np.float64)
sr = w.getframerate(); hop = int(sr * 0.02)
env = np.array([np.sqrt((a[i:i+hop]**2).mean()+1e-12) for i in range(0, len(a)-hop, hop)])
print("energy peak at", np.argmax(env) * 0.02, "s")
```

Then `data-start = event_time - energy_peak_offset`.

Measured offsets for this library (mono 10ms/20ms RMS window):

| File | Energy peak offset | Placement rule |
| --- | --- | --- |
| `whoosh` | 0.16s | start = cut - 0.16 |
| `whoosh-short` | 0.16s | start = cut - 0.16 |
| `whoosh-cinematic` | 2.54s | start = cut - 2.54 (peak mid-file) |
| `impact-bass-1` | 0.12s | start = event - 0.12 |
| `impact-bass-2` | onset at 0, flat until 2.0 | start = event (the hit IS the start) |
| `riser` | 3.00s, content ends 4.50s of 10.03s | trim with `data-media-start` |
| `error` | 0.73s | start = event - 0.73 |
| `chime` | 0.42s | start = event - 0.42 |
| `pop` | 0.12s | start = event - 0.12 |
| `click-soft` | 0.05s | start = event - 0.05 |
| `typing` | 0.45s (broad) | start = typewriter start |

Two traps in that table:

- `riser.mp3` is 10.03s but its audio stops at 4.50s. Place it with `data-media-start` so only the loud build plays, or you will schedule five seconds of silence.
- `impact-bass-2` starts at full level. Treating it like a swell (starting it 2s early) puts the hit in the wrong place.

### 8.2 Lane assignment

Audio lanes are display only, but overlapping clips on one index warn. Split the hits across two lanes so no lane has a time overlap, and give long swells their own lane:

| Lane | Content |
| --- | --- |
| 6 | Music bed |
| 7 | Short hits, group A (typing, row ticks, chime, one badge, cut, setup) |
| 8 | Short hits, group B (slam, cut, error, other badge, logo) |
| 9 | Long material (cinematic whoosh, riser) |

### 8.3 This project's final audio, verbatim

```html
<audio id="bgm" src="assets/bgm/bed.mp3" data-start="0" data-duration="45" data-track-index="6"
  data-automation="{&quot;version&quot;:1,&quot;lanes&quot;:[{&quot;target&quot;:&quot;volume&quot;,&quot;points&quot;:[
    {&quot;t&quot;:0,&quot;v&quot;:0},{&quot;t&quot;:2,&quot;v&quot;:0.51},{&quot;t&quot;:37.3,&quot;v&quot;:0.51},
    {&quot;t&quot;:37.7,&quot;v&quot;:0.21},{&quot;t&quot;:38.7,&quot;v&quot;:0.51},{&quot;t&quot;:40.9,&quot;v&quot;:0.51},
    {&quot;t&quot;:41.2,&quot;v&quot;:0.28},{&quot;t&quot;:43,&quot;v&quot;:0.28},{&quot;t&quot;:45,&quot;v&quot;:0}]}]}"></audio>

<audio id="sfx-type-in"     src="assets/audio/typing.wav"            data-start="0.95"  data-duration="1.5"   data-track-index="7" data-volume="0.6"></audio>
<audio id="sfx-cut-1"       src="assets/audio/whoosh-short.wav"      data-start="6.84"  data-duration="0.575" data-track-index="8" data-volume="0.65"></audio>
<audio id="sfx-slam"        src="assets/audio/impact-bass-1.wav"     data-start="8.58"  data-duration="2.116" data-track-index="8" data-volume="0.6"></audio>
<audio id="sfx-cut-2"       src="assets/audio/whoosh.wav"            data-start="13.34" data-duration="0.575" data-track-index="8" data-volume="0.65"></audio>
<audio id="sfx-row-1"       src="assets/audio/click-soft.wav"        data-start="16.53" data-duration="0.366" data-track-index="7" data-volume="0.9"></audio>
<audio id="sfx-row-2"       src="assets/audio/click-soft.wav"        data-start="17.03" data-duration="0.366" data-track-index="7" data-volume="0.9"></audio>
<audio id="sfx-row-3"       src="assets/audio/click-soft.wav"        data-start="17.53" data-duration="0.366" data-track-index="7" data-volume="0.9"></audio>
<audio id="sfx-row-4"       src="assets/audio/click-soft.wav"        data-start="18.03" data-duration="0.366" data-track-index="7" data-volume="0.9"></audio>
<audio id="sfx-link-lost"   src="assets/audio/error.wav"             data-start="18.07" data-duration="1.62"  data-track-index="8" data-volume="0.7"></audio>
<audio id="sfx-resumed"     src="assets/audio/chime.wav"             data-start="20.88" data-duration="2.5"   data-track-index="7" data-volume="0.7"></audio>
<audio id="sfx-sweep"       src="assets/audio/whoosh-cinematic.wav"  data-start="22.46" data-duration="5.544" data-track-index="9" data-volume="0.4"></audio>
<audio id="sfx-badge-cli"   src="assets/audio/pop.wav"               data-start="27.48" data-duration="0.72"  data-track-index="8" data-volume="0.55"></audio>
<audio id="sfx-badge-tg"    src="assets/audio/pop.wav"               data-start="27.78" data-duration="0.72"  data-track-index="7" data-volume="0.55"></audio>
<audio id="sfx-cut-3"       src="assets/audio/whoosh-short.wav"      data-start="35.34" data-duration="0.575" data-track-index="7" data-volume="0.65"></audio>
<audio id="sfx-type-setup"  src="assets/audio/typing.wav"            data-start="37.5"  data-duration="1.5"   data-track-index="7" data-volume="1"></audio>
<audio id="sfx-rise"        src="assets/audio/riser.wav"             data-start="38.2"  data-duration="4.6"   data-track-index="9"
  data-automation="{&quot;version&quot;:1,&quot;lanes&quot;:[{&quot;target&quot;:&quot;volume&quot;,&quot;points&quot;:[
    {&quot;t&quot;:0,&quot;v&quot;:0.2},{&quot;t&quot;:2.4,&quot;v&quot;:0.45},{&quot;t&quot;:3,&quot;v&quot;:0.6},{&quot;t&quot;:4.6,&quot;v&quot;:0.6}]}]}"></audio>
<audio id="sfx-logo"        src="assets/audio/impact-bass-2.wav"     data-start="41.2"  data-duration="2.592" data-track-index="8" data-volume="0.5"></audio>
```

Bed lane shapes an intro fade (0 to 2s), a duck to 0.21 under the setup typing (37.7 to 38.7), a duck to 0.28 under the outro sting (41.2 to 43), and a tail fade (43 to 45). The riser lane is a swell: 0.2 rising to 0.6 so the build grows in level as it grows in pitch.

---

## 9. Mastering

### 9.1 The core insight

The render applies a true-peak pass and lowers the WHOLE mix to reach -1 dBTP. Every dB it lowers costs you everywhere. One element sitting near full scale drags the entire film down by exactly that amount. So the job is: get the peaks off the ceiling, then put the loudness back.

Track the readout:

```
[INFO] Audio lowered by 1.3 dB to stay under -1 dBTP
```

Target `N < 0.5`. When `N` is large, find the element with the highest `data-volume` times its file peak and reduce that one, not everything.

### 9.2 Measurement

```bash
ffmpeg -hide_banner -nostats -i FILE -af ebur128     -f null -   # I: LUFS, LRA, Threshold
ffmpeg -hide_banner -nostats -i FILE -af volumedetect -f null -  # max_volume, mean_volume dB
```

Read `I` (integrated), `LRA` (loudness range) and `max_volume`. ebur128 prints `I:` on a line starting with whitespace, so match with `^\s+I:`.

Caveat: for very short or very sparse clips the integrated gate can exclude everything and report nonsense (`click-soft` reads -70.0 LUFS). For those, trust `max_volume` instead.

### 9.3 Normalizing the SFX

Gain is static, so use `volume` rather than `loudnorm` to avoid pumping. Cap the gain so the output peak never reaches the ceiling:

```
gain_db = min(target_I - measured_I, -1.0 - measured_peak_db)
ffmpeg -y -i IN.mp3 -af "volume=<gain>dB,alimiter=limit=0.891:attack=1:release=40" -c:a pcm_s16le OUT.wav
```

Targets used for this library:

| Category | Target I | Reason |
| --- | --- | --- |
| `impact-bass-*`, `riser` | -13 LUFS | Big hits, but they must not set the ceiling |
| `whoosh*` | -16 LUFS | Transition accent |
| `error`, `chime`, `pop` | -16 LUFS | Narrative beats that must be legible |
| `typing` | -18 LUFS | Texture |
| `click-soft` | peak-based | Integrated gate lies for it; set the peak instead |

Measured first pass, in and out:

| File | in I | in peak | gain | out I | out peak |
| --- | --- | --- | --- | --- | --- |
| `whoosh` | -15.2 | -2.1 | -0.8 | -15.0 | -1.9 |
| `whoosh-short` | -15.2 | -2.1 | -0.8 | -15.0 | -1.9 |
| `whoosh-cinematic` | -14.1 | 0.0 | -1.9 | -14.9 | -0.7 |
| `impact-bass-1` | -6.5 | -0.4 | -7.5 | -13.0 | -6.9 |
| `impact-bass-2` | -4.5 | 0.0 | -9.5 | -13.0 | -8.5 |
| `riser` | -6.6 | 0.0 | -7.4 | -13.0 | -5.8 |
| `error` | -29.3 | -21.2 | +13.3 | -15.0 | -6.9 |
| `chime` | -28.0 | -9.3 | +12.0 | -15.2 | 0.0 (re-did at +8.3 to avoid limiting) |
| `pop` | -21.3 | -3.2 | +5.3 | -17.2 | 0.0 (re-did at +2.2) |
| `typing` | -30.6 | -9.0 | +12.6 | -18.7 | 0.0 (re-did at +8.0) |
| `click-soft` | -70.0 (gate lies) | -5.4 | see note | -70.0 | -12.0 at -6.6 dB, later +3 dB to -9.0 |

When a file comes out with `peak == 0.0`, the limiter engaged and ate transient. Back the gain off to `min(gain, -1 - measured_peak)` and re-measure.

### 9.4 Compressing the bed

This is the single highest-leverage move in the whole runbook.

```bash
ffmpeg -y -i assets/bgm/raw.wav \
  -af "volume=6dB,alimiter=limit=0.891:level=0:attack=5:release=60" \
  -c:a libmp3lame -q:a 0 assets/bgm/bed.mp3
```

Result: `I -12.2 LUFS`, `peak -0.9 dBFS` (was `I -17.3`, `peak 0.0` on the uncompressed bed). Crest factor drops from 17.3 dB to 11.3 dB.

Then set the body lane so the EFFECTIVE level stays where you want it:

```
body_lane = 10 ** ((target_effective_I - bed_file_I) / 20)
         = 10 ** ((-18.2 - (-12.2)) / 20) = 0.51
```

At lane 0.51 the bed sits at -18.0 LUFS with a file peak of only -6.7 dBFS, so it no longer competes for the ceiling and the SFX have somewhere to go.

`alimiter` GOTCHA: `level` defaults to `true`, which auto-makes-up gain after limiting and puts the peak straight back where it started. That is why a naive `volume=6dB,alimiter=...` appears to do nothing. Always pass `level=0` when you want the ceiling to hold.

Typing sounds are the opposite of music: they are all transient, so limiting them REDUCES their loudness (measured: +10 dB into a -6 dB wall cost 9 dB of integrated loudness). Never compress a typing or click bed expecting it to get louder. Make room for it by ducking the music instead.

### 9.5 Final mix targets

| Metric | Value |
| --- | --- |
| Integrated | -18.8 LUFS |
| LRA | 2.9 LU |
| Sample peak | -1.6 dBFS |
| Mean | -19.7 dB |
| True-peak lowering | 1.3 dB (accept, chase below 0.5 if possible) |

Design intent behind those: body around -19 to -20 dB RMS, outro sting about 5 dB above body (not 10), fade-in complete by 2s, fade-out reaching -36 dB RMS by 44s.

---

## 10. Verification

You cannot listen. Verify numerically.

### 10.1 Hit presence

Decode to mono float and compare a baseline window against a post-onset window:

```python
import subprocess, numpy as np
raw = subprocess.run(["ffmpeg","-v","error","-i",MP4,"-ac","1","-ar","48000","-f","f32le","-"],
                     capture_output=True).stdout
a = np.frombuffer(raw, dtype=np.float32); sr = 48000; hop = int(sr*0.05)
env = np.array([np.sqrt((a[i:i+hop]**2).mean()+1e-12) for i in range(0, len(a)-hop+1, hop)])
db = lambda x: 20*np.log10(x+1e-12)
base = db(env[int((t-0.6)/0.05):int((t-0.1)/0.05)].mean())
peak = db(env[int((t-0.1)/0.05):int((t+0.5)/0.05)].max())
```

A hit is present when `peak - base` is clearly positive. Reference values from the shipped render:

| Event | delta |
| --- | --- |
| Typewriter starts, scene 1 | +12.1 dB |
| Cut at 7.0 | +7.9 dB |
| Headline slam | +4.9 dB |
| Cut at 13.5 | +2.7 dB |
| Checklist rows | +3.7 / +4.7 dB |
| Link lost | +7.4 dB |
| Resumed | +6.5 dB |
| Sweep on the cut at 25.0 | +13.8 dB |
| Badge | +11.6 dB |
| Cut at 35.5 | +4.8 dB |
| Riser peak | +6.1 dB |
| Logo sting | +6.5 dB |

Anything under about +2 dB is inaudible. Anything over +12 dB is probably dominating.

METRIC TRAP: the baseline window must sit inside the same bed condition as the peak window. If you duck the bed at `t` and measure the baseline from `t-0.6`, the baseline is pre-duck and the delta reads negative even when the sound is perfectly audible. For a ducked element, compare against the local floor INSIDE the duck instead. The scene-5 typing reads `-0.6 dB` against a pre-duck baseline but its keys sit +8 dB above the ducked bed, which is what the listener hears.

### 10.2 Level envelope

Print per-second RMS and eyeball the shape:

```python
for k in range(45):
    v = env[int(k/0.05):int((k+1)/0.05)]
    print(f"{k:2d}s {db(v.mean()):6.1f} {'#'*int(max(0,(db(v.mean())+45))*0.7)}")
```

Expected shape for this genre: fade in from -28, body oscillating -17 to -21, cuts visible as 1 to 2 dB dips, sting +4 to +5 dB over body, tail falling to -36.

For a finer look at a single beat, drop to 50ms steps over a 3s window and annotate the events. That is how the duck depth was chosen.

### 10.3 Visual verification

- Brightness scan at 5fps over all frames. No run below 3.0 mean. Dips only at designed cuts.
- Screenshots: the user cannot see inline images in chat, so a `Read` on an image is NOT delivery. Send via Telegram (section 12).
- The `Read` tool can serve a stale image regardless of path. Verify image changes numerically (region stats, numpy) rather than trusting a single Read.

---

## 11. Ship it

### 11.1 Git

```bash
cd /workspace/ceraa
git add launch-video
git -c user.name="Emperor M.K" -c user.email="emperormk01@gmail.com" \
  commit -m "<concise message, no em dashes>"
GH_TOKEN=$(gh auth token --user emperormk01) \
  git -c credential.helper='!gh auth git-credential' push origin main
```

Rules:

- Push after every successful change, without asking.
- Author is always `Emperor M.K <emperormk01@gmail.com>`, in every repo, regardless of which account owns the remote.
- NEVER run `git remote -v`. It renders the embedded credential into the session. Read the host with `git config --get remote.origin.url | sed 's#//.*@#//#'`.
- Never write API keys or tokens into any tracked file. Verify with `git grep -l '<key prefix>'` before committing.

### 11.2 Telegram delivery

Screenshots and video go to Telegram. Read the bridge credentials from the running bridge process and never print them:

```python
# token/chat read from /proc/<bridge pid>/environ, never echoed
# POST multipart to https://api.telegram.org/bot<TOKEN>/sendVideo
# fields: chat_id, supports_streaming=true, caption, video=<file>
```

Verified working: `sendVideo ok: True message_id: <id>`. Bot API accepts up to 50 MB, so a 5 MB mp4 uploads directly.

---

## 12. Never do this

- Never add `class="clip"` to `<audio>` or `<video>`.
- Never omit `id` on `<audio>`. The render is silently silent.
- Never add `crossorigin` to media.
- Never tween `visibility` or `autoAlpha` on a `.clip`.
- Never mix a GSAP `volume` tween with a `data-automation` volume lane.
- Never set `fromCarve: true` by hand.
- Never run `alimiter` without `level=0` when you intend the ceiling to hold.
- Never compress a typing or click sound expecting more loudness. Duck the bed instead.
- Never place a file by its nominal length. Measure where its energy actually peaks.
- Never forget that `riser` is 10.03s long with 5.5s of silence at the end.
- Never load GSAP, fonts or any asset from the network. The render must be offline-deterministic.
- Never use `Date.now()`, `Math.random()` or a fetch in composition code.
- Never render before `npm run check` is clean.
- Never use em dashes in on-screen copy, docs or commit messages. Hyphens and colons only.
- Never put a secret in a tracked file.

## 13. Ship checklist

1. Exports from section 1.1 set.
2. Skills loaded.
3. `index.html` root, one paused timeline, six scenes with non-overlapping slots.
4. Cue sheet lands every end state before the next `data-duration`.
5. `npm run check`: 0 errors.
6. SFX normalized with capped gain, WAV placed, ids on every element.
7. Bed compressed with `level=0`, body lane computed from the measured file I.
8. Peaks measured, `data-start = event - energy_peak`.
9. No lane has two overlapping clips.
10. `npm run render`: `hasAudio:true`, lowering under 0.5 dB if possible.
11. Integrated, LRA and peak measured; hit deltas all positive.
12. Per-second envelope matches the expected shape.
13. Final mp4 copied to `renders/ceraa-launch.mp4`.
14. Committed as Emperor M.K, pushed.
15. Delivered to Telegram.
