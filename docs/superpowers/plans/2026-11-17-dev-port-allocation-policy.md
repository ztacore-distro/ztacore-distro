# Local Dev Host-Port Allocation Policy Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Create a central, documentation-only registry that defines reserved local developer host-port blocks per primary workspace project and maps current bindings/collisions to collision-free target ports.

**Architecture:** Produce a single Markdown policy document at `docs/dev-port-allocation.md` in the workspace root. The document inventories observed local host-port bindings (from compose/configs), assigns each covered project a non-overlapping reserved host-port block, states allocation rules, and provides a current→target mapping for known collisions. No application configs are modified.

**Tech Stack:** Markdown documentation, workspace git repository at `/home/deon/dev/GitHub` (no git repo at root; `docs/` is a plain directory).

**Spec:** Approved in-session design (2026-11-17): local developer host ports only; coverage of primary projects (`anomaly`, `arcvantiq` platform, `PIIS`, `modelink-press`, `spectre-suite`, others noted); documentation/registry only (Approach 1); deliverable `docs/dev-port-allocation.md`.

## Global Constraints



-   **Scope:** Local developer **host ports only** (ports bound/published on the developer machine). Do **not** change container-internal ports, production/public conventions, or any existing compose/env/config files.


-   **Coverage:** Primary workspace projects/stacks under `/home/deon/dev/GitHub`: `anomaly`, `arcvantiq` (platform), `PIIS`, `modelink-press`, `spectre-suite`. Note repos with no host-port services. Treat `arcvantiq` submodules/compose variants under the `arcvantiq` allocation scheme. Exclude CI runner checkouts (`actions-runner-light/_work/...`) and git worktrees except as mirrors of primary projects.


-   **Rules to encode:** prefer `127.0.0.1` bindings for local dev; reserve non-overlapping host-port blocks per project; document how to assign ports within a block and how to add a new project.


-   **Collision-free target:** every covered project must have a reserved block/range that does not overlap other covered projects’ reserved blocks; current collisions must be mapped to target ports within the owning project’s reserved block.

## Review Focus



-   A reader running `anomaly` and `PIIS` dev stacks simultaneously can tell, from the doc alone, which host ports each should use without any collision with each other or `arcvantiq`/`spectre-suite`.


-   A reader can find the **current** host-port binding for a known service (e.g. anomaly API/web, PIIS db/Redis/api/web, spectre-suite Grafana/Prometheus) and its **target** port in the reserved block.


-   The `arcvantiq` platform’s broad existing footprint is acknowledged and reserved so that standalone-project blocks do not overlap it.


-   Adding a new top-level project has an obvious, documented procedure (pick next free block, record inventory, update table).


-   The doc states clearly that it is documentation-only and does not modify configs.

---

### Task 1: Create the port allocation policy document

**Files:**


-   Create: `docs/dev-port-allocation.md`

**Interfaces:**


-   Consumes: approved design constraints (above); observed host-port inventory from workspace compose/configs (representative current bindings):


  -   `anomaly/Docker-compose.yml`: host `127.0.0.1:5433->5432` (postgres), `127.0.0.1:6379->6379` (Redis), `127.0.0.1:9000->9000`, `127.0.0.1:9001->9001` (minio). `anomaly/Docker-compose.prod.yml`: `127.0.0.1:8000->8000` (api), `127.0.0.1:3000->3000` (web).


  -   `PIIS/infra/compose/Docker-compose.yml`: `127.0.0.1:15432->5432`, `127.0.0.1:16379->6379`, `127.0.0.1:8000->8000`, `127.0.0.1:3000->80`.


  -   `modelink-press/Docker-compose.yml`: `3001:3001`.


  -   `spectre-suite/Docker-compose.monitoring.yml` (and `spectre/monitoring/...`): `127.0.0.1:9090->9090`, `127.0.0.1:3002->3000`, `127.0.0.1:9093->9093`, `127.0.0.1:9100->9100`, `127.0.0.1:8080->8080`, `127.0.0.1:9121->9121`, `127.0.0.1:9187->9187`, `127.0.0.1:9115->9115`, `127.0.0.1:8081->80`.


  -   `arcvantiq/compose.YAML`: large platform footprint including (examples) `15432->5432`, `8123/9000`, `6379`, `9100/9101`, `5672/15672`, `8000-8200` service range, `840x/860x/870x` bands, `9090`, `3000-3005`, `180xx` bands (see file for full list); submodule composes align to these bands.


  -   Non-service/notes: `actions-runner-light` (CI runner infra), `neon-data-heist`, `studio-modelink-press`, `obsidian-Vault`, `bigwalkdoe-bigwalkdoe`, `dotfiles`, `spectre-Docker`, `spectre-k8s`, `spectre-kde` have no standalone local dev host-port services identified in compose inventory (document as none/reserved-on-demand).


