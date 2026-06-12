# module4-analysis-agent

Module 4 is the analysis agent for the DLP system. It connects directly to module 3 MySQL tables, reads `alert_logs`, and exposes query/report APIs on top of an enriched analysis view.

## Stack

- Go 1.25.0
- Hertz
- MySQL
- YAML config via `config-analysis.yaml`

## Data Integration

Module 4 is designed to work with module 3 tables in the same MySQL database:

- `alert_logs`
- `whitelist_rules`
- `false_positive_library`

Module 4 creates and manages:

- `dim_users`
- `dim_departments`
- `dim_hosts`
- `analysis_reports`
- `vw_alert_logs_enriched`

## Config

Default config file: `config-analysis.yaml`

Important settings:

- `server.port`: default `9091`
- `security.admin_token`: Bearer token for admin APIs
- `security.allow_anonymous`: only for explicit local/dev bypass; default should remain `false`
- `mysql.*`: module 3 database connection
- `analysis.view_name`: default `vw_alert_logs_enriched`
- `llm.provider`: `noop`, `ark`, or other OpenAI-compatible provider name
- `llm.base_url`
- `llm.model`
- `llm.api_key`

You can override the config path with:

```powershell
$env:CONFIG_PATH="config-analysis.yaml"
```

## Run

Use the local cache wrapper so Go downloads and cache writes stay inside the workspace:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\go-local.ps1 test ./...
powershell -ExecutionPolicy Bypass -File .\scripts\go-local.ps1 run .\cmd\server
```

Or:

```powershell
.\scripts\go-local.cmd test ./...
.\scripts\go-local.cmd run .\cmd\server
```

Containerized deployment files are included:

- `Dockerfile`
- `docker-compose.yml`
- `.env.example`

The wrapper sets:

- `GOCACHE=.\.gocache`
- `GOMODCACHE=.\.gomodcache`
- `GOFLAGS=-modcacherw`

## APIs

- `GET /healthz`
- `POST /api/analysis/query`
- `POST /api/analysis/report`
- `POST /api/analysis/report/async`
- `GET /api/analysis/reports`
- `GET /api/analysis/reports/:id`
- `GET /api/analysis/reports/:id/status`
- `GET /api/analysis/reports/:id/export?format=markdown`
- `GET /api/analysis/reports/:id/export?format=html`
- `DELETE /api/analysis/reports/:id`

All `/api/analysis/*` routes use module 3 style auth:

```text
Authorization: Bearer <admin_token>
```

If you intentionally run without auth for local debugging, set:

```text
security.allow_anonymous: true
```

or:

```powershell
$env:ANALYSIS_ALLOW_ANONYMOUS="true"
```

Optional role header:

```text
X-User-Role: admin | analyst | viewer
```

## Verification

Current baseline validation:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\go-local.ps1 test ./...
```

For real startup with environment overrides instead of committed secrets:

```powershell
$env:MYSQL_HOST="127.0.0.1"
$env:MYSQL_PORT="3306"
$env:MYSQL_USER="your-user"
$env:MYSQL_PASSWORD="your-password"
$env:MYSQL_DATABASE="dlp_agent"
$env:ANALYSIS_ADMIN_TOKEN="your-admin-token"
powershell -ExecutionPolicy Bypass -File .\scripts\go-local.ps1 run .\cmd\server
```
