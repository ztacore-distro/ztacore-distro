# Local Developer Host-Port Allocation Policy



-   **Date:** 2026-11-17


-   **Status:** Documentation-only registry (no application configs modified)


-   **Scope:** **Local developer host ports only** — ports bound/published on the developer machine (e.g. Docker/Compose host mappings, documented local service URLs). This policy does **not** define container-internal ports or production/public port conventions.

## Purpose

Prevent local developer host-port collisions across primary projects in `/home/deon/dev/GitHub` by assigning each project a reserved, non-overlapping host-port block and providing a current→target mapping for known conflicts.

## Rules



1.  **Bind locally:** Prefer `127.0.0.1:<host-port>:<container-port>` for local dev services unless a service must be reachable from other hosts.


2.  **One project, one block:** Each covered project owns a reserved host-port block. Do not allocate host ports inside another project’s reserved block.


3.  **Assign within the block by role:** Pick ports within your block by service role to stay predictable (e.g. web/ui, api, db, cache, object store, console, observability, misc).


4.  **Avoid privileged ports:** Do not use privileged ports `< 1024` for dev services.


5.  **Respect platform reservations:** `arcvantiq` reserves its established platform footprint (below). Standalone projects must not allocate inside `arcvantiq`-reserved ranges.


6.  **Update the registry:** When adding a service or project, update this document (inventory, block/slots, and collision/target mapping as needed) in the same change.


7.  **No config changes implied:** This is a registry/target map. Migrating existing compose/env/config files to the target ports is a separate, explicit remediation step per project.

## Reserved host-port blocks (by project)

| Project | Reserved host-port block | Suggested service slots (within block) | Notes |

| --- | ---: | --- | --- |

| `arcvantiq` (platform) | **Platform-reserved footprint (as observed/in use)** — key bands: `3000-3005`, `5432-5437`/`15432`/`25432+` (project-specific DB mappings), `5672`, `6379-6380`, `8000-8200`, `8401-8408`, `8601-8604`, `8701-8709`, `9000-9001`, `9090-9093`, `9100-9101`, `8123`, `15672`, `18001-18060`, `18100-18109`, `19600-19602`, and other `18xxx`/high service ports defined in arcvantiq composes | Per `arcvantiq/compose.YAML` and submodule composes | Mega-stack/platform owner of these ranges. Other projects must not allocate inside arcvantiq-reserved ranges. Local overrides (e.g. `Docker-compose.override.local.yml`) must also avoid collisions. |

| `anomaly` | `20100-20109` | `20100` web/ui, `20101` api, `20102` postgres, `20103` Redis, `20104` minio (S3), `20105` minio console | Standalone app stack; targets move off shared `3000/8000/5433/6379/9000/9001`. |

| `PIIS` | `20120-20129` | `20120` web/ui, `20121` api, `20122` postgres, `20123` Redis | Standalone app stack; targets move off shared `3000/8000/15432/16379`. |

| `modelink-press` | `20140-20149` | `20140` app | Standalone app; target moves off shared `3001`. |

| `spectre-suite` | `20160-20189` | `20160` dashboard, `20161` Prometheus, `20162` Alertmanager, `20163` Grafana, `20164` node-exporter, `20165` cAdvisor, `20166` Redis-exporter, `20167` postgres-exporter, `20168` blackbox-exporter, `20169+` spare | Monitoring stack; targets move off shared `3002/9090/9093/9100/8080/8081/9115/9121/9187`. |

| On-demand (other top-level projects) | `20190+` (allocate next free block) | Reserve in increments of 10 (or 20 for multi-service stacks) per project | Record new projects here before use; ensure no overlap with any reserved block/range above or arcvantiq footprint. |

**Non-overlap guarantee:** standalone blocks `20100-20109`, `20120-20129`, `20140-20149`, `20160-20189`, and future on-demand blocks starting at `20190` do not overlap each other and do not overlap the documented `arcvantiq` in-use/reserved ranges.

## Current inventory (observed local host-port bindings)

