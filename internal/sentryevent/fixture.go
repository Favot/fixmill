package sentryevent

// FullPayloadJSON is a faithful mirror of the mocked event in
// docs/prototypes/issue-format.md and matches the documented event_alert
// shape from research/sentry-facts.md §1. It includes fields the spec
// says must NEVER reach the LLM (user, headers, cookies, frame vars) so
// the audit package's redaction tests can assert they stay on the webhook
// side.
const FullPayloadJSON = `{
  "action": "triggered",
  "installation": {"uuid": "a4d7e8f0-1b2c-3d4e-5f6a-7b8c9d0e1f2a"},
  "actor": {"type": "user", "id": 42, "name": "[email protected]"},
  "data": {
    "event": {
      "event_id": "9f2e1a3b4c5d6e7f8091a2b3c4d5e6f7",
      "issue_id": "4512345678",
      "project": 17,
      "title": "TypeError: Cannot read properties of undefined (reading 'plan')",
      "level": "error",
      "platform": "javascript",
      "culprit": "CheckoutForm(billing/checkout)",
      "logger": "frontend",
      "datetime": "2026-08-13T09:41:22Z",
      "timestamp": 1691916082.0,
      "received": 1691916083.5,
      "type": "error",
      "release": "web@1.4.2",
      "dist": "abc123",
      "fingerprint": ["{{ default }}", "checkout", "typeerror"],
      "hashes": ["deadbeefcafebabe"],
      "tags": [
        ["environment", "production"],
        ["browser", "Chrome 128"],
        ["api_key", "sk_live_SECRET_MUST_NOT_LEAK"],
        ["auth_token", "SECRET_MUST_NOT_LEAK"],
        ["url", "https://app.acme.com/checkout"]
      ],
      "metadata": {"type": "TypeError", "value": "Cannot read properties of undefined (reading 'plan')"},
      "contexts": {
        "browser": {"name": "Chrome", "version": "128"},
        "os": {"name": "macOS", "version": "14.5"},
        "device": {"family": "Mac", "model": "MacBook Pro"},
        "trace": {"trace_id": "abc", "span_id": "def"}
      },
      "sdk": {"name": "sentry.javascript.browser", "version": "8.0.0", "integrations": ["Breadcrumbs"], "packages": [{"name": "npm:@sentry/browser", "version": "8.0.0"}]},
      "request": {
        "method": "POST",
        "url": "https://app.acme.com/api/checkout?token=SECRET_MUST_NOT_LEAK&plan=pro",
        "query": [["token", "SECRET_MUST_NOT_LEAK"], ["plan", "pro"]],
        "headers": [
          ["Cookie", "session=SECRET_MUST_NOT_LEAK"],
          ["Authorization", "Bearer SECRET_MUST_NOT_LEAK"],
          ["Content-Type", "application/json"]
        ],
        "cookies": {"session": "SECRET_MUST_NOT_LEAK"},
        "env": {"SERVER_NAME": "api-1"}
      },
      "user": {
        "id": "u_123",
        "email": "[email protected]",
        "ip_address": "203.0.113.42",
        "username": "alice"
      },
      "exception": {
        "values": [
          {
            "type": "TypeError",
            "value": "Cannot read properties of undefined (reading 'plan')",
            "module": "billing.checkout",
            "thread_id": 1,
            "stacktrace": {
              "frames": [
                {"function": "handleSubmit", "filename": "billing/checkout.tsx", "lineno": 142, "colno": 17, "in_app": true, "context_line": "  const plan = user.subscription.plan", "pre_context": ["if (user) {"], "post_context": ["submit(plan)"], "module": "billing/checkout", "vars": {"user": {"id": "u_123", "plan_id": "pro_PRIVATE"}}, "abs_path": "/srv/app/billing/checkout.tsx", "data": {"orig_in_app": true}},
                {"function": "createSubscription", "filename": "billing/api.ts", "lineno": 58, "colno": 5, "in_app": true, "context_line": "  return post('/subscriptions', payload)", "module": "billing/api", "abs_path": "/srv/app/billing/api.ts"},
                {"function": "fetch", "filename": "node:internal/deps/undici/undici.js", "lineno": 12345, "colno": 7, "in_app": false, "module": "undici"}
              ]
            }
          }
        ]
      }
    }
  }
}`