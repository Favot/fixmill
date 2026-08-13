# fixmill

**Never commit or push without explicit user confirmation.** Always show the diff and ask first.

Early-stage Go CLI (cobra, Go 1.26). v1 goal: Sentry `event_alert` webhook → River/Postgres job → payload-only LLM audit → deduplicated GitHub issue. Currently only the cobra skeleton exists.

## Commands

- Build: `go build ./...`
- Test: `go test ./...` — single test: `go test ./cmd/fixmill -run TestName`
- No lint config, CI, or codegen yet. `go vet` + `go test` is the verification bar.

## Spec is the source of truth

The v1 spec is **locked**: `docs/spec/prd-sentry-autofix-pipeline.md`. Every section traces to a resolved GitHub decision ticket (linked inline in the spec). Before implementing anything, check the spec — architecture decisions (River job as state machine, GitHub-as-dedup-ledger, redaction allowlist, no fix stage in v1) are settled there, not in code.

## Code conventions

- Entry point: `cmd/fixmill/main.go`. Subcommands are attached in `cmd/fixmill/root.go` via `NewRootCmd()`.
- Test seam: tests call `NewRootCmd()` for a fresh `*cobra.Command` with `SetOut`/`SetErr` buffers — no shared globals, no `os.Args` poking. Keep wiring in sibling files of package `main` so each piece stays testable.
- Keep code comments to the bare minimum. Rationale and design context belong in the commit message or PR description, not in the code. Only comment what the code genuinely can't say itself.
- `.env` holds the Sentry client secret and LLM endpoint config (gitignored).

## Agent skills

### Issue tracker

Issues are tracked as GitHub issues on `Favot/fixmill`, via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Default vocabulary: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context layout: `CONTEXT.md` and `docs/adr/` at the repo root **when they exist** (they don't yet — created lazily by the domain-modeling skill; don't flag their absence). See `docs/agents/domain.md`.

### Installed skills

`.agents/skills/` is populated from `mattpocock/skills` and pinned by `skills-lock.json`. Treat them as read-only dependencies; don't edit them in place.
