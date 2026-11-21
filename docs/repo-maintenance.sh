#!/usr/bin/env bash
set -euo pipefail

# repo-maintenance.sh - inventory/check helper for workspace repositories
# Default mode is read-only reporting. See --help.

WORKSPACE="${WORKSPACE:-/home/deon/dev/github}"
TEMPLATE="${TEMPLATE:-/home/deon/Templates/AGENTS.md}"
OWNERS_DEFAULT=(bigwalkdoe arcvantiq)
MAXDEPTH="${MAXDEPTH:-2}"

MODE="check"          # check | gh-metadata
SHOW_GH=0
OWNERS=()
VERBOSE=0

usage() {
  cat <<'EOF'
Usage: repo-maintenance.sh [options]

Read-only helper for repository maintenance inventory and checks.

Options:
  --check               Local inventory + git status + AGENTS.md check (default)
  --gh-metadata         Also show GitHub metadata for each local repo (via gh repo view)
  --owners LIST         Comma-separated GitHub owners to summarize (default: bigwalkdoe,arcvantiq)
  --workspace PATH      Workspace root (default: /home/deon/dev/github)
  --template PATH       AGENTS template path (default: /home/deon/Templates/AGENTS.md)
  --maxdepth N          Repo discovery depth for .git (default: 2)
  -v, --verbose         More detail
  -h, --help            Show help

Notes:
  - This script is intentionally read-only (no edits, commits, pushes, or gh repo edits).
  - Use it to inventory, then apply changes one by one and verify (see docs/repo-maintenance-runbook.md).

Examples:
  ./docs/repo-maintenance.sh --check
  ./docs/repo-maintenance.sh --check --gh-metadata
  WORKSPACE=/home/deon/dev/github ./docs/repo-maintenance.sh
EOF
}

log() { printf '%s\n' "$*"; }
vlog() { if [[ "$VERBOSE" -eq 1 ]]; then printf '%s\n' "$*" >&2; fi }

have_cmd() { command -v "$1" >/dev/null 2>&1; }

while [[ $# -gt 0 ]]; do
  case "$1" in
    --check) MODE="check"; shift ;;
    --gh-metadata) SHOW_GH=1; shift ;;
    --owners)
      IFS=',' read -r -a OWNERS <<< "${2:-}"
      shift 2
      ;;
    --workspace) WORKSPACE="${2:-}"; shift 2 ;;
    --template) TEMPLATE="${2:-}"; shift 2 ;;
    --maxdepth) MAXDEPTH="${2:-}"; shift 2 ;;
    -v|--verbose) VERBOSE=1; shift ;;
    -h|--help) usage; exit 0 ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

if [[ ${#OWNERS[@]} -eq 0 ]]; then
  OWNERS=("${OWNERS_DEFAULT[@]}")
fi

if [[ ! -d "$WORKSPACE" ]]; then
  echo "Workspace not found: $WORKSPACE" >&2
  exit 1
fi

if [[ ! -f "$TEMPLATE" ]]; then
  echo "Template not found: $TEMPLATE" >&2
fi

mapfile -t REPOS < <(find "$WORKSPACE" -maxdepth "$MAXDEPTH" -name .git -printf '%h\n' 2>/dev/null | sort)

log "== Repo maintenance report (read-only) =="
log "Workspace: $WORKSPACE"
log "Template:  $TEMPLATE"
log "Repos found: ${#REPOS[@]}"
log

# Summary counters
total=0; clean=0; dirty=0; no_upstream=0
agents_missing=0; agents_matches=0; agents_differs=0

for repo in "${REPOS[@]}"; do
  total=$((total+1))
  name="$(basename "$repo")"
  log "=== $name ==="
  log "path: $repo"

  # Git state
  branch="$(git -C "$repo" rev-parse --abbrev-ref HEAD 2>/dev/null || echo '?')"
  upstream="$(git -C "$repo" rev-parse --abbrev-ref --symbolic-full-name '@{u}' 2>/dev/null || true)"
  status="$(git -C "$repo" status --porcelain 2>/dev/null || true)"
  if [[ -z "$status" ]]; then
    state="clean"; clean=$((clean+1))
  else
    state="dirty"; dirty=$((dirty+1))
  fi
  log "branch: $branch"
  if [[ -n "$upstream" ]]; then
    log "upstream: $upstream"
  else
    log "upstream: (none)"
    no_upstream=$((no_upstream+1))
  fi
  log "worktree: $state"
  if [[ "$VERBOSE" -eq 1 && -n "$status" ]]; then
    log "changes:"
    git -C "$repo" status -sb || true
  elif [[ -n "$status" ]]; then
    log "changes (summary):"
    git -C "$repo" status -sb | head -10 || true
    lines=$(printf '%s\n' "$status" | wc -l | tr -d ' ')
    if [[ "$lines" -gt 10 ]]; then log "  ... ($lines entries total)"; fi
  fi

  # AGENTS.md check
  if [[ -f "$repo/AGENTS.md" ]]; then
    if [[ -f "$TEMPLATE" ]] && cmp -s "$TEMPLATE" "$repo/AGENTS.md"; then
      agents_state="present (matches template)"
      agents_matches=$((agents_matches+1))
    elif [[ -f "$TEMPLATE" ]]; then
      agents_state="present (differs from template)"
      agents_differs=$((agents_differs+1))
    else
      agents_state="present (template unavailable for compare)"
    fi
  else
    agents_state="missing"
    agents_missing=$((agents_missing+1))
  fi
  log "AGENTS.md: $agents_state"

  # Optional GitHub metadata
  if [[ "$SHOW_GH" -eq 1 ]]; then
    if have_cmd gh; then
      if meta=$(cd "$repo" && gh repo view --json nameWithOwner,description,repositoryTopics,homepageUrl,isArchived,url 2>/dev/null); then
        log "github: $meta"
      else
        log "github: (unavailable - not a GitHub repo, no access, or no remote mapping)"
      fi
    else
      log "github: (gh not installed)"
    fi
  fi

  log
done

log "== Summary =="
log "total: $total"
log "clean: $clean"
log "dirty: $dirty"
log "no_upstream: $no_upstream"
log "AGENTS.md matches template: $agents_matches"
log "AGENTS.md differs/custom:   $agents_differs"
log "AGENTS.md missing:          $agents_missing"
log

if [[ "$SHOW_GH" -eq 1 ]] && have_cmd gh; then
  log "== GitHub owner summary (remote) =="
  for owner in "${OWNERS[@]}"; do
    [[ -z "$owner" ]] && continue
    log "--- $owner ---"
    if gh repo list "$owner" --limit 200 --json name,isArchived,description,repositoryTopics,homepageUrl,url >/dev/null 2>&1; then
      # Print compact lines: name, archived, desc-empty?, topics-empty?
      gh repo list "$owner" --limit 200 \
        --json name,isArchived,description,repositoryTopics,homepageUrl \
        --jq '.[] | "\(.name)\tarchived=\(.isArchived)\tdesc_empty=\((.description//""|length)==0)\ttopics_empty=\(((.repositoryTopics//[])|length)==0)\thomepage_empty=\((.homepageUrl//""|length)==0)"' \
        2>/dev/null || log "(failed to query $owner)"
    else
      log "(failed to query $owner)"
    fi
    log
  done
fi

log "Done. Read-only check complete. See docs/repo-maintenance-runbook.md for apply/verify workflows."
