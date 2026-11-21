# Dev Host-Port Remediation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Apply the local developer host-port targets from `docs/dev-port-allocation.md` to the `anomaly`, `PIIS`, `modelink-press`, and `spectre-suite` project configs/docs so their local dev host bindings and host-facing defaults no longer collide.

**Architecture:** Update only local developer **host-port** mappings and host-facing defaults/URLs (compose host publishes, localhost defaults in env/examples, client/proxy/CORS host URLs, and local-dev docs). Keep container-internal ports and container-to-container service addresses unchanged (e.g. `postgres:5432`, `Redis:6379`, `minio:9000`, in-container app listen ports/healthchecks). Treat each project as an independent task with project-specific verification.

**Tech Stack:** Docker Compose YAML, dotenv/examples, Next.JS/vite/Express/Node config, FastAPI/Python config, Shell docs/Markdown.

**Spec:** `docs/dev-port-allocation.md` (2026-11-17, local developer host ports only, documentation-only registry). This plan implements the **current → target** mappings defined there.

## Global Constraints



-   **Scope:** Local developer **host ports only**. Do **not** change container-internal ports or inter-container networking addresses.


-   **Bindings:** Prefer `127.0.0.1:<host>:<container>` for published dev services.


-   **Targets (per spec):**


  -   `anomaly` (`20100-20109`): web `20100`, api `20101`, postgres `20102`, Redis `20103`, minio `20104`, minio console `20105`.


  -   `PIIS` (`20120-20129`): web `20120`, api `20121`, postgres `20122`, Redis `20123`.


  -   `modelink-press` (`20140-20149`): app `20140`.


  -   `spectre-suite` (`20160-20189`): dashboard `20160`, Prometheus `20161`, Alertmanager `20162`, Grafana `20163`, node-exporter `20164`, cAdvisor `20165`, Redis-exporter `20166`, postgres-exporter `20167`, blackbox-exporter `20168`.


-   **Do not** modify `arcvantiq` or other projects; do not alter unrelated ports (e.g. vite dev server’s own UI port unless required for the app’s host-facing API/proxy target consistency — see Task 3).


-   Preserve existing env-var override mechanisms; update only defaults/examples/docs to the new host targets.

## Review Focus



-   Running `anomaly`, `PIIS`, `modelink-press`, and `spectre-suite` dev stacks concurrently uses only their reserved host ports with no overlap/collisions (per spec mapping).


-   Host-facing defaults/URLs a developer copies or relies on (compose publishes, `.env.example`, client API base URLs, CORS origins, CLI defaults, dev proxies, Grafana root/dashboard URLs, README/local-dev docs) point at the new host ports, while container-internal addresses remain unchanged.


-   In-container healthchecks and app listen ports are not broken by host remapping (e.g. `modelink-press` container still listens/healthchecks on `3001` internally; anomaly minio internal healthcheck still targets container port).


-   `spectre-suite` Grafana/Alertmanager host-facing URLs are consistent with the remapped dashboard/Alertmanager host ports.

---

### Task 1: Remediate `anomaly` host ports and host-facing defaults

**Files:**


-   Modify: `anomaly/Docker-compose.yml`


-   Modify: `anomaly/Docker-compose.prod.yml`


-   Modify: `anomaly/.env.example`


-   Modify: `anomaly/README.md`


-   Modify: `anomaly/infra/web/Dockerfile`


-   Modify: `anomaly/apps/cli/src/anomaly_cli/main.py`


-   Modify: `anomaly/docs/DEPLOYMENT_GUIDE.md`


-   Modify: `anomaly/performance/README.md`


-   Modify: `anomaly/tests/ai/test_ai.py`


-   Modify: `anomaly/tests/core/test_config.py`


-   Test/verify: rendered compose config and grep checks

**Interfaces:**


-   Consumes: spec targets for `anomaly` (`20100` web, `20101` api, `20102` postgres, `20103` Redis, `20104` minio, `20105` minio console).


