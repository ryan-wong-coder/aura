# AGENTS.md

This file defines the collaboration contract for the Aura full-stack project. Every automated agent and engineer must read it before changing code, documentation, configuration, or architecture.

## Project Scope

Aura is an AI-driven enterprise office product with a Go backend and a Vite/React frontend. The product owns tenant management, identity authentication, access control, organization structure, user management, workspaces, instant messaging, document library, workflow, meetings, AI orchestration, realtime notifications, audit trails, and background jobs.

The backend uses Go and follows **functional core, imperative shell**:

- Functional core: pure business rules, domain models, policy calculations, permission decisions, state transitions, command validation, and domain event creation.
- Imperative shell: HTTP entrypoints, CLI, configuration, logging, database access, message queues, Centrifugo publishing, background workers, process lifecycle, and external system calls.

The business core must stay as side-effect-free, testable, and composable as practical. I/O, time, random values, network calls, database calls, queue operations, logging, and process signals belong in the shell or adapter layers.

## Product And Engineering Priorities

Use this priority order when tradeoffs appear:

1. Feature requirements and user experience come first. Architecture, abstractions, and tooling exist to serve real workflows, not to simplify implementation at the user's expense.
2. Code structure and maintainability are first-class requirements. Keep modules cohesive, dependencies explicit, naming precise, and repeated behavior extracted into durable components or services.
3. Development difficulty must be overcome instead of avoided. Do not leave hard parts as vague TODOs, placeholders, mock-only paths, or "future work" when they are part of the requested behavior.
4. Details matter. Empty states, error states, loading states, permissions, i18n, accessibility, realtime edge cases, and validation rules are part of the feature, not polish after the feature.

When a shortcut would degrade product behavior, user trust, internationalization quality, or long-term maintainability, choose the more complete implementation path and document any remaining risk.

## Fixed Technology Choices

Unless the user explicitly changes them, use these choices:

Backend:

- Realtime connection management: Centrifugo, as a standalone realtime service.
- Database persistence framework: Ent.
- HTTP framework: Fiber.
- Logging: zerolog, with lumberjack for optional file rotation.
- CLI: Cobra.
- Configuration management: Viper.
- Dependency injection: handwritten constructors + composition root.
- Authorization database: SpiceDB/Authzed for relationship-based permissions.
- Message queue: NATS, also used as the distributed broker handle for Centrifugo.
- Test framework: Ginkgo and Gomega.

Frontend:

- Package manager and workspace manager: pnpm.
- Frontend build/dev toolchain: Vite, `@vitejs/plugin-react`, `vite build`, `vite preview`, and Vitest.
- UI framework: React with TypeScript.
- UI component library: Hero Pro, treated in this project as HeroUI Pro / HeroUI React unless the user specifies a different library.
- Styling foundation: Tailwind CSS aligned with HeroUI.
- UI implementation rule: componentize every reusable UI element and every visual effect before using it in pages.

Do not introduce a backend DI framework. Every backend component must declare dependencies through explicit constructors, and `apps/api/internal/app` must be the only backend process-level composition root.

## Architecture Boundaries

Dependencies may only point from outer layers to inner layers:

```mermaid
flowchart TD
    WEB["apps/web: Vite + React"] --> API["apps/api: Fiber API"]
    WEB --> RTC["Centrifugo client"]
    CMD["apps/api/cmd/aura: Cobra CLI"] --> APP["apps/api/internal/app: composition root"]
    API --> APP
    APP --> CORE["apps/api/internal/core: functional core"]
    APP --> HTTP["apps/api/internal/adapter/http: Fiber"]
    APP --> DB["apps/api/internal/adapter/persistence: Ent"]
    APP --> RT["apps/api/internal/adapter/realtime: Centrifugo API"]
    APP --> MQ["apps/api/internal/adapter/mq: NATS"]
    APP --> PERM["apps/api/internal/adapter/permission: SpiceDB"]
    HTTP --> CORE
    DB --> CORE
    RT --> CORE
    MQ --> CORE
    PERM --> CORE
    APP --> PLATFORM["apps/api/internal/platform: config/log/lifecycle"]
```

Core rules:

