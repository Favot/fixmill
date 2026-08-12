# Go stack & library facts for v1

Resolves #3. Part of map #1. Versions verified against pkg.go.dev and official GitHub releases, August 2026.

## 1. River (`github.com/riverqueue/river`)

- **Latest:** **v0.43.0** (Aug 5, 2026) — <https://pkg.go.dev/github.com/riverqueue/river>, <https://github.com/riverqueue/river/releases>. Pre-1.0; pin to the exact tag.
- **Minimal producer + worker:** define an `Args` struct with `Kind()`, a `Worker[T]` embedding `river.WorkerDefaults[T]` with `Work(ctx, *Job[T]) error`, register via `river.AddWorker(workers, &MyWorker{})`, create the client with `river.NewClient(riverpgxv5.New(pool), &river.Config{Queues: ..., Workers: workers})`, start with `client.Start(ctx)`, insert via `client.Insert(ctx, args, nil)` or `client.InsertTx(ctx, tx, args, opts)`. Source: <https://github.com/riverqueue/river/blob/master/_autodocs/overview.md>
- **Migrations required:** yes — via the `river` CLI (`go run ./cmd/river migrate-up --database-url ... --line main`) or programmatically via `rivermigrate.NewMigrator(...).Migrate(ctx, &rivermigrate.MigrateOpts{Direction: rivermigrate.DirectionUp})`. Source: <https://github.com/riverqueue/river/blob/master/docs/development.md>
- **Retry/backoff knobs:** per-client `MaxAttempts` (default 25) and `JobTimeout` (default 1m); per-job `InsertOpts{MaxAttempts, ScheduledAt, Priority, Queue, Tags, UniqueOpts, Pending}`; per-worker `NextRetry(job) time.Time`. Exponential backoff built in via the `riverdriver.Default` policy. Source: <https://github.com/riverqueue/river/blob/master/_autodocs/configuration.md>
- **Smallest durable queue:** pgx pool + Workers registry + Client + a single `riverpgxv5` driver import. No separate broker process.

## 2. google/go-github + bradleyfalzon/ghinstallation/v2

- **go-github:** **v90.0.0** (Aug 4, 2026), module path `github.com/google/go-github/v90` — <https://github.com/google/go-github/releases>
- **ghinstallation/v2:** **v2.19.0** — <https://pkg.go.dev/github.com/bradleyfalzon/ghinstallation/v2>
- **GitHub App flow:**
  1. App JWT: `atr, _ := ghinstallation.NewAppsTransport(http.DefaultTransport, appID, pemBytes)` (10-min JWT per request).
  2. Installation token (recommended for repeated calls): `itr, _ := ghinstallation.NewKeyFromFile(http.DefaultTransport, appID, installationID, pemPath)` — calls `POST /app/installations/{id}/access_tokens`, caches and auto-refreshes ~1h tokens.
  3. Client: `client := github.NewClient(&http.Client{Transport: itr})`.
- **Endpoints used:**
  - Create: `client.Issues.Create(ctx, owner, repo, &github.CreateIssueRequest{Title, Body, Labels: []string{...}})` — labels set at create time, no separate call.
  - Search: `client.Search.Issues(ctx, "is:open is:issue <marker> repo:owner/repo", nil)`.
- **Minimum App permissions:** Repository **Metadata: read-only** (mandatory default) + **Issues: Read and write** (covers issues, labels, comments, milestones). Sources: <https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps>, <https://docs.github.com/en/rest/issues/issues>
- **Unverified:** exact permission row for `GET /search/issues` — logically covered by Issues:read on an installed repo; confirm empirically via the `X-Accepted-GitHub-Permissions` response header on first call.

## 3. go-chi/chi

- **Latest:** **v5.3.1** (Jul 5, 2026), module `github.com/go-chi/chi/v5` — <https://pkg.go.dev/github.com/go-chi/chi/v5>
- **Minimal receiver:** `r := chi.NewRouter(); r.Post("/sentry", handler); http.ListenAndServe(":8080", r)`; useful middleware: `middleware.RequestID`, `middleware.RealIP`, `middleware.Logger`, `middleware.Recoverer`, `middleware.Timeout(60*time.Second)`.
- **stdlib alternative:** Go 1.22+ `ServeMux` supports method-prefixed patterns and wildcards (`"POST /sentry"`, `r.PathValue("id")`) — sufficient for a single POST endpoint and removes a dependency. Chi stays worthwhile for composable middleware without rebuilding it.

## 4. Supporting tooling

- **cobra:** **v1.10.2** (Dec 2025) — <https://pkg.go.dev/github.com/spf13/cobra>
- **golangci-lint:** **v2.12.2** (May 2026, v2 line current) — <https://github.com/golangci/golangci-lint/releases>
- **goreleaser:** **v2.17.1** (Jul 2026) — <https://github.com/goreleaser/goreleaser/releases>
- **slog:** stdlib since Go 1.21 (`log/slog`) — do not vendor a third-party logger.
- **Go toolchain:** Go 1.26.x (≥ 1.22 for ServeMux patterns).

## 5. Not needed for v1

Confirmed safe to exclude (no sandboxed code execution, no container orchestration, no Telegram): **moby/moby client**, **docker/compose SDK**, **testcontainers-go**, **gotgbot**. A future v2 with sandboxed fixes can add `testcontainers-go` then.

## Spec-ready stack table

| Concern | Choice | Version |
|---|---|---|
| Job queue | `github.com/riverqueue/river` + `riverpgxv5` + `jackc/pgx/v5` | `v0.43.0` (pin exact) |
| HTTP router | `github.com/go-chi/chi/v5` | `v5.3.1` |
| GitHub API client | `github.com/google/go-github/v90` | `v90.0.0` |
| GitHub App auth | `github.com/bradleyfalzon/ghinstallation/v2` | `v2.19.0` |
| CLI framework | `github.com/spf13/cobra` | `v1.10.2` |
| Linter | `golangci-lint` | `v2.12.2` |
| Release tool | `goreleaser` | `v2.17.1` |
| Logging | stdlib `log/slog` | (Go ≥ 1.21) |
| Go toolchain | Go | `1.26.x` |
| GitHub App perms | `Metadata: read-only` + `Issues: Read & write` | — |
