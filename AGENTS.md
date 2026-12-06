# AGENTS.md

## Commands

```bash
make check                           # the gate (ship check): starts the compose db image itself
cd backend && go test -race ./...    # DB tests skip without SHIP_TEST_DSN (compose `db`)
```

`docker ps` fails → ask the user to start OrbStack. Tests only in `internal/testdb`'s per-test schemas: a local `public` may hold real data.

- Commit subjects + PR titles: Go style `area: what` (`api: …`, `store: …`), gated by ship; release notes list them by area.
- Fresh clone: `make hooks` before the first push (no Makefile: `go run github.com/trick77/ship@master hooks`; check, conform and init install it too); without the pre-push hook a push skips the gate.
- Schema: read `docs/schema.md` first (generated, regen in its header).

## Architecture invariants

- **Raw payload always stored**: whole body, even fields extracted into columns.
- **`riptide.json` is config, not data** (teams + automation rules, PR-edited, hot-reloaded). Never into Postgres.
- **Team keys: separate file**, mounted in prod, never committed. The bearer **is** the team identity: every webhook tagged `team = caller_team`.
- **No `service` column, no `service_id` on the wire.** Aggregate by repo / pipeline / app, org-wide by `team`. Dropped; never re-propose.
- **Metrics computed on read.** No aggregation tables, no rollup jobs in v1. One exception: `team_analyses` and its Monday schedule, LLM text about computed numbers, never the source of one (kept for cost, history, follow-up).
- **LLM analysis: Go judges, the model words.** Signals, verdicts and focus repos come from `metrics.Assess`. The model sees aliased repos, writes numbers only as `{{fact}}` and picks levers only as glossary keys. A lever never presumes a cause riptide cannot see: tests in a build, a merge freeze behind a jam (user). Here only `mimo-v2.6-pro`; `gpt-6.1-sol` lives in the infra repo, through LiteLLM.
- **Judge only what the team causes**: infrastructure Apps and bot builds never raise a finding. No calm word (nothing stands out, unremarkable, nothing stuck) unless `Assessment.Quiet`: measured and compared (owner, 2026-11).
- **No computation in the browser.** `internal/metrics` computes every number, bucket, percentile, threshold, classification, sort, search and top-N; the UI renders, formats (de-CH) and scales charts only. One source of truth, tested in Go against real Postgres. Weeks are the viewer's calendar: the UI sends `tz`.
- **Deploy↔commit join: release-commit compare links first, then the full image reference** (identical strings), per `docs/correlating-deploys-to-commits.md`. Image **tags are not SHAs**: measured 0 of 4 936 refs, all semver; never parse a SHA out of a tag.
- **Read "Reading the event tables" in `docs/metrics.md` before any query.** `repo:refs_changed` is ref movement (~15 000 of 16 295 master events were release tooling), and `change_type` means something only on PR events. Never infer intent from an event-type name.
- **Lead time per PR, first commit to PROD** (owner), placed per `docs/dora-lead-time.md`; commit counts are never a basis. A closed period reads deploys up to its end only. Never quote the newest-commit-per-release shortcut: measured 26.7 h against a real 193.6 h.
- **`change_type` on Bitbucket events only.** Never denormalise onto pipeline / Argo rows; join on read.
- **Automation: config is the last resort.** Senders declare themselves (`reviewer_handle` / `actor_handle` + kind); `automation` entries only for accounts nobody reports.
- **CI events are source-tagged, not source-routed**: every CI posts to `POST /webhooks/pipeline` → `pipeline_events`, told apart by `source`. No per-CI tables or endpoints.
- **Noergler: finops + reviewer precision only**, never PR lifecycle. Rollups are cumulative and re-emitted on reopen: spend via `noergler_pr_rollups`, never SUM over `noergler_events`. Gap: a second decline after a reopen emits nothing. PR diff size comes from `pr_completed` (Bitbucket sends none).
- **Senders verify at startup via `GET /auth/ping`** (authenticated, returns the team): a wrong token fails fast. Never `/healthz` / `/readyz` (kit's, loopback only).
- **Database external, no Kubernetes here**: no manifests, Helm, Kustomize, cluster scripts.

## Repo conventions

- **No web framework, no ORM, no logging library.** `net/http` ServeMux, pgx raw SQL, `log/slog`, ship's kit only.
- **Error bodies stay `{"detail": …}`** (senders read it): never kit's `WriteError` / `Recover` (`{"error": …}`).
- Env vars `BACKEND_*` (2026-11); old `RIPTIDE_*` names refuse startup. Senders' `RIPTIDE_TOKEN` / `RIPTIDE_URL` are theirs: leave them.
- **Layering.** `internal/parse` is pure (`*Draft` or validation error; no HTTP / DB / config); `internal/api` does HTTP, auth, config-derived fields, persist. Never extract in a handler.
- Bitbucket parsing permissive (shapes vary), other sources strict.
- Authenticate before reading the body: a bad body behind a bad key is a 401, never a 422.
- Response bodies are structs, not maps: `encoding/json` sorts map keys.
- `api/openapi.yaml` is the contract, tested against the real mux: handler + spec change in one commit.
- Tests: real Postgres, never SQLite.
- Migration lock key `0x72697074` predates kit/migrate: never change it, old and new binaries must serialise.

## Logging & Splunk

- All logs via `setupLog`'s kit Splunk logger; nothing else writes stdout (one JSON object per line, Splunk auto-extracts).
- **Field names generic across sources** (`event_type`, `status`, `delivery_id`, `team`, `repo`, `commit_sha`); `webhook_source` disambiguates. Namespace only on a real clash of meaning.
- **Exactly one `msg=webhook_processed` per authenticated, parsed request**, with `delivery_id` even on ignored / skipped (triage key), new sources included.
- **Persist failure**: log `webhook_persist_failed`, answer 500, never swallow.
- Splunk `props.conf` is the platform team's; reference copy `docs/splunk-props.conf`.

## UI (`ui/`, embedded)

- **German and English, de-CH number and date formats in both** (user, 2026-11-15: "datumsformat ändert sich nicht, das bleibt immer CH"). Language switch kept identical to ../noergler's (user: "an beiden orten einheitlich"). Facts search matches both languages' words, so a shared `?q=` link works for every reader.
- **Stages always upper case on screen** (INTG, SYST, PROD), filter lines included, via `stage()` in `format.ts`; data, API and config keep Argo CD's case (user, 2026-11-16: "immer wenn wir im ui eine stage zeigen, ist sie gross").
- **Build numbers never across run kinds.** User: releases skip tests, feature builds fail more.
- **Judge a team against its previous period or its own agreements** (owner: thresholds in config), never DORA levels, survey distributions, other teams or outside benchmarks: DORA dropped its levels in 2025, survey numbers go stale (user: outdated "wollen wir auf keinen fall"). DORA terms as dora.dev names them now.
- Screenshots or numbers from a real import never into the repo or a PR.

## Out of v1

Push back unless the user is explicit:
- Change fail rate / deployment rework rate / failed deployment recovery time: no reliable incident source (schema has room for a rollback proxy)
- Backfill workers (ingestion is forward-only)