- `apps/api/internal/core` must not import Fiber, Ent, NATS, Centrifugo SDKs, SpiceDB/Authzed SDKs, Viper, Cobra, zerolog, or lumberjack.
- HTTP handlers, database repositories, message consumers, and realtime publishers may only call commands, queries, services, or interfaces exposed by core/application boundaries.
- Interfaces are owned by their consumers. If core needs persistence, event publication, or external capabilities, define small interfaces at the core/application boundary and implement them in adapters.
- Business state changes should be expressed as command results and domain events first. The shell decides whether to persist data, publish NATS messages, publish Centrifugo messages, or record audits.
- Do not leak HTTP contexts, database entities, message payloads, or infrastructure clients into the business core.
- The frontend may call the backend API and connect to Centrifugo with backend-issued tokens. It must not talk directly to Ent, NATS, or backend internal adapters.

## Recommended Layout

Use this structure when initializing the project and when adding new modules:

```text
.
├── package.json
├── pnpm-lock.yaml
├── pnpm-workspace.yaml
├── apps/
│   ├── api/
│   │   ├── cmd/
│   │   │   └── aura/
│   │   │       └── main.go
│   │   ├── configs/
│   │   │   ├── app.example.yaml
│   │   │   └── centrifugo.example.yaml
│   │   ├── internal/
│   │   │   ├── app/
│   │   │   │   ├── app.go
│   │   │   │   ├── compose.go
│   │   │   │   ├── lifecycle.go
│   │   │   │   └── run.go
│   │   │   ├── core/
│   │   │   │   ├── shared/
│   │   │   │   ├── tenant/
│   │   │   │   ├── identity/
│   │   │   │   ├── access/
│   │   │   │   ├── organization/
│   │   │   │   ├── user/
│   │   │   │   ├── workspace/
│   │   │   │   ├── messaging/
│   │   │   │   ├── document/
│   │   │   │   ├── workflow/
│   │   │   │   ├── meeting/
│   │   │   │   ├── ai/
│   │   │   │   └── audit/
│   │   │   ├── adapter/
│   │   │   │   ├── http/
│   │   │   │   ├── persistence/
│   │   │   │   ├── realtime/
│   │   │   │   └── mq/
│   │   │   ├── ent/
│   │   │   │   └── schema/
│   │   │   └── platform/
│   │   │       ├── config/
│   │   │       ├── logging/
│   │   │       └── lifecycle/
│   │   ├── migrations/
│   │   └── test/
│   │       ├── integration/
│   │       └── e2e/
│   └── web/
│       ├── index.html
│       ├── package.json
│       ├── vite.config.ts
│       ├── tsconfig.json
│       └── src/
│           ├── main.tsx
│           ├── App.tsx
│           ├── app/
│           │   ├── providers/
│           │   ├── routes/
│           │   └── shell/
│           ├── features/
│           │   ├── auth/
│           │   ├── organization/
│           │   ├── workspace/
│           │   ├── messaging/
│           │   ├── document/
│           │   ├── workflow/
│           │   ├── meeting/
│           │   └── ai/
│           ├── components/
│           │   ├── ui/
│           │   ├── layout/
│           │   ├── feedback/
│           │   └── effects/
│           ├── lib/
│           ├── styles/
│           └── test/
├── packages/
│   ├── ui/
│   ├── api-client/
│   └── config/
└── docs/
    ├── AGENTS.zh-CN.md
    └── log/
```

Directory responsibilities:

- `apps/api/cmd/aura` only handles CLI entrypoints, command registration, config path parsing, and process exit codes.
- `apps/api/internal/app` owns the backend composition root, process assembly, dependency construction order, and lifecycle start/stop behavior.
- `apps/api/internal/core` owns business models, use cases, pure functions, policies, domain events, and port interfaces.
- `apps/api/internal/adapter/http` owns the Fiber app, routes, middleware, DTOs, and HTTP error mapping.
- `apps/api/internal/adapter/persistence` owns Ent client wrappers, repositories, transaction boundaries, and schema/migration glue.
- `apps/api/internal/adapter/realtime` owns Centrifugo tokens, channel naming, publish APIs, presence/history wrappers, and realtime adapter contracts.
- `apps/api/internal/adapter/mq` owns NATS connections, subject naming, publishers, subscribers, and worker dispatch.
- `apps/api/internal/adapter/permission` owns SpiceDB/Authzed client setup, schema writes, relationship writes, deletes, and permission checks behind core-owned ports.
- `apps/api/internal/platform` owns non-business infrastructure: configuration, logging, health checks, graceful shutdown, and process signals.
- `apps/web` owns the Vite React application.
- `apps/web/src/app` owns providers, route composition, and app shell layout.
- `apps/web/src/features` owns feature-level screens, state, API integration, and workflow-specific components.
- `apps/web/src/components` owns reusable app components; `components/effects` owns reusable visual/motion effects.
- `packages/ui` owns shared HeroUI Pro wrappers, design tokens, reusable UI primitives, and cross-app visual effects.
- `packages/api-client` owns typed API clients and DTO mapping for frontend/backend contracts.
- `packages/config` owns shared frontend tooling config where useful.

