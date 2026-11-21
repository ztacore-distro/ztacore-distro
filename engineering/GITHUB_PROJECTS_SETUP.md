# GitHub Projects Setup — P0 Sprints & Partner Pipeline

**Version:** 1.3  
**Purpose:** Ready-to-import project board configurations for GitHub Projects (v2)

---

## Execution Status (2026-11-21)

**Done on `ztacore-distro/ztacore-distro`:**
- Created labels: `p0`, `sprint`, `gap:iron-bank`, `gap:fips`, `gap:cncf`, `gap:air-gap`, `gap:cross-cutting`, `risk`, `blocker`, `sprint-1` … `sprint-6`
- Created milestones #1–#5 (Iron Bank Listed, FIPS 140-3 GA, CNCF Sandbox Accepted, Air-Gap GA, Professional Edition GA)
- Created **119 P0 issues** (one per task in `P0_SPRINT_TRACKER.xlsx`), labeled by gap area and sprint, assigned to the matching milestone
- Added issue templates: `.github/ISSUE_TEMPLATE/p0-task.yml`, `.github/ISSUE_TEMPLATE/blocker.yml`
- Created the three Projects v2 boards and all custom fields, and added all 119 issues to the P0 board:
  - [P0 Market Readiness](https://github.com/orgs/ztacore-distro/projects/1) (#1)
  - [Partner Pipeline](https://github.com/orgs/ztacore-distro/projects/2) (#2)
  - [Evidence Pilots](https://github.com/orgs/ztacore-distro/projects/3) (#3)

`GITHUB_PROJECTS_CREATE.sh` is idempotent (projects, fields, and project items are skipped if present). It caches field listings per project to reduce GraphQL calls — useful because GitHub enforces a GraphQL rate limit, so avoid repeated runs in a short window.

- Created **13 views** with the filters, grouping and sorting described below, via `GITHUB_PROJECT_VIEWS.py` (also idempotent):
  - P0 Market Readiness: Sprint Board, Gap Area Roadmap, Sprint Timeline, Blocker Tracker, My Work
  - Partner Pipeline: Pipeline Board, Partner Dashboard, Tier 1 Strategic OEMs, Onboarding Tracker, Revenue Forecast
  - Evidence Pilots: Pilot Calendar, Conversion Funnel, SE Workload
- Verified all 119 P0 items are on the P0 board with `Status = Todo`.
- Native project workflows are enabled (Item added to project, Item closed, PR linked, PR merged, sub-issue auto-add, auto-close issue). Added `.github/workflows/project-automation.yml` for the missing `assigned -> In Progress` (plus reopen/unassign) transitions.
- Added `.github/ISSUE_TEMPLATE/partner-onboarding.yml` and `evidence-pilot.yml` for the partner/pilot boards.

**Still manual:** optional Slack sprint reminder (needs a webhook secret), and populating Partner Pipeline / Evidence Pilots with real partner and pilot records. The default `View 1` table on each board can be renamed or removed in the UI.

---

## Project 1: P0 Market Readiness (Sprint Tracking)

### Project Configuration
```yaml
name: "P0 Market Readiness"
description: "Track all P0 gaps (Iron Bank, FIPS, CNCF, Air-Gap) to Q1 2027 GA"
visibility: private
template: custom
```

### Custom Fields
| Field Name | Type | Options / Format |
|------------|------|------------------|
| **Gap Area** | Single Select | Iron Bank, FIPS 140-3, CNCF Sandbox, Air-Gap |
| **Sprint** | Iteration | Sprint 1–12 (2-week iterations) |
| **Priority** | Single Select | P0, P1, P2 |
| **Status** | Single Select | Backlog, Ready, In Progress, In Review, Done, Blocked |
| **Owner** | Team Members | @github-handles |
| **Effort (Days)** | Number | 0.5–10 |
| **Dependencies** | Text | Comma-separated issue numbers |
| **Blocker** | Boolean | true/false |
| **Risk Level** | Single Select | Green, Yellow, Red |

### Views

#### 1. Sprint Board (Kanban)
- **Group by:** Status
- **Sort by:** Priority (P0 first), then Effort
- **Filter:** Sprint = Current Sprint
- **Columns:** Backlog → Ready → In Progress → In Review → Done

#### 2. Gap Area Roadmap (Table)
- **Group by:** Gap Area
- **Sort by:** Sprint, Priority
- **Columns:** Title, Sprint, Priority, Status, Owner, Effort, Risk, Dependencies

#### 3. Sprint Timeline (Roadmap)
- **Layout:** Timeline
- **Group by:** Gap Area
- **Time Scale:** Sprint (2 weeks)
- **Show:** Milestones (Iron Bank Listed, FIPS GA, CNCF Accepted, Air-Gap GA)

#### 4. Blocker Tracker
- **Filter:** Blocker = true OR Status = Blocked
- **Group by:** Gap Area
- **Sort by:** Risk Level (Red first)

#### 5. My Work (Per Owner)
- **Filter:** Owner = @me
- **Group by:** Status
- **Sort by:** Sprint, Priority

### Milestones (Create in GitHub)
| Milestone | Due Date | Description |
|-----------|----------|-------------|
| **Iron Bank Listed** | 2027-01-15 | All images on IB; chart installable; STIG+OSCAL package accepted |
| **FIPS 140-3 GA** | 2027-03-01 | All images boringcrypto/aws-lc-rs; CAVP passing; deployment guide |
| **CNCF Sandbox Accepted** | 2027-01-31 | TOC approval; announcement; badges on website |
| **Air-Gap GA** | 2027-02-15 | `ztactl airgap` works offline; IB air-gap variant; customer runbook |
| **Professional Edition GA** | 2027-03-01 | Licensing, pricing, support tiers, partner program live |

---

### Issue Templates (Create in `.github/ISSUE_TEMPLATE/`)

#### P0 Task Template (`.github/ISSUE_TEMPLATE/p0-task.yml`)
```yaml
name: P0 Sprint Task
description: Standard task for P0 gap remediation
title: "[Gap Area] Short descriptive title"
labels: ["p0", "sprint"]
body:
  - type: dropdown
    id: gap-area
    attributes:
      label: Gap Area
      options:
        - Iron Bank
        - FIPS 140-3
        - CNCF Sandbox
        - Air-Gap
    validations:
      required: true
  - type: dropdown
    id: sprint
    attributes:
      label: Sprint
      options:
        - Sprint 1 (Nov 24 - Dec 7)
        - Sprint 2 (Dec 8 - Dec 21)
        - Sprint 3 (Dec 22 - Jan 4)
        - Sprint 4 (Jan 5 - Jan 18)
        - Sprint 5 (Jan 19 - Feb 1)
        - Sprint 6 (Feb 2 - Feb 15)
        - Sprint 7 (Feb 16 - Mar 1)
        - Sprint 8 (Mar 2 - Mar 15)
        - Sprint 9 (Mar 16 - Mar 29)
        - Sprint 10 (Mar 30 - Apr 12)
    validations:
      required: true
  - type: input
    id: effort
    attributes:
      label: Effort (Days)
      placeholder: "3"
    validations:
      required: true
  - type: textarea
    id: description
    attributes:
      label: Description
      placeholder: Clear, testable description of work
    validations:
      required: true
  - type: textarea
    id: acceptance
    attributes:
      label: Acceptance Criteria
      placeholder: |
        - [ ] Criterion 1
        - [ ] Criterion 2
    validations:
      required: true
  - type: textarea
    id: dependencies
    attributes:
      label: Dependencies (Issue #s)
      placeholder: "#123, #456"
  - type: dropdown
    id: risk
    attributes:
      label: Risk Level
      options:
        - Green (On track)
        - Yellow (At risk)
        - Red (Blocked/Off track)
    validations:
      required: true
```

#### Blocker Template (`.github/ISSUE_TEMPLATE/blocker.yml`)
```yaml
name: Blocker / Risk
description: Track blockers and risks requiring escalation
title: "BLOCKER: [Gap Area] Brief description"
labels: ["blocker", "risk"]
body:
  - type: dropdown
    id: gap-area
    attributes:
      label: Gap Area
      options:
        - Iron Bank
        - FIPS 140-3
        - CNCF Sandbox
        - Air-Gap
        - Cross-Cutting
    validations:
      required: true
  - type: dropdown
    id: severity
    attributes:
      label: Severity
      options:
        - Critical (Blocks GA)
        - High (Delays sprint)
        - Medium (Requires decision)
    validations:
      required: true
  - type: textarea
    id: description
    attributes:
      label: Blocker Description
      placeholder: What is blocked? Why? What's needed to unblock?
    validations:
      required: true
  - type: textarea
    id: impact
    attributes:
      label: Impact if Not Resolved
      placeholder: Delay to milestone, cost, risk
    validations:
      required: true
  - type: textarea
    id: mitigation
    attributes:
      label: Proposed Mitigation / Ask
      placeholder: What do you need? From whom? By when?
    validations:
      required: true
  - type: input
    id: owner
    attributes:
      label: Owner (GitHub Handle)
      placeholder: "@username"
    validations:
      required: true
  - type: input
    id: due
    attributes:
      label: Resolution Target Date
      placeholder: "2026-12-15"
    validations:
      required: true
```

---

## Project 2: Partner Pipeline (CRM-Lite)

### Project Configuration
```yaml
name: "Partner Pipeline"
description: "Track partner recruitment, onboarding, and joint pipeline"
visibility: private
template: custom
```

### Custom Fields
| Field Name | Type | Options / Format |
|------------|------|------------------|
| **Partner Tier** | Single Select | Strategic OEM, Certified Reseller, Authorized Partner, Referral Partner, Prospect |
| **Partner Type** | Single Select | Prime Contractor, CSP, SI/MSSP, Consulting, Training, Other |
| **Stage** | Single Select | Identified, Engaged, LOI/NDA, Contract Negotiation, Signed, Onboarding, Active, Dormant |
| **Region/Focus** | Single Select | DoD Intel, DoD Joint Staff, USAF/Platform One, Army, Navy, Federal Civilian, Five Eyes, Commercial |
| **Annual Target ARR** | Number | USD |
| **Actual ARR** | Number | USD |
| **Joint Pipeline** | Number | USD |
| **Deals Registered** | Number | Count |
| **Certified Engineers** | Number | Count (ZCCE Level 1/2/3) |
| **Co-Marketing Fund Used** | Number | USD |
| **Last Contact** | Date | YYYY-MM-DD |
| **Next Action** | Text | Description |
| **Next Action Owner** | Team Members | @github-handles |
| **Next Action Due** | Date | YYYY-MM-DD |

### Views

#### 1. Pipeline Board (Kanban)
- **Group by:** Stage
- **Columns:** Identified → Engaged → LOI/NDA → Contract Negotiation → Signed → Onboarding → Active
- **Sort by:** Annual Target ARR (desc)

#### 2. Partner Dashboard (Table)
- **Group by:** Partner Tier
- **Columns:** Partner Name, Tier, Type, Stage, Target ARR, Actual ARR, Joint Pipeline, Certified Engineers, Stage Duration

#### 3. Tier 1 Strategic OEMs (Filtered)
- **Filter:** Partner Tier = Strategic OEM
- **Group by:** Stage
- **Show:** All fields

#### 4. Onboarding Tracker
- **Filter:** Stage = Onboarding
- **Group by:** Partner Name
- **Show:** Onboarding checklist progress (see checklist below)

#### 5. Revenue Forecast
- **Filter:** Stage = Signed OR Active
- **Group by:** Quarter (based on Last Contact + 90 days)
- **Sum:** Actual ARR, Joint Pipeline

---

## Project 3: Evidence Pilot Tracker

### Project Configuration
```yaml
name: "Evidence Pilots"
description: "Track all Evidence Pilots from charter to Phase 2 conversion"
visibility: private
template: custom
```

### Custom Fields
| Field Name | Type | Options / Format |
|------------|------|------------------|
| **Program** | Text | DoD Program Name |
| **Classification** | Single Select | CUI, SECRET, TOP SECRET |
| **SE** | Team Members | @github-handles |
| **Customer Engineer** | Text | Name + Email |
| **AO/ISSO Contact** | Text | Name + Email |
| **Pilot Start** | Date | YYYY-MM-DD |
| **Pilot End** | Date | YYYY-MM-DD |
| **Status** | Single Select | Scheduled, In Progress (Wk1), In Progress (Wk2), AO Review, Complete, Converted, Stalled |
| **Success Criteria Met** | Number | 0-11 (from pilot kit) |
| **AO Feedback** | Single Select | Positive, Conditional, Negative, Pending |
| **Phase 2 Proposal** | Boolean | true/false |
| **Phase 2 ARR Estimate** | Number | USD |
| **Contract Vehicle** | Single Select | OTA, GSA, SEWP, Iron Bank Direct, Prime Paper |

### Views

#### 1. Pilot Calendar (Timeline)
- **Layout:** Timeline
- **Time Scale:** Week
- **Group by:** SE
- **Show:** Pilot duration bars, milestones (Day 9 AO Review, Day 10 Closeout)

#### 2. Conversion Funnel
- **Group by:** Status
- **Sort by:** Pilot Start
- **Metrics:** Count per stage, Conversion rate to Phase 2

#### 3. SE Workload
- **Group by:** SE
- **Show:** Active pilots, Upcoming, Completed this quarter

---

## Automation Rules (native workflows + GitHub Actions)

### Native Projects v2 workflows (enabled on all three boards)
- **Item added to project** → `Status = Todo` (verified: all 119 P0 items landed as Todo)
- **Item closed** → `Status = Done`
- **Pull request merged** → `Status = Done`
- **Pull request linked to issue** → status transition
- **Auto-add sub-issues to project**, **Auto-close issue**

### Custom Actions workflow — `.github/workflows/project-automation.yml`
Implemented with `actions/github-script@v8` and the Projects v2 REST API. Triggers on P0 issue events and maps them to the project's Status option IDs:

| Issue event | Status |
|-------------|--------|
| `opened`, `reopened`, `unassigned` | Todo |
| `assigned` | In Progress |
| `closed` | Done |

Constants (project #1, field `447959544`, options `f75ad846` / `47fc9ee4` / `98236657`) were read from `gh api orgs/ztacore-distro/projectsV2/1/fields`. The job declares `repository-projects: write` (the valid Actions permission key; `projects: write` is rejected at workflow parse time) and uses `${{ secrets.ZTA_PROJECT_TOKEN || github.token }}` — add a fine-grained PAT with `Projects: write` as `ZTA_PROJECT_TOKEN` if the default token is denied by org policy.

### Optional: Sprint Reminder
The Slack weekly reminder below needs a `SLACK_WEBHOOK_URL` secret and is not enabled by default.

### Sprint Reminder (Weekly)
```yaml
# .github/workflows/sprint-reminder.yml
name: Sprint Reminder
on:
  schedule:
    - cron: '0 9 * * 1'  # Every Monday 9 AM
jobs:
  remind:
    runs-on: ubuntu-latest
    steps:
      - name: Post sprint status to Slack
        uses: slackapi/slack-github-action@v1.23.0
        with:
          channel: '#zta-core-sprints'
          status: custom
          custom_payload: |
            {
              "text": "🏁 Sprint Status - $(date +%Y-%m-%d)",
              "blocks": [
                {"type": "header", "text": {"type": "plain_text", "text": "P0 Sprint Status"}},
                {"type": "section", "text": {"type": "mrkdwn", "text": "*Open P0 Tasks:* ${{ steps.count.outputs.open }}"}}
              ]
            }
```

---

## Setup Instructions

### 1. Create Projects in GitHub
```bash
# Via GitHub UI: Projects → New Project → "P0 Market Readiness"
# Repeat for "Partner Pipeline" and "Evidence Pilots"
```

### 2. Add Custom Fields
- Open Project → Settings → Custom Fields → New Field
- Create all fields listed above for each project

### 3. Create Views
- Already applied via `python3 engineering/GITHUB_PROJECT_VIEWS.py` (idempotent; skip existing view names).
- To adjust manually: project → + New View → Board/Table/Roadmap → configure grouping, sorting and filtering per specs above.

### 4. Issue Templates (all present)
```text
.github/ISSUE_TEMPLATE/p0-task.yml
.github/ISSUE_TEMPLATE/blocker.yml
.github/ISSUE_TEMPLATE/partner-onboarding.yml
.github/ISSUE_TEMPLATE/evidence-pilot.yml
```

### 5. Automation
- Native Projects v2 workflows are enabled by default on each board.
- `.github/workflows/project-automation.yml` is committed and adds `assigned -> In Progress` handling.
- Optional: add a `SLACK_WEBHOOK_URL` secret to enable the weekly sprint reminder.
- Optional: add `ZTA_PROJECT_TOKEN` (fine-grained PAT, `Projects: write`) if the default Actions token cannot update Projects v2.

### 6. Populate Initial Data
```bash
# Use GitHub CLI or API to bulk-create:
# - 47 Iron Bank image issues (from checklist)
# - 12 FIPS tasks (from sprint plan)
# - 8 CNCF tasks
# - 15 Air-Gap tasks
# - 10 Prospect partners (from target list)
# - 5 Scheduled pilots (from pipeline)
```

---

## Project URLs (After Creation)
| Project | URL Pattern |
|---------|-------------|
| P0 Market Readiness | `https://github.com/orgs/ztacore-distro/projects/1` |
| Partner Pipeline | `https://github.com/orgs/ztacore-distro/projects/2` |
| Evidence Pilots | `https://github.com/orgs/ztacore-distro/projects/3` |

---

**END OF GITHUB PROJECTS SETUP**

*Import this configuration manually or via GitHub Projects API. Update field options as needed.*