# Repository Maintenance Runbook

Reusable checklist and command patterns for maintaining repositories in `/home/deon/dev/GitHub` and related GitHub accounts (`bigwalkdoe`, `arcvantiq`). Covers metadata hygiene, `AGENTS.md` alignment, and safe commit/push of pending local changes.

> **Principles:** standardize the baseline, specialize the edges. Inventory first, apply one by one, verify after each step, and report changed/unchanged/skipped/failed.

---

## 1. Scope & inventory

### 1.1 Local repositories

```Bash

# Git repos in workspace (top-level projects)
find /home/deon/dev/GitHub -maxdepth 2 -name ".git" -type d | sort

# Quick status for each
for r in /home/deon/dev/GitHub/*/.git; do
  repo="$(dirname "$r")"
  echo "=== $(basename "$repo") ==="
  git -C "$repo" status -sb
  echo
done

```text

### 1.2 Remote/GitHub inventory (including archived)

```Bash

# bigwalkdoe
gh repo list bigwalkdoe --limit 200 \
  --JSON name,isArchived,isFork,url,description,repositoryTopics,homepageUrl,defaultBranchRef

# arcvantiq
gh repo list arcvantiq --limit 200 \
  --JSON name,isArchived,isFork,url,description,repositoryTopics,homepageUrl,defaultBranchRef

```text

**Classify:** active vs archived, cloned locally vs remote-only, has upstream tracking, clean vs dirty, metadata complete vs missing.

---

## 2. Metadata hygiene (GitHub)

### 2.1 Definition of "missing/incomplete"


-   Description: empty or placeholder-only


-   Topics: `null`/empty or clearly insufficient for discovery


-   Homepage: empty when a canonical URL exists (optional criterion)

### 2.2 Inspect

```Bash

# Single repo (from its local clone)
cd /path/to/repo
gh repo view --JSON name,description,repositoryTopics,homepageUrl,isArchived,url

# Remote-only / by owner/name
gh repo view OWNER/REPO --JSON name,description,repositoryTopics,homepageUrl,isArchived,url

```text

### 2.3 Propose before applying (non-trivial)
Create a short proposal table per repo:


-   Current: description/topics/homepage


-   Proposed: description/topics/homepage


-   Rationale (README, package manifest, actual purpose)

**Description heuristic:** `[what it is] + [primary purpose/domain] + [key tech/context if helpful]`.
**Topics heuristic:** ~5–10 canonical tags mixing language/framework + domain + tooling/context (e.g. `typescript`, `fastapi`, `Docker`, `backup`, `cli`, `monorepo`).
**Archived repos:** metadata is still valuable for discovery/history; GitHub usually shows archived status separately.

### 2.4 Apply (one by one) and verify

```Bash
cd /path/to/repo   # or use OWNER/REPO with gh repo edit OWNER/REPO ...
gh repo edit \
  --description "Clear one-line description" \
  --add-topic topic1 --add-topic topic2 --add-topic topic3

# optionally: --homepage "<https://...">

# Verify
gh repo view --JSON description,repositoryTopics,homepageUrl,isArchived

```text

**Notes**


-   `gh repo edit` changes GitHub metadata (no local git commit/push).


-   Repos may be archived; metadata edits are often possible, but confirm per repo.


-   Prefer idempotent runs: avoid re-adding topics blindly if scripting; check current state first.

---

## 3. `AGENTS.md` alignment

**Template:** `/home/deon/Templates/AGENTS.md`

### 3.1 Inventory and compare

```Bash
TEMPLATE=/home/deon/Templates/AGENTS.md
for r in /home/deon/dev/GitHub/*/.git; do
  repo="$(dirname "$r")"; name="$(basename "$repo")"
  echo "=== $name ==="
  if [ -f "$repo/AGENTS.md" ]; then
    echo "present"
    cmp -s "$TEMPLATE" "$repo/AGENTS.md" && echo "matches" || echo "differs"
  else
    echo "missing"
  fi
done

```text

### 3.2 Apply rules


-   **Missing:** copy template.
  ```Bash
  cp /home/deon/Templates/AGENTS.md /path/to/repo/AGENTS.md
  ```


-   **Present, generic/minimal:** safe to replace or align with template (respect repo formatters/hooks).


-   **Present, custom/project-specific:** **merge carefully**, do not replace wholesale.


  -   Keep bespoke architecture, commands, boundaries, and gates authoritative.


  -   Add baseline guidance (understand-before-changing, minimal/focused changes, verify, safety/no secrets, concise communication, git hygiene) where missing.


  -   State precedence explicitly, e.g. *"Project-specific rules below take precedence where more specific."*


  -   De-duplicate and resolve conflicts.


