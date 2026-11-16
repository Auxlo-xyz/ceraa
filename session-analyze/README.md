# session-analyze

One-off export of the bot's session data for tool-call analysis, requested 2026-11-16.

- Window: 2026-11-02 .. 2026-11-16. All 33 records in the store were last modified inside it.
- Source: the faze session store, read read-only over the local session socket while the daemon ran. The store was not modified.
- sessions/ holds each raw session record gzipped (36.1 MB raw, 4.0 MB gzipped).
- stats.md is the human digest; stats.json the same numbers machine-readable.
- tool-timings-2026-11-16.csv carries per-tool timings the v1.2.7 binary logs (running since 17:48 UTC today, so it covers hours, not the whole window).
- Six of the 33 IDs are test artifacts from local test runs; they are marked kind=test-artifact in stats.json and listed in stats.md.
- Data here includes chat content: private repo only, never the public mirror.
