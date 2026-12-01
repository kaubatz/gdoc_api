# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

`gdoc-api` is a Go REST API (Fiber v2 + GORM + PostgreSQL) for managing documents tied to companies (`Empresa`) and buildings (`Imóvel`). Domain text, user-facing error messages, README and commit messages are in Portuguese; Go identifiers are in English.

## Specification

`docs/spec.md` is the target technical spec (in Portuguese) and the source of truth for features, endpoints, data model, and business rules. Read the relevant section before implementing anything. Rules from the spec (§24) that apply to working here:

- Many items are marked as **proposals** (complementary fields, permission matrix, document states, envelopes, storage strategy). Don't treat them as approved; §23 lists the decisions still open. Ask before locking one in (e.g. in a migration).
- Check for differences between the DER, the forms and the spec before generating migrations. Don't add endpoints or fields outside the spec without a reason.
- Work in small, testable phases (§22). Don't call a feature done without matching tests, and report real test output.
- Update OpenAPI and README along with any contract change.

The current code predates the spec and differs from it in several ways. Don't "fix" these silently; align with the spec deliberately:

| Topic | Current code | Spec |
|---|---|---|
| Routes | `/user`, `/company`, `/building`, `/document/type`, `/document`, no prefix | `/api/v1/...` with Portuguese resource names (`/empresas`, `/imoveis`, `/tipos-documento`, `/documentos`) |
| JSON fields | PascalCase (no `json` tags) | `snake_case`; `{data}` / `{data, pagination}` / `{error:{code,message,details,request_id}}` envelopes (§5) |
| Document owner | DB enforces exactly one of `id_empresa` / `id_imovel` (`ck_documento_alvo_unico`); no API-level validation yet | also validated in the API; type category must match the owner |
| Document dates | only DER columns `dt_entrega`, `dt_renovacao` | adds `dt_vencimento` (+ optional `dt_regularizacao`) as proposals. Don't treat these as interchangeable |
| `id_usuario` | sent by the client in the body | taken from the authenticated user |
| Password | column is `senha_hash`, but nothing hashes yet | Argon2id/bcrypt hash on register |
| Config | `POSTGRES_CONNECTION_STRING`, port 3000 (3001 in compose) | suggested `DATABASE_URL`, `APP_PORT=8080`, etc. (§20, a proposal) |

## Commands

```bash
docker compose up -d --build   # Postgres 16 + API on :3000; migrations run on API start
docker compose down -v         # stop and wipe the DB volume
go run main.go                 # run the API locally (needs env vars below and a reachable Postgres)
go build ./...          # build
go vet ./...            # static checks
go test ./...           # run tests (none exist yet)
go test ./src/service -run TestName   # run a single test
```

Required environment (loaded from `.env` by the VS Code launch config in `.vscode/launch.json`; `go run` does not read `.env` itself):

- `POSTGRES_CONNECTION_STRING` — GORM postgres DSN
- `ENABLE_MIGRATIONS` — optional, defaults to `true`; `false` skips migrations
- `AUTH_TOKEN_SECRET` — required: JWT signing secret (compose has a dev-only default)
- `AUTH_TOKEN_TTL_MINUTES` — optional: token lifetime in minutes, default 30
- `MAIL_TOKEN` / `MAIL_MAILBOX_ID` / `MAIL_DISPLAY_NAME` (default `GDoc App`) — optional: Hostinger Mail API token and sender mailbox id for deadline alerts. Without `MAIL_TOKEN` the API starts and alerts are off; with it, `MAIL_MAILBOX_ID` is required
- `ALERT_DAYS_BEFORE` — optional: reminder lead times in days, default `30,7,1`
- `STORAGE_LOCAL_PATH` — optional: folder for uploaded PDFs, default `./var/documents`; the image sets `/data/documentos` (a volume)
- `MAX_UPLOAD_SIZE_MB` — optional, default 20: Fiber `BodyLimit` for every request (over it → 413)
- `POSTGRES_PORT` — compose only: host port for Postgres (default 5432; use another if 5432 is taken locally)