-   Produces: dev/prod compose host bindings and host-facing localhost defaults use `20100-20105`; container-internal service names/ports unchanged.



-   [ ] **Step 1: Update compose host bindings and host-facing env defaults**

In `anomaly/Docker-compose.yml` change host publishes to:


-   postgres: `"127.0.0.1:20102:5432"`


-   Redis: `"127.0.0.1:20103:6379"`


-   minio: `"127.0.0.1:20104:9000"` and `"127.0.0.1:20105:9001"`

Keep container commands/ports unchanged (e.g. minio console `:9001`).

In `anomaly/Docker-compose.prod.yml` change host-facing values:


-   `CORS_ORIGINS` default `${CORS_ORIGINS:-<http://localhost:20100}`>


-   `anomaly-api` ports `"127.0.0.1:20101:8000"`


-   `anomaly-web` build arg and env `NEXT_PUBLIC_API_URL` defaults `${NEXT_PUBLIC_API_URL:-<http://localhost:20101}`>


-   `anomaly-web` ports `"127.0.0.1:20100:3000"`

Keep internal `MINIO_ENDPOINT: minio:9000`, `REDIS_URL` hostnames, and in-container minio healthcheck `<http://localhost:9000/...`> unchanged.



-   [ ] **Step 2: Update examples, defaults, and local-dev docs**



-   `anomaly/.env.example`: set host-facing local endpoints to `PostgreSQL+asyncpg://anomaly:anomaly@localhost:20102/anomaly`, `Redis://localhost:20103/0`, and `MINIO_ENDPOINT=localhost:20104` (host-access examples); keep keys as-is.


-   `anomaly/infra/web/Dockerfile`: `ARG NEXT_PUBLIC_API_URL=<http://localhost:20101`.>


-   `anomaly/apps/cli/src/anomaly_cli/main.py`: default `api_url` `<http://localhost:20101`.>


-   `anomaly/README.md`: update local access/docs URLs and host exports to `<http://localhost:20100`> (web), `<http://localhost:20101/docs`> (API), postgres host `localhost:20102`, Redis `localhost:20103`, minio `localhost:20104` where they refer to developer-host access (leave container-internal references if any).


-   `anomaly/docs/DEPLOYMENT_GUIDE.md` and `anomaly/performance/README.md`: update local-dev localhost URLs/hosts to the new targets (do not alter in-cluster/container service URLs).


-   `anomaly/tests/ai/test_ai.py`, `anomaly/tests/core/test_config.py`: update localhost host-port values in env setup to `20102/20103/20104` to reflect host-mapped dev endpoints.



-   [ ] **Step 3: Verify anomaly mappings**

Run:


-   `cd /home/deon/dev/GitHub/anomaly && Docker compose -f Docker-compose.yml config >/tmp/anomaly-dev.yml && Docker compose -f Docker-compose.prod.yml config >/tmp/anomaly-prod.yml` (if Docker compose available) OR at minimum grep-based checks:


-   `rg -n "20100|20101|20102|20103|20104|20105" anomaly/Docker-compose.yml anomaly/Docker-compose.prod.yml anomaly/.env.example anomaly/README.md anomaly/infra/web/Dockerfile anomaly/apps/cli/src/anomaly_cli/main.py`


-   `rg -n "127\.0\.0\.1:3000:3000|127\.0\.0\.1:8000:8000|127\.0\.0\.1:5433:5432|127\.0\.0\.1:6379:6379|127\.0\.0\.1:9000:9000|127\.0\.0\.1:9001:9001" anomaly/Docker-compose.yml anomaly/Docker-compose.prod.yml` returns no matches.

Expected: new host ports present; old host-published collision ports removed from these compose files; internal service refs (`minio:9000`, `Redis:6379`, in-container healthchecks) unchanged.



-   [ ] **Step 4: Commit**

