# PRD — Sentry AutoFix Pipeline (working name TBD)

**Status:** Draft — to be moved to its own repository when work starts
**Author:** favot
**Date:** 2026-08-12
**Language:** Go (learning project + open-source portfolio piece)

---

## 1. Problem statement

Production errors reported by Sentry require manual triage: read the alert, find the
code, write a fix, test it, open a PR. Most of this loop is mechanical and well-suited
to automation with an LLM coding agent — but no open-source tool fills the gap between
"Sentry alert" and "tested pull request" (Sentry's own Seer autofix is closed-source and
gated behind a paid add-on).

## 2. Goals

- Automatically turn **new Sentry issues** (backend project only, v1) into **audited,
  human-approved, test-verified pull requests**.
- Keep a human checkpoint before any LLM spends tokens on a fix, and before any code
  reaches `main`.
- Run entirely self-hosted on a single small VPS (Hostinger: 2 vCPU / 8 GB / 100 GB NVMe).
- Be a credible open-source portfolio project in Go.

## 3. Non-goals (v1)

- Mobile app issues (Sentry project filter = backend only; architecture must keep the
  environment-provisioning step pluggable so mobile can be added later).
- Auto-merge, auto-resolve in Sentry (manual at first).
- Concurrent fix jobs (strictly sequential implementation queue).
- GitHub Projects board column automation beyond adding the issue to the board.
- Being a general AI-SRE platform (no Datadog/PagerDuty sources in v1).

## 4. High-level workflow

```
Sentry alert webhook
  → Stage 1: Ingest & dedup
  → Stage 2: Audit (LLM, read-only) → GitHub issue + Telegram notify
  → Stage 3: Human gate (GitHub label, up to 7 days)
  → Stage 4: Sandboxed fix (opencode in Docker, TDD, escalation policy)
  → Stage 5: Pull request → Telegram notify → human review/merge
  → Stage 6: Cleanup (worktree, branch, DB volumes, side effects)
```

### Stage 0 — Trigger

- Sentry **internal integration** (available on the free plan) with an **Issue Alert
  webhook** on a "new issue" rule, scoped to the backend Sentry project.
- The webhook payload (`Sentry-Hook-Resource: event_alert`) already contains the full
  event: stacktrace frames, tags, breadcrumbs, `issue_id` — no follow-up API call
  needed in the common case.
- Receiver must ACK within 1 second (enqueue, process async) and verify
  `Sentry-Hook-Signature` (HMAC-SHA256 over raw body).

### Stage 1 — Ingest & dedup

- Extract Sentry issue ID from payload.
- Search open GitHub issues for that Sentry ID (embedded in issue body + `sentry`
  label). If found: add a "still occurring (N events)" comment and stop.
- Three-layer dedup philosophy (borrowed from Seer/KafuOps/BlameBot): external-ID
  match → (later) similarity gate → live-run check.

### Stage 2 — Audit (cheap model first: MiniMax)

- Fetch extra context via Sentry REST API if needed (`GET /api/0/issues/{id}/`,
  `GET .../events/{event_id}/`, scope `event:read`).
- LLM audit (read-only analysis): probable root cause, affected files, reproduction
  hypothesis, **triage verdict**.
- Create GitHub issue containing: audit findings, Sentry issue URL, event summary.
  Labels:
  - `sentry` (source marker)
  - triage: `auto:fixable` | `auto:needs-human` | `auto:ignored`
  - `auto:awaiting-approval`
- Add issue to the GitHub Projects board (single "Ready"-style column for now).
- Telegram notification.

### Stage 3 — Human gate

- Pipeline polls the GitHub API (every few minutes) for the label `auto:approved`.
- Timeout: **7 days** without approval → comment on issue + Telegram ping + park the
  job (issue stays, pipeline stops tracking it).
- The audit stage runs continuously for new alerts; only the **implementation** stage
  is strictly sequential (one fix job at a time).

### Stage 4 — Sandboxed fix (opencode)

- Fresh git worktree, branch `auto/sentry-<shortId>`.
- opencode runs inside a **Docker sandbox**: no host secrets, no SSH keys, scoped
  GitHub App token only, `main` protected.
- **TDD when possible**: regression test reproducing the bug first (fail-before),
  then the fix, then the **full backend test suite + typecheck + lint** must be green.
- Test infrastructure: isolated TimescaleDB (pg17) compose stack per run — own compose
  project name, dynamic ports, dedicated volume. Reuses the pattern from the repo's
  `docker-compose.yml` but parametrized for parallel/isolated spawning.
- **Escalation policy:**
  - Attempts 1–2: MiniMax
  - Attempt 3: Kimi
  - Hard cap per attempt: ~30 min wall-clock (or token budget)
  - Still red → label `auto:needs-human`, comment with full attempt log, Telegram
    alert, stop.
- The Sentry payload is **untrusted data**: wrapped in delimiters in prompts, never
  interpreted as instructions (prompt-injection mitigation).

