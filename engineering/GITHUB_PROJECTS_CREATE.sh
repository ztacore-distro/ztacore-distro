#!/usr/bin/env bash
# Create the three GitHub Projects v2 boards from engineering/GITHUB_PROJECTS_SETUP.md
# and add the 119 already-created P0 issues to the P0 board.
#
# PREREQUISITE (one-time, requires browser device flow):
#   gh auth refresh --hostname github.com -s read:project -s project
#
# Safe to re-run: existing projects, fields, and project items are skipped.

set -euo pipefail

ORG="ztacore-distro"
REPO="ztacore-distro/ztacore-distro"

need_scope() {
  if ! gh project list --owner "$ORG" --limit 1 >/dev/null 2>&1; then
    echo "ERROR: gh token is missing Projects v2 scopes." >&2
    echo "Run: gh auth refresh --hostname github.com -s read:project -s project" >&2
    exit 1
  fi
}

project_number() {
  gh project list --owner "$ORG" --limit 100 --format json \
    | jq -r --arg t "$1" '.projects[]? | select(.title == $t) | .number' | head -1
}

create_project() {
  local title="$1" desc="$2" num
  num=$(project_number "$title" || true)
  if [[ -z "$num" ]]; then
    gh project create --owner "$ORG" --title "$title" >/dev/null
    num=$(project_number "$title")
    echo "  + created project '$title' (#$num)" >&2
  else
    echo "  = project '$title' already exists (#$num)" >&2
  fi
  # Only the project number goes to stdout so callers can capture it.
  echo "$num"
}

declare -A FIELD_CACHE

field_names() {
  local num="$1" out
  if [[ -z "${FIELD_CACHE[$num]:-}" ]]; then
    if ! out=$(gh project field-list "$num" --owner "$ORG" --format json --limit 100 2>&1); then
      echo "ERROR: could not list fields for project #$num: $out" >&2
      return 1
    fi
    FIELD_CACHE[$num]=$(jq -r '.fields[]?.name // empty' <<<"$out")
  fi
  printf '%s\n' "${FIELD_CACHE[$num]}"
}

add_field() {
  local num="$1" name="$2" type="$3" opts="${4:-}" names
  names=$(field_names "$num") || return 1
  if grep -Fxq "$name" <<<"$names"; then
    echo "    = field '$name' exists"
    return
  fi
  local args=(--owner "$ORG" --name "$name" --data-type "$type")
  if [[ -n "$opts" ]]; then
    args+=(--single-select-options "$opts")
  fi
  gh project field-create "$num" "${args[@]}" >/dev/null
  echo "    + field '$name' ($type)"
}

add_issues() {
  local num="$1"
  local existing
  existing=$(gh project item-list "$num" --owner "$ORG" --format json --limit 200 \
    | jq -r '.items[]?.content.url // empty' | sort -u)
  local url added=0 skipped=0
  while IFS= read -r url; do
    [[ -z "$url" ]] && continue
    if grep -Fxq "$url" <<<"$existing"; then
      skipped=$((skipped + 1))
      continue
    fi
    gh project item-add "$num" --owner "$ORG" --url "$url" >/dev/null
    added=$((added + 1))
  done < <(gh issue list --repo "$REPO" --label p0 --state all --limit 200 \
            --json url --jq '.[].url')
  echo "    issues added=$added skipped=$skipped"
}

