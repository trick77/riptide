# AGENTS.md

## Commands

- Gate: `make check` (starts the db itself). Plain `go test` in `backend/` skips DB tests without `SHIP_TEST_DSN`.
- `docker ps` fails → ask the user to start OrbStack. Tests only in `internal/testdb`'s per-test schemas: a local `public` may hold real data.
- Commit subjects + PR titles: Go style `area: what` (`api: …`, `store: …`), gated by ship; release notes list them by area.
- Fresh clone: `make hooks` before the first push (no Makefile: `go run github.com/trick77/ship@master hooks`; check, conform and init install it too); without the pre-push hook a push skips the gate.
- Schema: read `docs/schema.md` first (generated, regen in its header).

## Data

- **Read "Reading the event tables" in `docs/metrics.md` before any query.** Never infer intent from an event-type name.
- **Raw payload always stored**: whole body, even fields extracted into columns.
- **`riptide.json` is config, not data** (PR-edited, hot-reloaded): never into Postgres. Team keys: separate file, never committed.
- The bearer **is** the team identity: every webhook tagged `team = caller_team`.
- **No `service` column, no `service_id` on the wire**: aggregate by repo / pipeline / app, org-wide by `team`. Dropped; never re-propose.
- **Deploy↔commit join** per `docs/correlating-deploys-to-commits.md`. Never parse a SHA out of an image tag: 0 of 4 936 refs, all semver.
- **`change_type` on Bitbucket events only**: never denormalise onto pipeline / Argo rows, join on read.
- **CI events are source-tagged, not source-routed**: every CI posts to `/webhooks/pipeline`. No per-CI tables or endpoints.
- **Noergler: finops + reviewer precision only**, never PR lifecycle. Spend via `noergler_pr_rollups`, never SUM over `noergler_events` (cumulative, re-sent). Gap: a second decline after a reopen emits nothing.
- Automation: senders declare themselves; `automation` entries only for accounts nobody reports.
- Migration lock key `0x72697074` predates kit/migrate: never change it, old and new binaries must serialise.

## Metrics and analysis

- **Computed on read**: no aggregation tables, no rollup jobs in v1. One exception: `team_analyses`, LLM text about computed numbers, never the source of one.
- **No computation in the browser**: `internal/metrics` does every number, threshold, sort, search and top-N; the UI renders, formats and scales charts. Weeks are the viewer's calendar: the UI sends `tz`.
- **Lead time per PR, first commit to PROD** (owner), per `docs/dora-lead-time.md`; commit counts are never a basis.
- **Go judges, the model words**: verdicts come from `metrics.Assess`; the model sees aliased repos, writes numbers only as `{{fact}}`, picks levers only as glossary keys. A lever never presumes a cause riptide cannot see: tests in a build, a merge freeze behind a jam (user). Here only `mimo-v2.6-pro`; `gpt-6.1-sol` lives in the infra repo, through LiteLLM.
- **Judge only what the team causes**: infrastructure Apps and bot builds never raise a finding. No calm word unless `Assessment.Quiet` (owner, 2026-11).
- **Judge a team against its previous period or its own agreements** (owner), never DORA levels, surveys, other teams or outside benchmarks (user: outdated "wollen wir auf keinen fall").
- Build numbers never across run kinds (user: releases skip tests, feature builds fail more).

## Code

- No web framework, no ORM, no logging library: `net/http`, pgx raw SQL, ship's kit. Tests: real Postgres, never SQLite.
- No Kubernetes here: no manifests, Helm, Kustomize, cluster scripts. Database external.
- **Error bodies stay `{"detail": …}`** (senders read it): never kit's `WriteError` / `Recover` (`{"error": …}`). Responses are structs, not maps: `encoding/json` sorts map keys.
- Env vars `BACKEND_*`; senders' `RIPTIDE_TOKEN` / `RIPTIDE_URL` are theirs: leave them.
- `internal/parse` is pure; HTTP, auth, persist in `internal/api`. Never extract in a handler. Bitbucket parsing permissive (shapes vary), other sources strict.
- Authenticate before reading the body: a bad body behind a bad key is a 401, never a 422.
- `api/openapi.yaml` is the contract, tested against the real mux: handler + spec change in one commit.
- Logs: one JSON object per line on stdout (Splunk), field names generic across sources. **Exactly one `msg=webhook_processed` per authenticated, parsed request**, `delivery_id` even on ignored / skipped, new sources included. Persist failure → `webhook_persist_failed` + 500, never swallow.

## UI

- **German and English, de-CH number and date formats in both** (user: "das bleibt immer CH"). Language switch identical to ../noergler's (user). Facts search matches both languages' words: a shared `?q=` link works for every reader.
- **Stages always upper case on screen** via `stage()` in `format.ts` (user); data, API and config keep Argo CD's case.
- Screenshots or numbers from a real import never into the repo or a PR.

## Out of v1

Push back unless the user is explicit: change fail rate, rework rate, recovery time (no reliable incident source); backfill workers (ingestion is forward-only).