> Inventory reflects compose/configs found in the workspace (primary project locations). File references are repo-relative.

### `anomaly`


-   `anomaly/Docker-compose.yml`


  -   `127.0.0.1:5433:5432` — Postgres


  -   `127.0.0.1:6379:6379` — Redis


  -   `127.0.0.1:9000:9000`, `127.0.0.1:9001:9001` — MinIO (API/console)


-   `anomaly/Docker-compose.prod.yml`


  -   `127.0.0.1:8000:8000` — API


  -   `127.0.0.1:3000:3000` — Web

### `PIIS`


-   `PIIS/infra/compose/Docker-compose.yml`


  -   `127.0.0.1:15432:5432` — Postgres


  -   `127.0.0.1:16379:6379` — Redis


  -   `127.0.0.1:8000:8000` — API


  -   `127.0.0.1:3000:80` — Web

### `modelink-press`


-   `modelink-press/Docker-compose.yml`


  -   `3001:3001` — App

### `spectre-suite` (monitoring)


-   `spectre-suite/Docker-compose.monitoring.yml` (and `spectre-suite/spectre/monitoring/Docker-compose.monitoring.yml`)


  -   `127.0.0.1:9090:9090` — Prometheus


  -   `127.0.0.1:3002:3000` — Grafana


  -   `127.0.0.1:9093:9093` — Alertmanager


  -   `127.0.0.1:9100:9100` — node-exporter


  -   `127.0.0.1:8080:8080` — cAdvisor


  -   `127.0.0.1:9121:9121` — Redis-exporter


  -   `127.0.0.1:9187:9187` — postgres-exporter


  -   `127.0.0.1:9115:9115` — blackbox-exporter


  -   `127.0.0.1:8081:80` — Dashboard

### `arcvantiq` (platform)


-   `arcvantiq/compose.YAML` (primary; large multi-service platform). Representative/observed host bindings include:


  -   Infra/data: `127.0.0.1:15432:5432` (Postgres), `127.0.0.1:8123:8123`/`127.0.0.1:9000:9000` (ClickHouse), `127.0.0.1:6379:6379` (Redis), `127.0.0.1:9100:9000`/`127.0.0.1:9101:9001` (MinIO), `127.0.0.1:5672:5672`/`127.0.0.1:15672:15672` (RabbitMQ)


  -   core/services/UI/observability: `127.0.0.1:8000-8200` range (e.g. `8000`, `8001`, `8003-8011`, `8013-8015`, `8020`, `8030`, `8040`, `8050`, `8080`, `8100-8110`, etc.), `127.0.0.1:8401-8408` (defence band, as used), `127.0.0.1:8601-8604`, `127.0.0.1:8701-8709`, `127.0.0.1:9090:9090`, `127.0.0.1:3000-3005` (web/console/Grafana/docs variants)


  -   Vertical/domain bands (high ports): e.g. `127.0.0.1:18001-18015`, `127.0.0.1:18021-18032`, `127.0.0.1:18060`, `127.0.0.1:18100-18109`, and other `18xxx` service ports as defined in compose


-   Submodule/variant composes under `arcvantiq/modelink-*` and `arcvantiq/Docker-compose*.yml` define additional or overlapping bindings aligned to the platform scheme (treated as part of the `arcvantiq` allocation). `arcvantiq/compose.override.YAML` notes conventional host-port ownership.

### Other top-level projects (no standalone local dev host-port services identified)


-   `actions-runner-light` — CI/self-hosted runner infrastructure (not a local app dev stack; workdir checkouts excluded from primary coverage)


-   `bigwalkdoe-bigwalkdoe`, `dotfiles`, `neon-data-heist`, `obsidian-Vault`, `spectre-Docker`, `spectre-k8s`, `spectre-kde`, `studio-modelink-press` — no compose-based local dev host-port services identified in inventory


-   **Policy:** if any of these (or a new top-level project) introduces local host-port services, allocate the next free on-demand block (`20190+`), record inventory and slots in this document, and avoid all reserved ranges above.

## Collisions & current → target mapping