-   **Formatter caveat:** repo prettier/lint-staged hooks may reformat markdown; **semantic alignment is acceptable** if byte-for-byte match is blocked by tooling (e.g. `modelink-press` contains the template content but differs in whitespace due to prettier). Treat as aligned when content matches intent and repo formatting is enforced.

### 3.3 Commit & push (if local file changed)

```Bash
cd /path/to/repo
git add AGENTS.md
git diff --cached --stat
git commit -m "Add agent instructions"

# or: git commit -m "Align AGENTS.md with template"

# or: git commit -m "Merge baseline agent template guidance into AGENTS.md"
git push

```text

---

## 4. Commit and push pending changes (local)

> Use when explicitly intended. Never blindly commit unknown work.

### 4.1 Preflight per repo

```Bash
cd /path/to/repo
git remote -v
git branch -vv
git status -sb
git diff --stat
git diff            # inspect modifications

# inspect untracked files before adding

```text

**Check for:** secrets/env files, generated artifacts, unrelated WIP, submodule pointer changes, missing upstream.

### 4.2 Stage intentionally, commit, push

```Bash
git add <specific-files>

# or git add -A   # only when all pending changes are understood and intended

git diff --cached --stat
git commit -m "<descriptive message: what and why>"
git push

# if no upstream: git push -u origin <branch>

```text

**Good practice**


-   One coherent change per commit/repo where practical.


-   Descriptive messages (e.g. `Add documentation, security policy, and test scripts; update README links`).


-   Let hooks/linters run; investigate failures instead of bypassing by default.


-   Verify: `git status -sb` clean and push succeeded.

### 4.3 Special cases


-   **No upstream configured:** confirm remote/branch, then `git push -u origin main` (or correct branch).


-   **Archived repos (remote-only):** cannot push commits normally unless unarchived; metadata may still be editable via `gh`.


-   **Submodules (e.g. integration repos):** inspect submodule status/diff separately; commit gitlink changes only when intentional. Push submodule commits **before** the parent pointer, or clones break.


-   **Dependabot/security alerts on push:** informational warnings from GitHub; pushes may still succeed—track separately.

### 4.4 Dependabot remediation (one repo at a time)

Inspect alerts first; fix root packages, not every symptom.

```Bash
gh api "repos/<owner>/<repo>/dependabot/alerts?state=open&per_page=100" \
  --jq '.[] | "\(.security_advisory.severity)\t\(.dependency.package.name)\t\(.dependency.manifest_path)\t\(.security_vulnerability.vulnerable_version_range)"'

```text

**Node/npm**

```Bash
cd <repo>
npm audit                  # local truth; must reach 0

# prefer targeted "overrides" in package.JSON over major bumps
rm -rf node_modules package-lock.JSON && npm install   # overrides often need a clean
npm run typecheck && npm run lint && npm test && npm run build

```text


-   Nested overrides sometimes stay `invalid:` until a full clean install.


-   Validate the risky override in its real consumer (e.g. run `build-storybook` when overriding `glob`, render an OG image when overriding `satori`).

**Python/uv**

```Bash
cd <service>               # one uv.lock per service
uv lock --upgrade-package certifi --upgrade-package urllib3 --upgrade-package <pkg>
uv sync --extra dev
uv run Python -m pytest -q
uv run ruff check .

```text


-   Use `uv run Python -m pytest` when the `pytest` console script picks up global site-packages.


-   Tests may need a secret env var (check `Settings.model_config["env_prefix"]`); e.g. `JWT_SECRET=…` (no prefix), `AGENT_JWT_SECRET=…`, `USAGE_JWT_SECRET=…` (prefixed).


-   Pre-existing failures (broken imports against a pinned git dependency) are not regressions—confirm the lock diff does not touch that dependency, then report.

**Moved-repo venv trap (this workspace)**
These repos were renamed `arcaden-labs/` → `arcvantiq/`. Venv console scripts keep absolute shebangs:

```Bash
head -1 <service>/.venv/bin/pytest   # stale? points at .../arcaden-labs/...

```text

When stale, `uv run pytest` silently falls back to the **global** pytest (different interpreter,
different site-packages) and results are meaningless. Always `uv run Python -m pytest`, or
rebuild with `rm -rf .venv && uv sync --extra dev`.