```Bash
cd /home/deon/dev/GitHub/anomaly
git add Docker-compose.yml Docker-compose.prod.yml .env.example README.md infra/web/Dockerfile apps/cli/src/anomaly_cli/main.py docs/DEPLOYMENT_GUIDE.md performance/README.md tests/ai/test_ai.py tests/core/test_config.py
git commit -m "chore(dev): remap local host ports to allocated block"

```text

### Task 2: Remediate `PIIS` host ports and host-facing defaults

**Files:**


-   Modify: `PIIS/infra/compose/Docker-compose.yml`


-   Modify: `PIIS/web/Dockerfile`


-   Modify: `PIIS/web/.env.example`


-   Modify: `PIIS/api/main.py`


-   Modify: `PIIS/tests/tenancy/conftest.py`


-   Modify: `PIIS/web/README.md` (if host URL guidance present) and other local-dev docs referencing old host ports as needed


-   Test/verify: grep/compose checks

**Interfaces:**


-   Consumes: spec targets for `PIIS` (`20120` web, `20121` api, `20122` postgres, `20123` Redis).


-   Produces: compose host bindings and host-facing API/CORS/DB defaults use `20120-20123`; container-internal `postgres:5432`, `Redis:6379`, api listen `8000`, web container `80` unchanged.



-   [ ] **Step 1: Update compose and app host-facing config**

In `PIIS/infra/compose/Docker-compose.yml`:


-   postgres: `"127.0.0.1:20122:5432"`


-   Redis: `"127.0.0.1:20123:6379"`


-   api: `"127.0.0.1:20121:8000"`


-   web: `"127.0.0.1:20120:80"`

Keep `DATABASE_URL`/`REDIS_URL` pointing to container services (`postgres:5432`, `Redis:6379`).

In `PIIS/api/main.py` update CORS `allow_origins` host entries for web to `<http://localhost:20120`,> `<http://127.0.0.1:20120`> (retain vite dev origins `5173` if present).

In `PIIS/web/Dockerfile` and `PIIS/web/.env.example`: set `VITE_API_BASE_URL` default/example to `<http://localhost:20121`.>

In `PIIS/tests/tenancy/conftest.py`: change `DEFAULT_TEST_DATABASE_URL` host port to `localhost:20122`.



-   [ ] **Step 2: Update local-dev docs/references**

Update `PIIS/web/README.md` and any PIIS docs that instruct developers to use `localhost:3000`, `localhost:8000`, `localhost:15432`, `localhost:16379` for host access to the corresponding `20120-20123` targets (review `PIIS/docs/` and README files; avoid changing historical plan docs except where they serve as current local-dev guidance).



-   [ ] **Step 3: Verify PIIS mappings**

Run:


-   `rg -n "20120|20121|20122|20123" PIIS/infra/compose/Docker-compose.yml PIIS/web/Dockerfile PIIS/web/.env.example PIIS/api/main.py PIIS/tests/tenancy/conftest.py`


-   `rg -n "127\.0\.0\.1:3000:80|127\.0\.0\.1:8000:8000|127\.0\.0\.1:15432:5432|127\.0\.0\.1:16379:6379" PIIS/infra/compose/Docker-compose.yml` returns no matches.

Expected: new host ports present; old collision host publishes removed.



-   [ ] **Step 4: Commit**

```Bash
cd /home/deon/dev/GitHub/PIIS
git add infra/compose/Docker-compose.yml web/Dockerfile web/.env.example api/main.py tests/tenancy/conftest.py web/README.md
git add -u docs README.md  # include any updated local-dev docs
git commit -m "chore(dev): remap local host ports to allocated block"

```text

### Task 3: Remediate `modelink-press` host ports and host-facing defaults

**Files:**


-   Modify: `modelink-press/Docker-compose.yml`


-   Modify: `modelink-press/server/index.JS`


-   Modify: `modelink-press/vite.config.TS`


-   Modify: `modelink-press/Dockerfile`


-   Modify: `modelink-press/README.md`


-   Modify: `modelink-press/scripts/security-smoke.mjs` (if it assumes old host)


