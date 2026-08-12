# Sentry webhook & API facts for v1

Resolves #2. Part of map #1. All claims verified against official Sentry documentation (docs.sentry.io), August 2026.

## 1. Issue-alert webhook (`Sentry-Hook-Resource: event_alert`) payload shape

**Documented schema:** <https://docs.sentry.io/integrations/integration-platform/webhooks/issue-alerts/>

**Envelope (top-level):** `action` ("triggered"), `actor` (`{id, name, type}`), `installation.uuid`, and `data`.

**`data.event` — guaranteed fields in the documented payload:**

- **Identifiers:** `event_id` (32-char hex), `issue_id` (string), `project` (**integer ID only, not slug**), `key_id`
- **Stacktrace:** `exception.values[].stacktrace.frames[]` — each frame has `filename`, `abs_path`, `function`, `lineno`, `colno`, `in_app`, `context_line`, `pre_context`, `post_context`, `module`, `vars`, `data.orig_in_app`
- **Tags:** `tags` — array of `[key, value]` tuples (tuples, not objects)
- **Other:** `title`, `level`, `platform`, `culprit`, `logger`, `message`, `metadata`, `datetime`, `timestamp`, `received`, `fingerprint[]`, `hashes[]`, `contexts` (browser/os/etc.), `request` (headers, url, query, cookies), `sdk` (`name`, `version`, `integrations[]`, `packages[]`), `user`, `release`, `dist`, `type`

**Project slug location:** not in `event.project` (integer). Use the path embedded in `event.url` (`/api/0/projects/{org_slug}/{project_slug}/events/{event_id}/`) and `event.web_url` (`/organizations/{org_slug}/issues/{issue_id}/events/{event_id}/`).

**Breadcrumbs: NOT included** in the documented `event_alert` payload. The only "Breadcrumbs" string is inside `sdk.integrations[]` (enabled SDK integrations, not breadcrumb data). **A follow-up REST call is required if the audit needs breadcrumbs** — they live under `entries[].type=="breadcrumbs"` in the REST event response.