### Stage 5 — Pull request

- PR body: audit summary, Sentry issue URL, attempt log, `Fixes #<issue>`, manual
  test steps when relevant.
- Never auto-merges; human reviews and merges.
- Telegram notification on PR open.

### Stage 6 — Cleanup

- On issue close / PR merge: remove worktree, branch, test DB volumes, and any other
  side effects created by the run.
- Sentry issue resolution stays manual in v1 (auto "resolve in next release" is a
  later candidate).

## 5. Notifications (Telegram)

Notify at: audit complete (awaiting approval) · attempt failed (with reason) ·
escalated to Kimi · needs-human · PR opened.
(Telegram bot chosen over Signal for simplicity — plain Bot API, no signal-cli daemon.)

## 6. Technical stack (Go)

| Concern | Choice |
|---|---|
| HTTP / webhook receiver | `go-chi/chi` + stdlib `crypto/hmac` (Sentry signature) |
| Job queue / durability | **River** (Postgres-backed, pure Go). 7-day approval wait = self-rescheduling poll job |
| GitHub API | `google/go-github` + `bradleyfalzon/ghinstallation/v2` (GitHub App auth) |
| Telegram | `gotgbot` v2 (send-only) |
| Docker orchestration | `moby/moby` client + `docker/compose/v5` SDK (fallback: testcontainers-go with wait strategies) |
| Coding agent | `opencode serve` subprocess, driven over its HTTP API |
| Models | MiniMax first (audit + attempts 1–2), Kimi (attempt 3) — pluggable provider interface |
| Secrets | 1Password CLI service account (`op read`/inject) |
| Tooling | cobra · slog/charmbracelet-log · golangci-lint · goreleaser |
| Ingress | Caddy/nginx + TLS on the VPS (to be configured) |

Design principles borrowed from research (see §9):
- Pluggable **coding-agent interface** — don't hardcode opencode.
- Persist every state transition so any restart resumes cleanly (state machine is
  small and explicit, ~10 states).
- Redact secrets from payloads **before** any LLM call.
- Trajectory/attempt logging → feeds the PR body.

## 7. Security

- GitHub identity = dedicated **GitHub App** (issues write, PRs write, contents write,
  this repo only) — no personal PAT on the VPS.
- opencode sandbox: no host credentials, scoped token, protected `main`.
- Sentry webhook HMAC verification; minimal public exposure on the VPS (TLS,
  firewall — part of prep work).
- Secrets via 1Password CLI, never committed, never mounted into the agent sandbox.

## 8. Prep work (prerequisites)

In the `ibbou-server` repo:
1. Parametrize `docker-compose.yml` for isolated parallel stacks (compose project
   names, dynamic ports, per-run volumes) — needed so test DBs don't collide.

On the VPS:
2. TLS termination (Caddy/nginx), firewall, webhook endpoint exposure.
3. 1Password CLI service account setup.
4. GitHub App creation + installation.

## 9. References / inspiration

- **Sentry Seer** (closed source; patterns visible in `getsentry/sentry/src/sentry/seer/autofix/`):
  4-step state machine (ROOT_CAUSE → SOLUTION → CODE_CHANGES → OPEN_PR), fixability
  score gate, per-project eagerness tuning, live-run dedup.
- **OpenHands** (MIT, 84k⭐): Manager/View/prompt-template split; event-sourced,
  resumable state machine; workspace abstraction.
- **SWE-agent** (MIT, 20k⭐): minimal issue→fix loop; token-efficient tool design;
  trajectory logging.
- **OneUptime** (Apache-2.0): only full self-hosted ingest→triage→PR pipeline today.
- **KafuOps / BlameBot / sweny** (small AI-SRE projects): redaction-before-LLM,
  similarity dedup, confidence/blast-radius scoring.
- Sentry free-plan facts: internal integrations + issue-alert webhooks available on
  all plans; full event payload in the alert webhook; API polling discouraged (rate
  limits). Seer is a paid add-on — not an option on the free plan.

## 10. Open questions / deferred

- Project name (repo to be created when work starts).
- Runner orchestration was evaluated (Hermes Agent, LangGraph, Temporal, n8n) —
  decision: **plain Go service + River**, Temporal as the upgrade path if the
  sequential queue ever becomes insufficient.
- Sentry-side bookkeeping (assign/resolve via API) — deferred to post-v1.
- Mobile app support — deferred; keep provisioning/test-command pluggable per
  project type.
- GitHub Projects column automation — deferred.

## 11. Success criteria (v1)

- A new backend Sentry issue produces a deduplicated, audited GitHub issue within
  minutes, with zero manual steps.
- After human approval, a fix PR is produced with a green full test suite, or the
  pipeline escalates to human with a complete attempt log.
- No unbounded LLM spend: hard caps per attempt, max 3 attempts, human gate first.
- A VPS restart at any point loses no job state.
