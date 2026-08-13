---
name: create-pr
description: Create or update GitHub PR titles and bodies for the fixmill Go CLI on Favot/fixmill using the gh CLI. Conventional-commit titles reference the GitHub issue number; the body uses a concise Summary / Details / Test plan / Issues template.
---

# Create PR

Create a new PR or update the existing one for this branch using the `gh` CLI.
Base branch: **`origin/master`**. This repo does not use `main` or `develop`.

## Flow

1. Gather context against `origin/master` (git log/diff, `gh pr view`).
2. Draft a conventional-commit title and a concise body; write the body to `./pr_body.md` in the repo root.
3. Create or update the PR:
   - **No open PR:** `gh pr create --base master --head "$(git branch --show-current)" --title "..." --body-file ./pr_body.md`
   - **Existing PR:** `gh pr edit <PR_NUMBER> --title "..." --body-file ./pr_body.md`
4. Delete `./pr_body.md` when done.
5. Return the PR URL.

## Gather context

Use git and `gh` to understand the work — do not paste diff output into the PR body.

- Commits: `git log --oneline origin/master..HEAD`
- Changes overview: `git diff --stat origin/master..HEAD`
- Diffs as needed: `git diff origin/master..HEAD`
- Current PR: `gh pr view --json number,title,body,url` or `gh pr list --head "$(git branch --show-current)"`

## Title

Conventional commit format. Issues are tracked on GitHub (`docs/agents/issue-tracker.md`), so reference the issue number whenever one exists.

- Tracked work: `{type}(#{issue}): {concise summary}` — e.g. `feat(#11): typed env config loading with committed .env.example`
- Untracked housekeeping: `{type}: {concise summary}` — e.g. `chore: strip code comments per AGENTS.md`

Types: `feat`, `fix`, `chore`, `docs`, `test`, `refactor`.

## Body

Keep it short. Write for reviewers and non-technical readers. Use this structure only:

```markdown
## Summary

<!-- 1–2 sentences in plain language: what changed and who benefits. No jargon, no file names. -->

## Details

<!-- Why we did this and how we solved the problem. Intent and approach only — do NOT repeat the git diff (no file lists, no function names, no line-by-line changes). -->

## Test plan

<!-- Short checklist of what was verified. -->

## Issues

<!-- Closes #NN — or "None" -->
```

**Writing rules**

- **Summary**: max two sentences; understandable without reading code.
- **Details**: explain the problem and the solution strategy; skip anything obvious from the diff.
- **Test plan**: only meaningful checks. For Go code, the verification bar is `go build ./...` + `go vet ./...` + `go test ./...` (see `AGENTS.md`). No simulator, no device — it's a CLI.
- **Issues**: link the GitHub issue with `Closes #NN` (or `Refs #NN` if it's not closing it). GitHub issues and PRs share one number space — `gh pr view <N>` to disambiguate if needed.
- Omit empty sections. Do not add extra headings.

## Apply via gh

1. Write the body to `./pr_body.md` in the repo root (avoids shell escaping issues).
2. Create or update:
   - **No open PR:** `gh pr create --base master --head "$(git branch --show-current)" --title "..." --body-file ./pr_body.md`
   - **Existing PR:** `gh pr edit <PR_NUMBER> --title "..." --body-file ./pr_body.md`
3. Delete `./pr_body.md` when done.

## Helpers

- Optional context collector: `scripts/collect_pr_context.sh origin/master`
- Optional create/update script: `scripts/create_pr.sh "<title>" ./pr_body.md`