-   Produces: `docs/dev-port-allocation.md` containing: (1) purpose/scope/rules, (2) reserved block table by project (non-overlapping), (3) current inventory with file refs, (4) collisions & current→target mapping, (5) procedure for adding a new project. The reserved blocks must be collision-free and include at least: `arcvantiq` (existing platform footprint reserved as documented), `anomaly` (dedicated block, e.g. `20100-20149`), `PIIS` (`20150-20199`), `modelink-press` (`20200-20209`), `spectre-suite` (`20250-20299`), and a policy for other top-level projects (on-demand blocks starting `20300+`).



-   [ ] **Step 1: Draft `docs/dev-port-allocation.md` with required sections and data**

Create the file with these sections and concrete content:


-   **Header & metadata:** title, date (2026-11-17), status (documentation-only, no config changes), scope (local developer host ports only).


-   **Purpose & rules:** why; prefer `127.0.0.1`; one project = one reserved block; do not reuse another project’s block; choose ports within block by service role (web/ui, api, db, cache, object store/console, observability, misc); avoid privileged ports <1024 for dev.


-   **Reserved block table:** table listing project, reserved host-port block/range, intended service slots, and notes. Must assign non-overlapping blocks: `arcvantiq` = reserved platform footprint (document key bands in use: e.g. 3000-3005, 5672,6379,8000-8200,8401-8408,8601-8604,8701-8709,9000,9090,9100-9101,8123,15432,15672,18001-18060/18xxx as observed) with rule “other projects must not allocate inside arcvantiq-reserved ranges”; `anomaly` = `20100-20109` (suggest 20100 web, 20101 api, 20102 postgres, 20103 Redis, 20104 minio, 20105 minio-console); `PIIS` = `20120-20129` (20120 web, 20121 api, 20122 postgres, 20123 Redis); `modelink-press` = `20140-20149` (20140 app); `spectre-suite` = `20160-20189` (map Grafana/Prometheus/Alertmanager/node-exporter/cAdvisor/Redis-exporter/postgres-exporter/blackbox/dashboard to slots within block); `on-demand (other top-level projects)` = allocate next free `2019x/202xx+` block in increments of 10/20, recorded here when used.


-   **Current inventory:** per-project bullets/tables of observed host bindings with file references (as listed in Consumes), and a note for projects with no identified host-port services.


-   **Collisions & current→target mapping:** table showing collisions (e.g. 3000: anomaly/PIIS/arcvantiq; 8000: anomaly/PIIS/arcvantiq; 6379: anomaly/arcvantiq; 9000/9001: anomaly/arcvantiq; 9090/9100/3002/8080: spectre-suite/arcvantiq; 15432: PIIS/arcvantiq) and for each affected project the **target** host port within its reserved block. `arcvantiq` keeps its current ports as-is (platform owner of those ranges) unless a local override is needed.


-   **Adding a new project:** numbered steps (choose next free block, check against table, document inventory & slots, prefer 127.0.0.1, update this file).

Ensure all ranges in the reserved table are non-overlapping with each other and with documented arcvantiq bands.



-   [ ] **Step 2: Verify the document satisfies scope and non-overlap**

Run checks:


-   `test -f docs/dev-port-allocation.md` (file exists)


-   Confirm document contains required headings/keywords: `Local developer host ports only`, `Reserved block`, `Current inventory`, `Collisions`, `Adding a new project`, and entries for `anomaly`, `PIIS`, `modelink-press`, `spectre-suite`, `arcvantiq`.


-   Manually verify from the reserved table that standalone blocks (`20100-20109`, `20120-20129`, `20140-20149`, `20160-20189`, on-demand `20190+`) do not overlap each other or arcvantiq’s documented in-use ranges.

Expected: file exists and content meets the constraints and review focus.



-   [ ] **Step 3: Summarize outcome for user review**

Report created path, the reserved blocks chosen, and that no configs were modified. Ask if they want a follow-up plan to remediate/apply mappings in specific projects.