`arcvantiq` retains its current host ports as the platform owner of those ranges. Standalone projects migrate to their reserved blocks to avoid collisions.

| Host port (current) | Currently used by | Conflict | Target by project (within reserved block) |

| ---: | --- | --- | --- |

| `3000` | `anomaly` (web), `PIIS` (web), `arcvantiq` | cross-project | `anomaly` → `20100`; `PIIS` → `20120`; `arcvantiq` → keep `3000` |

| `3001` | `modelink-press`, `arcvantiq` (e.g. web/docs variants) | cross-project | `modelink-press` → `20140`; `arcvantiq` → keep `3001` |

| `3002` | `spectre-suite` (Grafana), `arcvantiq` | cross-project | `spectre-suite` → `20163`; `arcvantiq` → keep `3002` |

| `8000` | `anomaly` (api), `PIIS` (api), `arcvantiq` | cross-project | `anomaly` → `20101`; `PIIS` → `20121`; `arcvantiq` → keep `8000` |

| `5433` | `anomaly` (postgres dev) | potential/future | `anomaly` → `20102` (normalize into block) |

| `6379` | `anomaly` (Redis), `arcvantiq` | cross-project | `anomaly` → `20103`; `arcvantiq` → keep `6379` |

| `9000` / `9001` | `anomaly` (minio), `arcvantiq` | cross-project | `anomaly` → `20104` / `20105`; `arcvantiq` → keep `9000`/`9001` |

| `15432` | `PIIS` (postgres), `arcvantiq` | cross-project | `PIIS` → `20122`; `arcvantiq` → keep `15432` |

| `16379` | `PIIS` (Redis) | isolated today | `PIIS` → `20123` (normalize into block) |

| `9090` | `spectre-suite` (Prometheus), `arcvantiq` | cross-project | `spectre-suite` → `20161`; `arcvantiq` → keep `9090` |

| `9093` | `spectre-suite` (Alertmanager), `arcvantiq` (some stacks) | cross-project/potential | `spectre-suite` → `20162`; `arcvantiq` → keep `9093` where used |

| `9100` | `spectre-suite` (node-exporter), `arcvantiq` (MinIO host mapping in platform compose) | cross-project | `spectre-suite` → `20164`; `arcvantiq` → keep `9100` |

| `8080` | `spectre-suite` (cAdvisor), `arcvantiq` | cross-project | `spectre-suite` → `20165`; `arcvantiq` → keep `8080` |

| `8081` | `spectre-suite` (dashboard) | isolated today | `spectre-suite` → `20160` (normalize into block) |

| `9115` | `spectre-suite` (blackbox) | isolated today | `spectre-suite` → `20168` |

| `9121` | `spectre-suite` (Redis-exporter) | isolated today | `spectre-suite` → `20166` |

| `9187` | `spectre-suite` (postgres-exporter) | isolated today | `spectre-suite` → `20167` |

> **Note:** “Target” values are the registry’s recommended host ports for collision-free local dev. Applying them requires coordinated updates to each project’s compose/env/config/docs (out of scope for this document).

## Adding a new project



1.  **Choose a block:** pick the next free on-demand block starting at `20190` (use increments of 10 for small apps, 20+ for multi-service stacks) that does not overlap any reserved block or `arcvantiq` range.


2.  **Inventory:** identify all local host-port bindings (compose `ports`, local URLs/envs) and list them with file references in **Current inventory**.


3.  **Define slots:** assign service-role slots within the block in the **Reserved host-port blocks** table.


4.  **Map collisions:** if any current port collides with an existing allocation, add a row to **Collisions & current → target mapping** with the target port in the new block.


5.  **Follow rules:** bind to `127.0.0.1` where possible, avoid `<1024`, and keep this file as the single source of truth.

## Changelog



-   **2026-11-17:** Initial policy/registry created (documentation-only). Defined reserved blocks for `arcvantiq`, `anomaly`, `PIIS`, `modelink-press`, `spectre-suite`, and on-demand allocations; recorded current inventory and collision/target mapping.