## Functional Core Rules

Core packages should expose pure functions or small services whenever possible:

- Inputs should be explicit parameters, command objects, or immutable value objects.
- Outputs should be result objects, errors, and domain events; they must not perform side effects directly.
- Time, IDs, random values, and other unstable inputs must be passed as parameters or injected through small interfaces.
- Access control, tenant isolation, workspace boundaries, and AI audit requirements must be expressed in core/application logic, not only in HTTP middleware.
- Core tests must not require databases, NATS, Centrifugo, or filesystem access.

A useful result shape for state-changing behavior is:

```go
type Result[T any] struct {
    Value  T
    Events []Event
}
```

Do not force this shape onto every function. Use it when a state change needs follow-up publication, persistence, or audit behavior in the shell.

## Domain Modularity Rules

`apps/api/internal/core` is split by bounded contexts. Each module owns its models, commands, policies, events, errors, and port interfaces. Cross-module collaboration must happen through application/use-case orchestration or domain events. One domain must not directly mutate another domain's internal state.

Recommended domain boundaries:

- `shared`: stable cross-domain value objects such as IDs, pagination, time ranges, audit actor references, tenant references, and workspace references. Do not put business workflows here.
- `tenant`: tenant lifecycle, tenant configuration, plans/quotas, tenant isolation rules, and tenant-level feature switches.
- `identity`: login identity, credentials, sessions, SSO/MFA, token issuing, and token revocation. Do not put organization relations or business permissions here.
- `access`: permission management, roles, policies, relationship-based permissions, authorization decisions, and access audit. Use cases must call access decisions explicitly; HTTP middleware only injects authentication context.
- `organization`: departments, positions, teams, membership relations, reporting lines, and organization tree changes. Do not manage login credentials here.
- `user`: user profiles, preferences, status, avatars, personal settings, and display account information. Do not model authentication sessions or organization trees here.
- `workspace`: workspaces, workspace members, workspace settings, resource ownership, and collaboration boundaries.
- `messaging`: instant-message conversations, channels, messages, read state, mentions, recalls, and message events. Online connections and push delivery belong to the Centrifugo adapter.
- `document`: document library, directories, file metadata, versions, permission entrypoints, references, and document events. Storage backends must be attached through ports.
- `workflow`: workflow definitions, instances, nodes, approvals, task assignment, state transitions, and timeout handling.
- `meeting`: meeting scheduling, participants, calendars, minutes, recording/transcript references, and meeting notification events.
- `ai`: AI tasks, model-routing intent, tool-call plans, context references, result archival, and AI audit events.
- `audit`: audit events, compliance trails, operation summaries, trace queries, and retention policies.

Recommended internal file shape for a domain module:

```text
apps/api/internal/core/<domain>/
├── model.go
├── command.go
├── service.go
├── policy.go
├── event.go
├── port.go
└── errors.go
```

Domain dependency rules:

- `identity` proves "who the actor is"; `access` decides "whether the actor may act"; `organization` describes "how the actor relates to the enterprise".
- `tenant` is the isolation root for enterprise data. Cross-tenant references are forbidden by default unless a system-level administrative use case explicitly allows them.
- `user` is separate from `identity`: profile information can change independently from credentials and session lifecycle.
- `messaging`, `document`, `workflow`, and `meeting` must always carry explicit tenant/workspace context.
- Domains may pass stable value objects, command results, and domain events to each other. They must not pass Ent entities, Fiber contexts, NATS messages, or Centrifugo payloads.
- If two domains need each other's capabilities, orchestrate through the application layer instead of creating cyclic imports.
- When adding a new domain module, first document its owned data, core invariants, emitted events, and required ports; then add adapters and APIs.

## Fiber Rules

- Fiber belongs only in the HTTP adapter.
- Routes must be grouped by API version and domain, for example `/api/v1/workspaces`.
- Handlers parse requests, call use cases, and return responses. They must not contain business rules.
- Middleware handles request IDs, tenant IDs, authentication context, log fields, panic recovery, CORS, and rate limiting.
- Do not pass `fiber.Ctx` into core.
- Keep HTTP error mapping centralized instead of hand-writing status code branches in every handler.