**Other variants:** as of a recent doc update (getsentry/sentry-docs#18382), the `event_alert.triggered` payload also fires for cron monitors, uptime monitors, and metric issues, each with a distinct `occurrence` shape. Spec should branch on `event.type` / `occurrence.type`.

**Follow-up REST call in the common case:** only needed for breadcrumbs. All other typical audit fields (title, tags, frames, request, user, contexts, sdk) are in the webhook.

## 2. `Sentry-Hook-Signature` verification

**Source:** <https://docs.sentry.io/integrations/integration-platform/webhooks/#sentry-hook-signature>

- **Algorithm:** HMAC-SHA256, hex digest.
- **Secret:** the integration's **Client Secret** (Settings → Developer Settings → integration details page).
- **Signed payload:** the **raw JSON-stringified request body**. Use the bytes as received; do not re-serialize parsed JSON.
- **Header format:** `Sentry-Hook-Signature: <hex>` (no prefix, no `sha256=`).
- **Companion headers:** `Content-Type: application/json`, `Request-ID: <uuid>`, `Sentry-Hook-Resource` (one of `installation | event_alert | issue | metric_alert | error | comment | seer | preprod_artifact`), `Sentry-Hook-Timestamp` (Unix timestamp; doc specifies no clock-skew tolerance — verify presence, don't enforce a tight window without a policy).

Official Node.js reference snippet:

```javascript
const crypto = require("crypto");
function verifySignature(request, secret = "") {
  const hmac = crypto.createHmac("sha256", secret);
  hmac.update(JSON.stringify(request.body), "utf8");
  const digest = hmac.digest("hex");
  return digest === request.headers["sentry-hook-signature"];
}
```

**Caveat:** the docs example `JSON.stringify`s an already-parsed body, which only matches the raw bytes on a byte-identical round-trip. The robust Go pattern: read `r.Body` once, verify against the raw bytes, then unmarshal. No primary-source statement on the canonical byte representation was found.

## 3. Internal integration + issue alert on the free plan

**Sources:** <https://docs.sentry.io/integrations/integration-platform/> and <https://docs.sentry.io/integrations/integration-platform/internal-integration/>

**Steps:**

1. Settings → Developer Settings → Create New Integration → **Internal**.
2. Fill in name, author, webhook URL.
3. Under **Permissions**, grant **Issue & Event: Read** (plus `project:read` if the audit REST path needs it).
4. Toggle **"Alert Rule Action"** to expose the integration as an alert action.
5. Optionally add UI Components for `settings` (reappear in `data.issue_alert.settings[]` on every trigger).
6. Tokens are **auto-generated, org-scoped, non-expiring**, max **20 per integration**. Client Secret shown on the integration's detail page.

**Plan availability:**

- Sentry's help article on sending events to non-native integrations (<https://www.sentry.help/en/articles/13964052>) applies to **all billing plans** — internal integrations + alert-action webhooks work on the free Developer plan.
- Sentry's `integration-platform-example` repo marks `event_alert.triggered` as ungated, while `metric_alert.critical/warning/resolved` requires Team plan and `error.created` per-event forwarding requires Business.

## 4. REST extras — endpoints, scopes, rate limits, pagination

**Authentication:** `Authorization: Bearer <token>` (internal integration's auto-generated token). Source: <https://docs.sentry.io/api/auth/>

| Endpoint | Purpose | Required scope(s) |
|---|---|---|
| `GET /api/0/issues/{issue_id}/` | Issue details (id, shortId, project.slug, title, status) | `event:read` or `event:admin` |
| `GET /api/0/organizations/{org}/issues/{issue_id}/events/` | List an issue's events | `event:admin \| event:read \| event:write` |
| `GET /api/0/organizations/{org}/issues/{issue_id}/events/{event_id}/` | One event incl. breadcrumbs, full stacktrace | `event:admin \| event:read \| event:write` |
| `GET /api/0/organizations/{org}/issues/{issue_id}/events/latest\|oldest\|recommended/` | Convenience aliases | same as above |
| `GET /api/0/projects/{org}/{project}/events/{event_id}/` | Event by project slug | `project:admin \| project:read \| project:write` |

Per-event pages disagree on project- vs event-scoped permissions; the reliable pattern is to grant both `event:read` and `project:read` (<https://docs.sentry.io/api/permissions/>).

**Pagination** (<https://docs.sentry.io/api/pagination/>): cursor-based via RFC 5988 `Link` header; `?cursor=<id>:<row_offset>:<is_prev>`; max `per_page` = 100 (also default); check `results="true|false"` on `rel="next"`, not mere cursor presence (cursors are returned on both sides even when empty).

**Rate limits** (<https://docs.sentry.io/api/ratelimits/>): per-endpoint request/window budgets plus a concurrent-request limiter; keyed on caller identity (rotating tokens doesn't bypass); headers `X-Sentry-Rate-Limit-{Limit,Remaining,Reset}` and `-Concurrent{Limit,Remaining}`; docs explicitly recommend webhooks over polling. Numeric thresholds are not published — design for backoff on 429.

## 5. Verification of PRD claims

| Claim | Verdict | Source |
|---|---|---|
| "Webhook receiver must ACK within 1 second" | **VERIFIED** — "Webhooks should respond within 1 second. Otherwise, the response is considered a timeout." | webhooks doc |
| "Full event payload included in the alert webhook" | **PARTIAL** — tags, frames, contexts, request, user, sdk are present; **breadcrumbs are not**; payload varies by issue type | issue-alerts webhook doc |
| "API polling discouraged due to rate limits" | **VERIFIED** — docs recommend webhooks over polling | rate limits doc |

## Spec-ready facts

**Headers** — every request carries `Content-Type: application/json`, `Request-ID`, `Sentry-Hook-Resource`, `Sentry-Hook-Timestamp`, `Sentry-Hook-Signature`. ACK deadline: **< 1 second** or Sentry treats it as a timeout.

**Signature** — `Sentry-Hook-Signature = hex(HMAC_SHA256(client_secret, raw_request_body))`. Sign raw bytes; do not re-serialize.

**`event_alert` payload (`data.event.*`)** — `event_id`, `issue_id`, `project` (int), `title`, `level`, `platform`, `culprit`, `datetime`, `timestamp`, `type`; `exception.values[].stacktrace.frames[]`; `tags` as `[key, value]` tuples; `contexts`, `request`, `sdk`, `user`, `release`, `fingerprint`, `hashes`, `metadata`. Extract org/project slugs from `event.url` / `event.web_url`. **Breadcrumbs require a REST follow-up.**

**Integration setup** — Settings → Developer Settings → Internal integration; auto-generated non-expiring tokens (max 20); enable "Alert Rule Action"; grant `event:read`, `project:read`, `org:read`; available on **all plans including free**.

**REST enrichment** — `GET /api/0/issues/{issue_id}/` (issue summary, project slug); `GET /api/0/organizations/{org}/issues/{issue_id}/events/{event_id}/` (full event incl. breadcrumbs; accepts `latest|oldest|recommended`). Bearer auth, `event:read`.

**Pagination** — cursor via `Link` header, max `per_page` 100, check `results="true|false"`.

**Rate limits** — per-endpoint + concurrent, identity-keyed, thresholds unpublished; back off on 429.
