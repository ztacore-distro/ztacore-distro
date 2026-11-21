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