## Frontend Rules

The frontend is a first-class part of the Aura product, not a demo shell around the backend.

Tooling rules:

- Use pnpm for all frontend package installation, scripts, and workspace operations. Do not introduce npm, Yarn, or Bun lockfiles.
- Use the Vite toolchain end to end: Vite dev server, `@vitejs/plugin-react`, TypeScript, `vite build`, `vite preview`, and Vitest.
- Keep the root `package.json` focused on workspace orchestration; app-specific scripts belong in `apps/web/package.json`.
- Prefer `pnpm --filter web <script>` style commands when running frontend tasks from the repository root.
- Do not introduce Next.js, Remix, CRA, or another frontend framework unless the user explicitly changes the stack.

React rules:

- Build UI as small, pure, reusable components. `App.tsx` should compose providers, routes, and shell layout; it must not become a monolithic screen.
- Components receive data through props and hooks; avoid hidden module-level mutable state.
- Keep feature state close to the feature module unless it is genuinely shared application state.
- Put route-level and feature-level screens under `apps/web/src/features/<domain>`.
- Keep API access in typed clients/hooks, not inside presentational components.
- Avoid unnecessary memoization. Use memoization, deferred values, transitions, and dynamic imports only when they solve a concrete rendering or bundle problem.

HeroUI Pro rules:

- HeroUI Pro / HeroUI React is the default component system for product UI.
- Configure the HeroUI provider and Tailwind integration in `apps/web/src/app/providers` and `apps/web/src/styles`.
- Prefer HeroUI components and project-level wrappers in `packages/ui` or `apps/web/src/components/ui` before creating custom controls.
- If a HeroUI component needs project-specific variants, wrap it once as a reusable Aura component instead of scattering class overrides across screens.
- Preserve HeroUI accessibility behavior. Do not replace accessible components with custom div-based controls for visual convenience.

UI componentization rules:

- Any UI effect must be componentized before use. This includes glow, blur, reveal, skeleton, empty state, animated status, realtime badge, presence indicator, typing indicator, notification toast, command palette surface, and document/workflow visual states.
- Repeated UI must live in `components/` or `packages/ui`; repeated business workflows live in `features/<domain>/components`.
- Page files may compose components and bind data, but must not contain large one-off JSX blocks for reusable surfaces.
- Prefer stable component APIs with explicit variants over copy-pasted Tailwind classes.
- Visual effects must respect accessibility and `prefers-reduced-motion`.
- Frontend screens for domain modules should mirror backend bounded contexts where practical: auth, organization, workspace, messaging, document, workflow, meeting, and AI.

## Internationalization Rules

Aura must provide complete internationalization support from the start.

- At minimum, every user-facing product surface must fully support Simplified Chinese (`zh-CN`) and English (`en-US`).
- Do not hardcode user-facing strings in React components, backend responses, validation messages, notification payloads, or emails.
- Use stable translation keys grouped by domain and feature. Prefer typed helpers or generated key types when practical.
- Backend APIs should return stable machine-readable error codes and structured parameters; the frontend owns localized display text unless a backend-owned document or email template explicitly requires localization.
- Realtime events should carry event types, resource identifiers, and interpolation parameters, not final localized UI sentences.
- Dates, times, numbers, file sizes, relative time, plural forms, sorting, and search behavior must respect the active locale.
- UI layouts must handle longer English strings and dense Simplified Chinese labels without clipping, overlap, or awkward truncation.
- Language switching must not require a full data reset and must preserve the user's current workflow state where practical.
- New features must add both `zh-CN` and `en-US` translations in the same change. Partial language support is not complete.
- Tests or visual checks for important user flows should cover both locales when the UI text or layout changes.

## Ent Rules

- Ent schemas live in `apps/api/internal/ent/schema`, and generated code must be committed.
- Do not hand-edit Ent generated code.
- Ent clients, transactions, and query builders must not leak into core.
- Schema changes must update generated code, migrations, and relevant tests together.
- Repositories are responsible for converting between Ent entities and core models/DTOs.
- Cross-aggregate transactions must be modeled explicitly in the application/shell layer. Do not hide them in scattered repository methods.

Common generation commands should be fixed in the Makefile:

```bash
go generate ./...
go run entgo.io/ent/cmd/ent generate ./apps/api/internal/ent/schema
```

## Centrifugo Rules

- Run Centrifugo as a standalone service. The backend publishes messages through the HTTP or gRPC Server API.
- The backend owns connection tokens, subscription tokens, channel permissions, and user/tenant context.
- Do not hand-roll WebSocket connection management in Fiber unless the user explicitly asks to replace Centrifugo.
- Channel names must include tenant/workspace boundaries, for example `tenant:{tenantID}:workspace:{workspaceID}:notifications`.
- Before publishing realtime messages, verify that the event passed access-control and tenant-isolation checks.
- Presence, history, private channels, and related capabilities must be wrapped by the realtime adapter, not scattered across business code.

## SpiceDB Permission Rules

- SpiceDB is the default relationship-based authorization database for tenant, organization, user, workspace, messaging, document, workflow, meeting, and AI resources.
- `apps/api/internal/core/access` owns authorization objects, relationship commands, permission requests, errors, and the small store port. SpiceDB client types must stay in `apps/api/internal/adapter/permission`.
- Business use cases must call access decisions explicitly before protected state changes. Frontend hints are not authorization.
- Relationship object types, relations, and permissions must use stable lowercase snake_case names. Resource IDs must not contain `#` or `:`.
- The local `/api/v1/access/*` development API must only be registered when `permission.dev_http_api_enabled=true`. Production authorization should go through use cases, not public grant/revoke endpoints.
- Schema bootstrap is allowed during local development; production schema changes must be migration-like, reviewed, and reversible.

## NATS Rules

- NATS is the default internal async messaging and worker-dispatch system.
- NATS is also used as the broker configuration for scaling multiple Centrifugo instances.
- Subjects must follow a stable naming convention, for example `aura.{env}.{tenant}.{domain}.{event}`.
- Core produces domain events; it must not publish to NATS directly.
- NATS message schemas must be versioned and include at least `event_id`, `event_type`, `version`, `occurred_at`, `tenant_id`, and `trace_id`.
- Consumers must be idempotent. Duplicate messages must not produce duplicate business side effects.

## Configuration Rules

- Viper may only be used in the configuration loading layer. Business code receives strongly typed config structs.
- Configuration precedence is: defaults < config file < environment variables < CLI flags.
- Backend example config files live in `apps/api/configs/*.example.yaml`. Frontend environment examples live in `apps/web/.env.example`. Never commit real secrets.
- Environment variables use the `AURA_` prefix.
- External dependency addresses, credential paths, timeouts, retries, log levels, Centrifugo settings, and NATS settings must all be configurable.

## Logging Rules

- Use zerolog for structured logs.
- Default logs go to stdout. Production may add local rotating file output through lumberjack.
- Prefer these log fields: `request_id`, `trace_id`, `tenant_id`, `actor_id`, `workspace_id`, and `component`.
- Do not log tokens, secrets, passwords, full prompts, sensitive document content, or personal private data.
- Core must not depend on a logger. Return structured errors or events from core and let the shell log them.

## Dependency Assembly Rules

- Dependency injection uses handwritten constructors. Do not use Wire, Fx, Dig, samber/do, or runtime service locators.
- `apps/api/internal/app` is the only backend composition root. It reads config, creates infrastructure clients, constructs repositories, constructs use cases, creates the HTTP app, creates workers, and creates realtime publishers.
- Constructors must declare dependencies explicitly. They must not read global config, read environment variables, or create hidden connections.
- Interfaces are owned by consumers. Constructors should accept small interfaces and return concrete types.
- Do not pass containers, registries, factory maps, or global app objects into core, adapters, or use cases.
- Constructors should only perform lightweight object assembly and parameter validation. They must not start goroutines, listen on ports, subscribe to NATS, connect to external services, or run migrations.
- External connections, background tasks, HTTP listening, and graceful shutdown belong in explicit lifecycle runners.
- When the dependency graph becomes complex, split composition by module, for example `compose_persistence.go`, `compose_http.go`, and `compose_worker.go`, while keeping assembly handwritten.

## Cobra CLI Rules

Keep at least these command boundaries:

- `aura serve`: starts the HTTP API, workers, and required background tasks.
- `aura migrate`: runs database migrations.
- `aura worker`: starts only async consumers.
- `aura config validate`: validates the config file.
- `aura version`: prints version, commit, and build time.

