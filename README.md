# Aura

Aura is an AI-driven enterprise office product with a Go backend and a Vite React frontend.

## Workspace

- `apps/api`: Go backend using Fiber, Cobra, Viper, zerolog, Ent/Postgres persistence, Dragonfly cache, NATS, Centrifugo, and SpiceDB permission boundaries.
- `apps/web`: Vite + React + TypeScript frontend with Hero Pro / HeroUI React, Tailwind CSS, Vitest, and bilingual i18n.
- `packages/ui`: shared UI primitives and visual-effect components.
- `packages/api-client`: typed frontend API client.
- `docs/log`: local append-only session logs; Markdown logs are intentionally ignored by Git.

## Common Commands

```bash
corepack pnpm install
docker compose -f deploy/local/docker-compose.yml up -d

cd apps/api
go run ./cmd/aura migrate --config ./configs/app.example.yaml
go run ./cmd/aura serve --config ./configs/app.example.yaml

corepack pnpm --filter web dev
corepack pnpm --filter web build
corepack pnpm --filter web test
```

On this Windows machine, use `corepack pnpm` if the global `pnpm` shim is not available.

Local Mailpit UI is available at `http://127.0.0.1:8025` and receives SMTP mail on `127.0.0.1:1025`.

Local infrastructure ports:

- Postgres: `127.0.0.1:5432`
- Dragonfly: `127.0.0.1:6379`
- NATS: `127.0.0.1:4222`, monitoring on `127.0.0.1:8222`
- Centrifugo: `127.0.0.1:8000`
- SpiceDB gRPC: `127.0.0.1:50051`
- SpiceDB HTTP gateway: `127.0.0.1:8443`
- Mailpit: SMTP `127.0.0.1:1025`, UI `http://127.0.0.1:8025`

`apps/api/configs/app.example.yaml` enables the local access development API at `/api/v1/access/*` for schema bootstrap and permission smoke tests. Keep `permission.dev_http_api_enabled` disabled outside local development.

The local SpiceDB container uses its in-memory datastore for fast development startup; production deployments must configure a persistent SpiceDB datastore and run schema changes as reviewed migrations.