**Stale `modelink-core` git pin**
`modelink-core` is consumed as `git …?branch=main`, pinned to a commit in `uv.lock`. Code can
move ahead of the pin (`No module named modelink_core.context`, or
`cannot import name 'resolve_tenant_workspace'`). Fix by refreshing just that dependency:

```Bash
uv lock --upgrade-package modelink-core && uv sync --extra dev

```text

Check every service, not just the failing one—pins are per-service.

**Commit/push and verify closure**

```Bash
git add <manifests/locks> && git commit -m "chore(deps): …" && git push

# after submodule fixes, bump pointers in the parent and push parent last
gh api "repos/<owner>/<repo>/dependabot/alerts?state=open&per_page=100" --jq 'length'

```text

Alert closure can lag several minutes after the push; re-check before reporting.

---

## 5. Execution checklist (one-pass)



-   [ ] **Inventory** local repos and relevant GitHub repos (active + archived)


-   [ ] **Metadata:** identify missing/incomplete description/topics/homepage


-   [ ] **Metadata:** propose values for non-trivial cases (from README/manifests)


-   [ ] **Metadata:** apply one by one with `gh repo edit`, verify with `gh repo view`


-   [ ] **AGENTS.md:** check present/missing/differs vs `/home/deon/Templates/AGENTS.md`


-   [ ] **AGENTS.md:** add if missing; align if generic; merge carefully if custom


-   [ ] **AGENTS.md:** commit & push file changes per repo, verify clean


-   [ ] **Pending local changes:** inspect each dirty repo (status/diff/remote/upstream)


-   [ ] **Pending local changes:** confirm scope, stage intentionally, commit, push, verify


-   [ ] **Dependabot:** list open alerts per repo; fix root packages one repo at a time


-   [ ] **Dependabot:** validate (typecheck/lint/test/build or pytest/ruff) before committing


-   [ ] **Dependabot:** push submodules before parent pointers; confirm alerts reach 0


-   [ ] **Report** summary: changed / unchanged / skipped / failed (with reasons)

---

## 6. Script outline (optional automation aid)

Use as a starting point for a helper script (e.g. `Bash` + `gh` + `git`). Keep human review in the loop for descriptions and custom merges.

```Bash
#!/usr/bin/env Bash
set -euo pipefail

WORKSPACE="/home/deon/dev/GitHub"
TEMPLATE="/home/deon/Templates/AGENTS.md"

mapfile -t REPOS < <(find "$WORKSPACE" -maxdepth 2 -name .git -printf '%h\n' | sort)

echo "== Inventory =="
for repo in "${REPOS[@]}"; do
  name="$(basename "$repo")"
  echo "--- $name ---"
  git -C "$repo" status -sb | head -5
  if [ -f "$repo/AGENTS.md" ]; then
    cmp -s "$TEMPLATE" "$repo/AGENTS.md" && echo "AGENTS: matches" || echo "AGENTS: differs"
  else
    echo "AGENTS: missing"
  fi
  # Metadata snapshot (requires gh auth and remote mapping)
  # (cd "$repo" && gh repo view --JSON description,repositoryTopics,homepageUrl,isArchived) || true
  echo
done

# Extend with modes, for example:

#   --check            report only (default)

#   --apply-agents     copy template where missing (skip custom-differs unless --force-merge-manual)

#   --commit-push      commit/push specified repos after confirmation

# Always: print proposed actions, require explicit confirmation for writes, verify after each.

```text

**Automation guardrails**


-   Default to **report/dry-run**; require explicit flags/confirmation for writes.


-   Never overwrite files that differ in non-trivial/custom ways without a reviewed merge.


-   Never auto-commit all dirty repos without inspecting diffs (risk: secrets, WIP, unrelated changes).


-   Handle errors per-repo (permissions, archived, hooks, no upstream) and continue with a final failure summary.


-   Make operations idempotent where possible.

---

## 7. Reporting template

```text

## Repo maintenance report

### Metadata (GitHub)


-   Changed: <owner/repo> — <what changed>


-   Unchanged: <owner/repo> — <reason>


-   Skipped/Failed: <owner/repo> — <reason/error>

### AGENTS.md


-   Added: <repo>


-   Aligned/Merged: <repo> — <notes>


-   Skipped (custom): <repo> — <reason>

### Local commits/pushes


-   Pushed: <repo> (<old>..<new>, branch) — <commit message> — <files>


-   Skipped/Failed: <repo> — <reason/error>

### Notes


-   Verifications performed, warnings (e.g. Dependabot alerts), follow-ups needed

```text