Cobra commands only parse arguments and call application runners. They must not access databases, queues, or business services directly.

## Testing Rules

Tests use Ginkgo and Gomega:

- Core: pure unit tests, fast and dependency-free.
- Adapters: fake/mock ports or integration tests for Fiber, Ent, NATS, and Centrifugo wrappers.
- Integration: may depend on local services or containers, but must be isolated behind build tags or separate commands.
- End-to-end: validate critical flows such as login, workspace creation, AI task triggering, realtime notification publishing, and audit persistence.
- Internationalization: validate important user-facing flows in both `zh-CN` and `en-US` when copy, layout, validation, or notifications change.

Testing style:

- Test behavior and boundaries, not framework internals.
- Do not wait for async behavior with `time.Sleep`; use controlled clocks, Gomega `Eventually`, or explicit synchronization points.
- Every bug fix should include a test that fails before the fix and passes after it.

Common commands:

```bash
go test ./...
ginkgo -r
gofmt -s -w .
pnpm --filter web dev
pnpm --filter web build
pnpm --filter web test
```

## AI Office Domain Constraints

Enterprise office behavior must be multi-tenant and auditable by default:

- Every core object must explicitly belong to a tenant and, where applicable, a workspace.
- AI operations must be traceable by actor, input summary, model route, tool calls, output destination, and audit events.
- Long-running tasks must be recoverable, cancellable, retryable, and able to push status through Centrifugo.
- Permission checks must happen in the use-case layer. HTTP middleware only authenticates and injects coarse context.
- Documents, tasks, conversations, messages, and AI results must not be modeled as single-user-only data.

## Change Workflow

When changing the project:

1. Read this file and relevant package README/comments first.
2. Decide whether the change belongs to core, adapter, platform, or app wiring.
3. Change core behavior and tests first, then connect adapters and wiring.
4. Regenerate code when Ent schemas change.
5. Update `apps/api/configs/*.example.yaml` or `apps/web/.env.example` when configuration changes.
6. Add Ginkgo/Gomega tests for backend external behavior changes.
7. Add Vitest/component tests for frontend logic and component behavior changes.
8. Add or update `zh-CN` and `en-US` translations for every changed user-facing string.
9. Run formatting and relevant tests.

Do not perform unrelated refactors, dependency upgrades, directory moves, or configuration format changes.

## Session Logging Workflow

At the end of every conversation round or working session, create or update a Markdown log under `docs/log/`.

Rules:

- Use local time in the filename: `YYYY-MM-DD-HHMM-brief-topic.md`.
- Logs must be written in Chinese unless the user asks otherwise.
- Record the user's requests/questions, the assistant's answers or decisions, files changed, commands run, validation results, and any follow-up items.
- If the session made no file changes, still record important architecture decisions or answers.
- Treat `docs/log/` as an append-only project history. Do not delete or rewrite older logs except to correct factual mistakes in the same session.

Recommended log template:

```markdown
# YYYY-MM-DD HH:mm - Topic

## User Requests

- ...

## Answers And Decisions

- ...

## Changes Made

- ...

## Validation

- ...

## Follow-ups

- ...
```

## Documentation Rules

- `AGENTS.md` is the primary English collaboration guide.
- Keep the Chinese translation at `docs/AGENTS.zh-CN.md` in sync when this file changes.
- `docs/log/*.md` files are local session logs and are intentionally not committed; keep `docs/log/.gitkeep` so the directory exists.
- Go exported types, functions, and interfaces must have English godoc-style comments.
- Put complex business decisions in `docs/`; do not hide them only in code comments.
- When adding a module with boundaries, lifecycle, or async behavior, document those semantics in package comments or project docs.

## References

- Centrifugo: https://github.com/centrifugal/centrifugo and https://centrifugal.dev/
- Ent: https://entgo.io/
- Fiber: https://gofiber.io/
- zerolog: https://github.com/rs/zerolog
- lumberjack: https://github.com/natefinch/lumberjack
- Cobra: https://cobra.dev/
- Viper: https://github.com/spf13/viper
- SpiceDB: https://authzed.com/spicedb
- Authzed Go client: https://github.com/authzed/authzed-go
- NATS: https://nats.io/
- Ginkgo: https://onsi.github.io/ginkgo/
- Gomega: https://onsi.github.io/gomega/
- Vite: https://vite.dev/
- React: https://react.dev/
- HeroUI: https://www.heroui.com/
- pnpm: https://pnpm.io/