main() {
  need_scope

  echo "Creating / updating projects…"
  local p0 partner pilots
  p0=$(create_project "P0 Market Readiness" "Track all P0 gaps (Iron Bank, FIPS, CNCF, Air-Gap) to Q1 2027 GA")
  partner=$(create_project "Partner Pipeline" "Track partner recruitment, onboarding, and joint pipeline")
  pilots=$(create_project "Evidence Pilots" "Track all Evidence Pilots from charter to Phase 2 conversion")

  echo "Adding P0 fields…"
  add_field "$p0" "Gap Area" SINGLE_SELECT "Iron Bank,FIPS 140-3,CNCF Sandbox,Air-Gap,Cross-Cutting"
  add_field "$p0" "Sprint" SINGLE_SELECT "Sprint 1,Sprint 2,Sprint 3,Sprint 4,Sprint 5,Sprint 6"
  add_field "$p0" "Priority" SINGLE_SELECT "P0,P1,P2"
  add_field "$p0" "Owner Handle" TEXT
  add_field "$p0" "Effort (Days)" NUMBER
  add_field "$p0" "Dependencies" TEXT
  add_field "$p0" "Blocker" SINGLE_SELECT "Yes,No"
  add_field "$p0" "Risk Level" SINGLE_SELECT "Green,Yellow,Red"

  echo "Adding Partner Pipeline fields…"
  add_field "$partner" "Partner Tier" SINGLE_SELECT "Strategic OEM,Certified Reseller,Authorized Partner,Referral Partner,Prospect"
  add_field "$partner" "Partner Type" SINGLE_SELECT "Prime Contractor,CSP,SI/MSSP,Consulting,Training,Other"
  add_field "$partner" "Stage" SINGLE_SELECT "Identified,Engaged,LOI/NDA,Contract Negotiation,Signed,Onboarding,Active,Dormant"
  add_field "$partner" "Region/Focus" SINGLE_SELECT "DoD Intel,DoD Joint Staff,USAF/Platform One,Army,Navy,Federal Civilian,Five Eyes,Commercial"
  add_field "$partner" "Annual Target ARR" NUMBER
  add_field "$partner" "Actual ARR" NUMBER
  add_field "$partner" "Joint Pipeline" NUMBER
  add_field "$partner" "Deals Registered" NUMBER
  add_field "$partner" "Certified Engineers" NUMBER
  add_field "$partner" "Co-Marketing Fund Used" NUMBER
  add_field "$partner" "Last Contact" DATE
  add_field "$partner" "Next Action" TEXT
  add_field "$partner" "Next Action Owner" TEXT
  add_field "$partner" "Next Action Due" DATE

  echo "Adding Evidence Pilots fields…"
  add_field "$pilots" "Program" TEXT
  add_field "$pilots" "Classification" SINGLE_SELECT "CUI,SECRET,TOP SECRET"
  add_field "$pilots" "SE Handle" TEXT
  add_field "$pilots" "Customer Engineer" TEXT
  add_field "$pilots" "AO/ISSO Contact" TEXT
  add_field "$pilots" "Pilot Start" DATE
  add_field "$pilots" "Pilot End" DATE
  add_field "$pilots" "Pilot Status" SINGLE_SELECT "Scheduled,In Progress (Wk1),In Progress (Wk2),AO Review,Complete,Converted,Stalled"
  add_field "$pilots" "Success Criteria Met" NUMBER
  add_field "$pilots" "AO Feedback" SINGLE_SELECT "Positive,Conditional,Negative,Pending"
  add_field "$pilots" "Phase 2 Proposal" SINGLE_SELECT "Yes,No"
  add_field "$pilots" "Phase 2 ARR Estimate" NUMBER
  add_field "$pilots" "Contract Vehicle" SINGLE_SELECT "OTA,GSA,SEWP,Iron Bank Direct,Prime Paper"

  echo "Adding 119 P0 issues to the P0 board…"
  add_issues "$p0"

  echo
  echo "Projects:"
  echo "  P0 Market Readiness  https://github.com/orgs/$ORG/projects/$p0"
  echo "  Partner Pipeline     https://github.com/orgs/$ORG/projects/$partner"
  echo "  Evidence Pilots      https://github.com/orgs/$ORG/projects/$pilots"
  echo
  echo "NOTE: Views (Kanban/Roadmap/filters) and automation rules must still be"
  echo "configured in the UI or via GraphQL; see engineering/GITHUB_PROJECTS_SETUP.md."
}

main "$@"