See `.env.example`. In compose, the API's connection string is built from `POSTGRES_USER/PASSWORD/DB`.

Example request (from README):

```bash
curl -X POST http://localhost:3000/document/type -H 'Content-Type: application/json' \
  -d '{"Description": "ART", "Type": "Imóvel", "IdUser": 1}'
```

## Architecture

Layered: **controller → service → repository → GORM**, all under `src/`. Every entity (User, Company, Building, DocumentType, Document) has full CRUD at `/user`, `/company`, `/building`, `/document/type` and `/document`. The contract for the frontend is in `docs/apiguide.md`.

- `main.go` → `api.Init()` (`src/cmd/api/api.go`) creates the Fiber app with CORS (`CORS_ALLOWED_ORIGINS`), and `Routes()` opens the DB and wires everything by hand: `repository.NewXRepository(db)` → `service.NewXService(repo)` → `controller.NewXController(svc)`, then registers each route explicitly (`app.Post("/user", userController.Post)` ...). `/document/type` routes must be registered before `/document/:id`, or `:id` captures "type".
- `src/cmd/api/controller/` — one explicit controller per entity (`XController` with `Post/GetAll/GetById/Put/Delete`). Don't introduce a generic controller; the user rejected that abstraction. The request body is bound directly to the model. Success: POST `201` + object, PUT re-reads and returns `200` + object, DELETE `204`.
- `src/cmd/api/controller/errors.go` — `sendError` is the single place that maps errors to HTTP. `service.ValidationError` → 400, `service.ConflictError` → 409, `gorm.ErrRecordNotFound` → 404, and Postgres codes: 23505 → 409, 23503 → 422 (409 on DELETE), 23514/22001 → 400. Anything else → 500, which is logged and returns a generic message. Error bodies are a JSON string. Per-constraint messages go in `constraintMessages`.
- `POST /auth/login` (`AuthController` → `AuthService.Login`) checks the bcrypt hash and returns `{Token, ExpiresAt, User}`. The token is an HS256 JWT with claims `sub` = user id, `email`, `nivel`, `iss` = `gdoc-api` and `exp`. An unknown e-mail still runs a bcrypt compare against a dummy hash, so response time doesn't reveal which e-mails exist. `service.UnauthorizedError` → 401. No route validates the token yet.
- Document file (spec §11, PDF only): `POST`/`PUT /document` take JSON or multipart (same fields + optional `file`; the front sends multipart). Multipart is parsed field by field in `parseDocument` because Fiber's form decoder turns empty values into `0`/`0001-01-01` and uses `time.Time` RFC 3339 for `model.Date`; a rejected file on POST deletes the just-created document. The PDF can also go alone to `POST /document/:id/file` and is read at `GET /document/:id/file` (inline, `?download=true` → attachment, `nosniff`). `src/infra/storage/local.go` stores it on disk (`STORAGE_LOCAL_PATH`; a Docker volume at `/data/documentos` in compose and on the VPS) under a server-generated key `{id}-{random}.pdf`, kept in `documento.caminho_arquivo` (migration 000006; Google Drive was removed in 000004). The key is `json:"-"`; responses expose only `HasFile`. PDF is checked by content (`http.DetectContentType`), not by name. Replace = write new file → update column → delete old; `DocumentRepository.Update` omits `caminho_arquivo`, so PUT never touches it. Deleting the document deletes the file.
- Deadline alerts (spec §12): `startAlerts` in `api.go` runs `AlertService.Run` on startup and then every hour, only if `MAIL_TOKEN` is set. `documento.dt_entrega` is the deadline (the user decided this; it is not the spec's proposed `dt_vencimento`). The recipient is the document's `usuario.email`. Per document, the alert is the smallest `ALERT_DAYS_BEFORE` milestone already reached (`D-7`...), or `VENCIDO` for deadlines passed at most 7 days ago. "Today" is the date in `America/Sao_Paulo` (`time/tzdata` is embedded). `alerta_envio` (migration 000005, `ON DELETE CASCADE` from `documento`) holds one row per document/deadline/type/recipient: `AlertRepository.Claim` inserts it, or reopens a `FALHA` row with fewer than 3 attempts, in one `INSERT ... ON CONFLICT` statement, so the same alert never goes out twice; `Finish` records `ENVIADO` or `FALHA` + error. The mailer is `src/infra/mail/hostinger.go`: a JSON `POST https://api.mail.hostinger.com/api/v1/mailboxes/{MAIL_MAILBOX_ID}/send` with a Bearer token, text plus the HTML from `src/service/alert_email.html` (embedded `html/template`, dark layout matching the front dashboard; badge bands: Vencido < 0, Urgente ≤ 7, Atenção 8–15, Em dia > 15 days); a non-2xx response is an error.
- `src/service/` — one service per entity with the business rules: normalization, required fields, CNPJ/UF/CEP validation (`src/utils/validation.go`), bcrypt for `User.Password`, and the document rules (exactly one target, type category must match the target). `Post` resets `Id`/`CreatedAt`; `Update` sets `Id` from the path.
- `src/infra/repository/base_repository.go` — generic `BaseRepository[T]` embedded by each entity repository. `Update` is a full replace (`Select("*")`, omitting `id`, `dt_cadastro`, associations and any extra columns passed in), and `Update`/`Delete` return `gorm.ErrRecordNotFound` when 0 rows are affected.
- `src/model/` — GORM entities. FKs are `IdX` fields plus an association struct tagged `json:"-"`. `model.Date` is a DATE ↔ `"AAAA-MM-DD"` JSON type. `User.Password` is input-only (`gorm:"-"`); `PasswordHash` is never serialized.
- `src/utils/enum.go` — `DocumentType.Type` values (`EMPRESA`, `IMOVEL`).
- `api/openapi.yaml` — OpenAPI 3 spec of the current contract, embedded via `api/openapi.go` and served at `/openapi.yaml`, with Swagger UI at `/swagger`. Update it and `docs/apiguide.md` with every contract change.
- `src/di/` is an empty package.

## Migrations

The schema lives in versioned SQL scripts in `migrations/` (golang-migrate, `NNNNNN_name.up.sql` / `.down.sql`). They're embedded into the binary (`migrations/migrations.go`) and applied by `database.Init` on startup, over a dedicated `*sql.DB` (the migrate driver's `Close` closes the DB it's given). The applied version is tracked in `schema_migrations`. GORM `AutoMigrate` is **not** used.

- Schema changes = a new numbered migration; never edit one that has already been applied.
- Tables and columns follow the DER in Portuguese (`usuario`, `empresa`, `imovel`, `tipo_documento`, `documento`, plus `alerta_envio` from spec §12.3) with `BIGINT` identity IDs. Go models keep English field names and map them with `gorm:"column:..."` plus `TableName()`. Keep models and migrations in sync by hand.
- Nullable columns are pointer fields in the models.
- `tipo_documento.tipo` has a CHECK for `EMPRESA`/`IMOVEL` (`src/utils/enum.go`). FKs are `ON DELETE RESTRICT`, except `alerta_envio.id_documento` (`CASCADE`).
- Spec "complementos recomendados" (`ativo`, `dt_vencimento`, `deleted_at`, file metadata, etc.) are intentionally not in the schema yet.

## Gotchas

- There's no Fiber `recover` middleware, so a panic in a handler kills the process.
- Lists aren't paginated or filtered yet. Login exists, but no route requires the token yet, and `IdUser` still comes in the request body.
- Services depend on concrete repositories, so they can only be tested against a real database. `go test ./...` covers `src/utils`, token generation, alert selection/e-mail text in `src/service` and `ALERT_DAYS_BEFORE` parsing in `src/cmd/api`. The alert SQL and the Hostinger API call have no automated test.
