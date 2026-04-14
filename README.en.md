<div align="center">

# Neo Key

**Automated Digital Goods Delivery Platform**

[简体中文](README.md) | English

![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-1.12-009688)
![GORM](https://img.shields.io/badge/GORM-1.31-4455ff)
![Next.js](https://img.shields.io/badge/Next.js-16-black?logo=next.js)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-14+-336791?logo=postgresql&logoColor=white)

</div>

## Status

The repository now uses `apps/api-go` as the active backend. The legacy Java / Spring Boot backend has been removed from the working tree.

Audit result:

- `74` Java controller endpoints vs `74` Go router endpoints
- `19` Java entities vs `19` Go model structs
- Maintenance mode, JWT, rate limiting, Turnstile, webhook filtering, seeding, and upload validation are all present in the Go implementation

## Structure

```text
neo-key/
├── apps/
│   ├── api-go/              # Go backend
│   │   └── Dockerfile       # API image build
│   └── web/                 # Next.js frontend
│       ├── Dockerfile       # Web image build
│       └── scripts/         # frontend dev/deploy scripts
├── config/
│   └── app.yaml             # Unified YAML config with Chinese comments
├── docker/
│   └── compose.prod.yml
└── scripts/
    └── package.ps1
```

## Unified Config

Application runtime config is now centralized in [config/app.yaml](config/app.yaml).

- One YAML file for the app
- Go backend auto-detects it by default
- Docker mounts the same YAML into both `api` and `web`

## Local Development

### Backend

```bash
cd apps/api-go
go run ./cmd/server
```

Optional seed:

```bash
cd apps/api-go
go run ./cmd/seed
```

### Frontend

```bash
cd apps/web
pnpm install
pnpm dev
```

## Docker

```bash
cp .env.example .env
docker compose -f docker/compose.prod.yml up -d
```

Edit:

- `config/app.yaml` for app settings
- `.env` for image tags and third-party BEPUSDT vars

## Packaging

```powershell
pwsh -File ./scripts/package.ps1
```

Output:

```text
dist/release/neo-key-windows-amd64/
```

Includes:

- `api/` Go binary with embedded frontend assets
- `config/` YAML config
- `uploads/` upload directory
- `start.ps1` / `start.sh`

## Frontend Release Shape

The frontend is now built as a static export:

- local development uses the Next.js dev server in `apps/web`
- `apps/web/Dockerfile` produces a dedicated Web container for static files plus `/api` proxying
- the packaging script exports the frontend and embeds it into the Go binary

## Verification

Validated in this repo:

- `go mod tidy`
- `go build ./...` in `apps/api-go`
- `pnpm build:embed` in `apps/web`
- `pwsh -File ./scripts/package.ps1 -SkipInstall`

## License

[MIT](LICENSE) © 2026 Pizixi