-   Test/verify: grep checks

**Interfaces:**


-   Consumes: spec target for `modelink-press` (`20140` app host port).


-   Produces: host-published app port and host-facing dev defaults/proxy target use `20140`; container listens and in-container healthcheck remain on internal port `3001`.



-   [ ] **Step 1: Update host publish, dev defaults, and proxy**

In `modelink-press/Docker-compose.yml`:


-   ports: `"20140:3001"` (host `20140` → container `3001`)


-   keep `PORT=3001` and in-container healthcheck `<http://localhost:3001/api/health`> unchanged.

In `modelink-press/server/index.JS`: default `PORT` for host-run dev server to `20140` (e.g. `process.env.PORT || 20140`) so native `npm run dev:server` / `npm start` aligns with allocated host port; update dev CORS origins `<http://localhost:8080`/`5173`> lines unchanged, and add/update any localhost origin/host assumptions tied to the app port if present (e.g. healthcheck host allowance comment mentioning `localhost:3001`).

In `modelink-press/vite.config.TS`: set dev proxy target to `<http://localhost:20140`.>

In `modelink-press/Dockerfile`: keep `EXPOSE 3001` and in-container healthcheck command targeting `<http://localhost:3001/api/health`> unchanged (host mapping handles external port).

In `modelink-press/README.md` and `modelink-press/scripts/security-smoke.mjs`: update host-facing port references (`3001` as host-access/dev port) to `20140` where they refer to accessing the app from the developer host.



-   [ ] **Step 2: Verify modelink-press mappings**

Run:


-   `rg -n "20140" modelink-press/Docker-compose.yml modelink-press/server/index.JS modelink-press/vite.config.TS modelink-press/README.md modelink-press/scripts/security-smoke.mjs`


-   `rg -n '"3001:3001"|target: "<http://localhost:3001"|PORT> \|\| 3001' modelink-press/Docker-compose.yml modelink-press/vite.config.TS modelink-press/server/index.JS` returns no matches (except intentional internal/container references if any remain appropriately).

Expected: host publish/proxy/default host port moved to `20140`; container-internal `3001` preserved where required.



-   [ ] **Step 3: Commit**

```Bash
cd /home/deon/dev/GitHub/modelink-press
git add Docker-compose.yml server/index.JS vite.config.TS Dockerfile README.md scripts/security-smoke.mjs
git commit -m "chore(dev): remap local host port to allocated block"

```text

### Task 4: Remediate `spectre-suite` monitoring host ports and host-facing defaults

**Files:**


-   Modify: `spectre-suite/Docker-compose.monitoring.yml`


-   Modify: `spectre-suite/spectre/monitoring/Docker-compose.monitoring.yml`


-   Modify: `spectre-suite/README.md`


-   Modify (if present/referenced): `spectre-suite/docs/` and dashboard/monitoring docs mentioning old host ports/URLs


-   Test/verify: grep/compose checks

**Interfaces:**


-   Consumes: spec targets for `spectre-suite` (`20160` dashboard, `20161` Prometheus, `20162` Alertmanager, `20163` Grafana, `20164` node-exporter, `20165` cAdvisor, `20166` Redis-exporter, `20167` postgres-exporter, `20168` blackbox-exporter).


-   Produces: monitoring compose host publishes and host-facing default URLs use `20160-20168`; container-internal ports and inter-container service names/targets unchanged.



-   [ ] **Step 1: Update compose host publishes and host-facing URLs**

In both `spectre-suite/Docker-compose.monitoring.yml` and `spectre-suite/spectre/monitoring/Docker-compose.monitoring.yml` update host mappings:


-   Prometheus: `"127.0.0.1:20161:9090"`


-   Grafana: `"127.0.0.1:20163:3000"`


-   alertmanager: `"127.0.0.1:20162:9093"`


-   node-exporter: `"127.0.0.1:20164:9100"`


-   cadvisor: `"127.0.0.1:20165:8080"`


