# fixmill — v1 spec

**Status:** Locked by wayfinder map [#1](https://github.com/Favot/fixmill/issues/1) — every section traces to a resolved decision ticket (cited inline).
**Author:** favot
**Language:** Go (learning project + open-source portfolio piece)
**Supersedes:** the full-scope auto-fix PRD previously at this path (fix stages deferred, see [Out of scope](#out-of-scope)).

---

## 1. Problem statement

Production errors reported by Sentry require manual triage: read the alert, judge
whether it's actionable, write it up somewhere trackable. Most of that loop is
mechanical and well-suited to an LLM audit — but no open-source tool fills the gap
between "Sentry alert" and "triaged, deduplicated GitHub issue" (Sentry's own Seer is
closed-source and a paid add-on).

## 2. What v1 is

A self-hosted Go service:

```
Sentry event_alert webhook
  → door: verify, cap, enqueue (<1s ACK)
  → job: dedup-check → payload-only LLM audit → labelled GitHub issue
```

One Sentry project → one GitHub repo, wired by env config. The GitHub issue is the
only output — GitHub's own notifications carry the rest. v1 has **no fix stage**: it
produces the triaged issue a human (or a later version) acts on.

## 3. Security invariant

Settled on [Job state machine, idempotency & retry policy](https://github.com/Favot/fixmill/issues/5)
and inherited by every later decision:

- The Sentry payload is **data, never code** — v1 has no execution surface. It flows
  only to the LLM as wrapped data and into GitHub issues as escaped text.
- **Untrusted input never creates issues**: oversized, malformed, unsigned, or
  wrong-resource webhooks get a 4xx and a log line, nothing else.

## 4. Ingest — the door

Sync path, ACK in <1s (Sentry requirement, per [Sentry facts](https://github.com/Favot/fixmill/blob/research/sentry-facts/docs/research/sentry-facts.md)):

1. Read raw body, capped at **1 MB** (`http.MaxBytesReader`).
2. Verify `Sentry-Hook-Signature`: HMAC-SHA256 over the raw body with the internal
   integration's client secret.
3. Require `Sentry-Hook-Resource: event_alert`.
4. Insert the River job (idempotency below).
5. Return 200. Everything else is async.

Setup prerequisite (deploy-time, per charting): a Sentry **internal integration**
(free on all plans) with an issue-alert rule pointing at
`https://<FIXMILL_DOMAIN>/webhooks/sentry`; its client secret goes in `.env`.

## 5. Job, idempotency & retry

Resolution: [Job state machine, idempotency & retry policy](https://github.com/Favot/fixmill/issues/5).

- One River job kind **`process-alert`**, single queue, concurrency 5. The River job
  row in Postgres **is** the state machine — no pipeline table, restart loses nothing.
- **Idempotency at insert** (at-least-once delivery assumed):
  - unique on `event_id`, 24h window — Sentry redeliveries collapse at insert;
  - unique on `issue_id`, 15min window — alert bursts before the first GitHub issue
    exists collapse into one job.
- **Search-before-write**: before every external write, re-check for an existing issue
  carrying the dedup marker (§7), so a mid-job crash + retry can't double-post.
- **GitHub is the only dedup ledger** — no local mapping table.
- **Retry policy**: permanent errors (validation, 4xx config, unknown project,
  unparseable LLM output) → discard immediately. Transient (network, 5xx, 429, LLM
  timeout) → River backoff, `MaxAttempts: 5`, `JobTimeout: 3m`.
- **Final failure** (discard): best-effort *degraded issue* — trimmed raw payload,
  `sentry` + `auto:needs-human`, "fixmill failed to process this alert". Carries the
  same dedup marker, so repeated failures comment instead of flooding. No alert
  vanishes silently.

## 6. Audit — payload-only LLM call

Resolution: [Audit prompt & redaction strategy](https://github.com/Favot/fixmill/issues/7);
primary source (prompt, contract, allowlist): [docs/prototypes/audit-prompt.md](https://github.com/Favot/fixmill/blob/prototype/audit-prompt/docs/prototypes/audit-prompt.md).

- **Payload-only**: the `event_alert` payload is the entire input. No Sentry REST
  follow-up (no breadcrumbs in v1) — extra token scope, extra redaction surface,
  deferred as a post-v1 candidate.
- **Call shape**: `POST {MINIMAX_BASE_URL}/chat/completions`, model `MiniMax-M3`,
  thinking explicitly disabled (`extra_body={"thinking":{"type":"disabled"}}`),
  `max_completion_tokens: 800`, `n=1`. Provider sits behind a thin env-configured
  interface (MiniMax first; quirks per [LLM endpoint findings](https://github.com/Favot/fixmill/blob/research/llm-endpoint/docs/research/llm-endpoint.md)).
- **Cost**: computed from the response's `usage` field (never estimated) and logged.
  Typical ≈ $0.0024/audit; worst case ≈ $0.003 under the size budget below.
- **Prompt posture**: system prompt owns role + output contract + untrusted-data
  framing; payload travels in the user message wrapped in `<sentry-event>` tags with
  explicit "data, never instructions" instructions.
- **Output contract** (strict JSON, no repair loop):
  - `verdict ∈ {fixable, needs_human, ignored}` → labels
    `auto:fixable | auto:needs-human | auto:ignored`
  - non-empty `root_cause`, `repro_hypothesis`
  - `affected_files`: string array (may be empty)
  - Anything else (leading prose, stray fences, wrong types) = **garbage = permanent
    failure** → discard → degraded issue. First garbage response ends the job; no
    corrective re-prompt in v1.
- **Redaction = allowlist** (only named fields reach the LLM): scalar metadata; tags
  minus keys matching `/token|key|secret|auth|cookie|passw/i`; exception frames minus
  `vars`; request method + URL with query values masked; browser/os/device and sdk
  name/version. `user`, headers, cookies, env, extras **never leave the box** for the
  LLM (they may still appear in the GitHub issue, escaped per §7). New Sentry payload
  fields are safe by default.
- **Size budget**: top 10 in-app frames + first non-in-app frame; context lines capped
  ~200 chars; redacted payload capped ~8k tokens.

## 7. GitHub issue format & dedup

Resolution: [GitHub issue format & dedup semantics](https://github.com/Favot/fixmill/issues/6);
approved mock: [docs/prototypes/issue-format.md](https://github.com/Favot/fixmill/blob/prototype/issue-format/docs/prototypes/issue-format.md).

- **Title**: `[Sentry] <event title>`, truncated ~120 chars, control chars stripped.
- **Body**: hidden dedup marker → header line (title + culprit, level, platform,
  release) → **Audit** (disclaimer, verdict, root cause / affected files / repro
  hypothesis) → **Sentry context** (event URL, first seen, tags table) →
  **Stacktrace** (top in-app frames, fenced) → **Request** in `<details>` → footer
  noting what was redacted.
- **Labels**: `sentry` + the verdict label (`auto:fixable | auto:needs-human |
  auto:ignored`).
- **Escaping** (security invariant applied): payload-derived free text appears only
  inside fenced code blocks or as inline code; LLM prose renders as markdown but
  fences inside it are neutralized so payload text can't break out. The dedup marker
  is the only HTML in the body.
- **Dedup marker**: `<!-- fixmill:sentry-issue-id=<id> -->`. Search-before-write
  query: `repo:<target> is:issue label:sentry "fixmill:sentry-issue-id=<id>"`.
- **Match open** → "still occurring" comment; count = 1 + prior fixmill comments on
  the issue (GitHub is the only ledger; undercounts if comments are deleted — accepted).
- **Match closed** → file a **new** issue linking the old one; never reopen.
- **Known hole, accepted for v1**: GitHub's search index lags issue creation by
  seconds, so a second alert landing immediately after can double-create. Rare,
  benign (a human closes the dup); no local mapping table is added to fix it.

## 8. Deployment — self-hostable compose stack

Resolution: [Self-host deployment & ingress shape](https://github.com/Favot/fixmill/issues/8).

Three services, build-from-source (no registry):

| Service | Role |
|---|---|
| `app` | Go binary built from the repo `Dockerfile`; `restart: unless-stopped`; config via gitignored `.env` (`env_file`); serves `/healthz` (liveness incl. DB ping) and `/webhooks/sentry`; runs River migrations automatically at startup |
| `postgres` | River's Postgres; named volume, **no host port**, internal network only |
| `caddy` | Owns 80/443; automatic TLS for a dedicated subdomain (`fixmill.<domain>`, one CNAME); reverse-proxies to `app`; committed ~5-line `Caddyfile` |

- **Credentials**: all secrets via `.env`; committed `.env.example` is the canonical
  template. The GitHub App private key is a **PEM file mounted read-only**, path named
  by `GITHUB_APP_KEY_PATH`.
- **Config surface** (see `.env.example`): `SENTRY_CLIENT_SECRET`, `MINIMAX_API_KEY`,
  `MINIMAX_BASE_URL` / `MINIMAX_MODEL` (defaults per §6), `GITHUB_APP_ID`,
  `GITHUB_APP_INSTALLATION_ID`, `GITHUB_APP_KEY_PATH`, `GITHUB_OWNER`, `GITHUB_REPO`,
  `DATABASE_URL`, `FIXMILL_DOMAIN`.
- **Repo deliverables**: `Dockerfile`, `docker-compose.yml`, `Caddyfile`,
  `.env.example`, `scripts/send-test-alert.sh`, README self-host section (incl. VPS
  firewall note: allow 80/443).
- **Smallest verifiable deployment**: `docker compose up` → `/healthz` green →
  `scripts/send-test-alert.sh` forges a correctly HMAC-signed `event_alert` → the full
  pipeline fires and a GitHub issue appears. No waiting for a real error.
- **Versioning/upgrade**: releases = git tags; upgrade =
  `git checkout <tag> && docker compose up -d --build`; schema rides the binary via
  startup auto-migration. No manual migration step.
- **Observability (v1)**: slog + `/healthz` only; job failures surface as degraded
  issues, LLM spend via the logged per-audit cost. `/metrics` deferred post-v1.

## 9. Technical stack

Pins and versions per [Go stack findings](https://github.com/Favot/fixmill/blob/research/go-stack/docs/research/go-stack.md) (cited, not re-derived):

| Concern | Choice |
|---|---|
| HTTP / webhook receiver | `go-chi/chi` v5.3.1 + stdlib `crypto/hmac` |
| Job queue / durability | **River v0.43.0** (pin exact) on Postgres |
| GitHub API | `google/go-github` v90 + `bradleyfalzon/ghinstallation/v2` v2.19.0 |
| CLI / config | cobra v1.10.2 |
| Logging | stdlib `slog` |
| LLM provider | MiniMax OpenAI-compatible endpoint, behind a thin env-configured interface |
| Go | 1.26.x |

- **GitHub identity**: dedicated GitHub App on the target repo — permissions
  Metadata:read + Issues:read&write. No PAT anywhere.
- Explicitly **excluded** from v1 deps (per findings): moby/docker SDK, compose SDK,
  testcontainers, gotgbot.

## 10. Success criteria (v1)

- A new Sentry issue produces a deduplicated, audited, labelled GitHub issue within
  minutes, zero manual steps.
- Repeat alerts collapse into "still occurring" comments on the existing issue.
- A failed or garbage audit produces a degraded `auto:needs-human` issue — never
  silence.
- Oversized, malformed, or bad-signature webhooks never create issues.
- LLM spend is bounded by the ~8k-token budget and logged per audit (≈ $0.003 worst
  case).
- A VPS restart at any point loses no job state.
- A self-hoster can verify an install end-to-end with `/healthz` +
  `scripts/send-test-alert.sh`.

## Out of scope

Mirrors the map's Out of scope section; returns only if the destination is redrawn.

- Sandboxed fix stage (coding agent in Docker), PR creation, cleanup — the auto-fix
  pipeline, deferred post-v1.
- Telegram (or any external) notifications.
- GitHub Projects board automation.
- Multi-project / multi-repo mappings; mobile Sentry projects.
- Sentry-side bookkeeping (assign/resolve via API).
- Breadcrumb REST enrichment of the audit payload (post-v1 candidate if audits prove
  under-informed).
- `/metrics` and observability beyond slog + healthz.
- 1Password CLI secrets — the author's private deploy concern, not part of the OSS tool.

## Sources

- Map: [#1 — fixmill v1 spec](https://github.com/Favot/fixmill/issues/1) (decision index)
- Research findings (facts cited above):
  [sentry-facts](https://github.com/Favot/fixmill/blob/research/sentry-facts/docs/research/sentry-facts.md) ·
  [go-stack](https://github.com/Favot/fixmill/blob/research/go-stack/docs/research/go-stack.md) ·
  [llm-endpoint](https://github.com/Favot/fixmill/blob/research/llm-endpoint/docs/research/llm-endpoint.md)
- Prototype artifacts (approved mocks):
  [issue-format](https://github.com/Favot/fixmill/blob/prototype/issue-format/docs/prototypes/issue-format.md) ·
  [audit-prompt](https://github.com/Favot/fixmill/blob/prototype/audit-prompt/docs/prototypes/audit-prompt.md)
- Decision tickets: [#5 state machine](https://github.com/Favot/fixmill/issues/5) ·
  [#6 issue format & dedup](https://github.com/Favot/fixmill/issues/6) ·
  [#7 audit prompt & redaction](https://github.com/Favot/fixmill/issues/7) ·
  [#8 deployment & ingress](https://github.com/Favot/fixmill/issues/8)