-   Redis-exporter: `"127.0.0.1:20166:9121"`


-   postgres-exporter: `"127.0.0.1:20167:9187"`


-   blackbox-exporter: `"127.0.0.1:20168:9115"`


-   web-dashboard: `"127.0.0.1:20160:80"`

Update host-facing URL defaults/args in compose:


-   Grafana `GF_SERVER_ROOT_URL` default `${GRAFANA_ROOT_URL:-<http://localhost:20160/Grafana/}`>


-   Alertmanager `--web.external-url=<http://localhost:20162/alertmanager/`>

Keep relative route-prefix flags, container-internal ports, scrape/service targets, and exporter-to-data-service links unchanged.



-   [ ] **Step 2: Update local-dev docs**

Update `spectre-suite/README.md` and relevant docs to reference the new host ports/URLs for local access (dashboard `<http://localhost:20160`,> Grafana via dashboard proxy or direct as documented, Prometheus/Alertmanager/exporters on `20161-20168`) where they describe developer-host access.



-   [ ] **Step 3: Verify spectre-suite mappings**

Run:


-   `diff -u <(rg -n "2016[0-8]" spectre-suite/Docker-compose.monitoring.yml) <(rg -n "2016[0-8]" spectre-suite/spectre/monitoring/Docker-compose.monitoring.yml)` (or equivalent) to confirm both files carry the new host ports/URLs.


-   `rg -n "127\.0\.0\.1:9090:9090|127\.0\.0\.1:3002:3000|127\.0\.0\.1:9093:9093|127\.0\.0\.1:9100:9100|127\.0\.0\.1:8080:8080|127\.0\.0\.1:9121:9121|127\.0\.0\.1:9187:9187|127\.0\.0\.1:9115:9115|127\.0\.0\.1:8081:80|localhost:8081/Grafana|localhost:9093/alertmanager" spectre-suite/Docker-compose.monitoring.yml spectre-suite/spectre/monitoring/Docker-compose.monitoring.yml` returns no matches.

Expected: both monitoring compose variants aligned to `20160-20168`; old collision host bindings/URLs removed.



-   [ ] **Step 4: Commit**

```Bash
cd /home/deon/dev/GitHub/spectre-suite
git add Docker-compose.monitoring.yml spectre/monitoring/Docker-compose.monitoring.yml README.md
git add -u docs  # if local-dev docs updated
git commit -m "chore(monitoring): remap local host ports to allocated block"

```text

### Task 5: Final cross-project verification and handoff

**Files:**


-   Read: `docs/dev-port-allocation.md` (reference)


-   Modify: `docs/dev-port-allocation.md` (optional changelog note only if needed)

**Interfaces:**


-   Consumes: completed Tasks 1-4.


-   Produces: confirmed non-colliding host-port remaps across all four projects; summary for user.



-   [ ] **Step 1: Cross-check against registry**

Run targeted checks confirming no old collision host publishes remain in remediated composes and that new targets appear:


-   `rg -n "127\.0\.0\.1:3000:|127\.0\.0\.1:8000:8000|127\.0\.0\.1:6379:6379|127\.0\.0\.1:9000:9000|127\.0\.0\.1:9001:9001|127\.0\.0\.1:15432:5432|127\.0\.0\.1:16379:6379|127\.0\.0\.1:9090:9090|127\.0\.0\.1:3002:3000|127\.0\.0\.1:9093:9093|127\.0\.0\.1:9100:9100|127\.0\.0\.1:8080:8080|127\.0\.0\.1:8081:80|\"3001:3001\"" anomaly PIIS modelink-press spectre-suite`

Expected: no matches in the remediated compose/config files (aside from unrelated contexts, if any — investigate and resolve).



-   [ ] **Step 2: Report outcome**

Summarize per-project commits/changes, the new host ports now in use, any intentionally unchanged internal ports, and note that developers with existing local `.env` overrides may need to update their personal env values to the new host ports.
