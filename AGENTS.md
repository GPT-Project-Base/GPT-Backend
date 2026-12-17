# AGENTS.md

## Project overview

GPT-Backend is a Go HTTP backend for projects, agents, locations, opinions, state records, and events. The module path is `github.com/gpt-backend`. It uses the standard library's `net/http` package, GORM, SQLite through `github.com/glebarez/sqlite`, and Swaggo for OpenAPI documentation and Swagger UI.

The application starts in `main.go`, serves the API on `:8080`, serves Swagger UI on `:8086`, and writes to `main.db` by default. `NewServer`, `NewSwaggerServer`, and `NewMux` in `server.go` construct the HTTP servers and their dependencies. `NewServer` wraps the API mux with permissive CORS headers (`Access-Control-Allow-Origin: *`, `GET, POST, PATCH, OPTIONS`, `Content-Type`) and answers `OPTIONS` preflight requests with `204`, so Swagger UI on `:8086` can call the API on `:8080`. Swagger UI is available at `/swagger/index.html`, with the OpenAPI document at `/swagger/doc.json`. Passing a nil database filename to `database.NewDatabase` selects a shared in-memory SQLite database.

The API implements the designs in `design/models.md`, `design/endpoints.md`, and `design/dto.md`. Models are `Project`, `Agent`, `Location`, `LocationState`, `Opinion`, `OpinionState`, `RelationState`, and `Event`. Collection endpoints provide batch `POST` insert and `GET` list behavior for agents, locations, location states, opinions, opinion states, and relation states. Events support single create and lookup of the first matching layer. Project endpoints insert/get initial nested data and insert/get state data. Successful POST requests and `PATCH /event` return `201` without a body. Malformed JSON/extra JSON values return `400`. Failed inserts, including failed nested project inserts, roll back the operation and return `400`. Collection GET requests return `200 []` when empty; singular GET requests return `404` when no row matches. Other GET failures return `500`.

`database.NewDatabase` runs GORM `AutoMigrate` for all eight models after opening SQLite. All model handlers are wired explicitly in `NewMux`. On startup, `NewMux` seeds events for layers `engine` and `visualizer` with status `NOT DONE` when no event for that layer exists, so repeated startups do not create duplicates.

## Keep this document current

- **Update `AGENTS.md` with every project change.** Include the documentation update in the same task and commit as the change; do not defer it or leave it for a later cleanup.
- Before finishing any task, review this document against the resulting code and update descriptions of the architecture, implemented behavior, endpoints, project structure, commands, tests, conventions, or workflows affected by the change.
- Keep this file grounded in the current files on disk. Do not describe planned or stubbed behavior as implemented, and remove guidance that no longer applies.
- This requirement also applies to documentation-only and small changes. When no existing section needs a wording change, still review the document and record any new relevant project information here.
- Keep `README.md` consistent with the project as well. Whenever a change invalidates its instructions—including prerequisites, Compose commands, service names, ports, endpoints, persistence, startup, shutdown, or cleanup—update `README.md` in the same task and commit.

## Communication and prompt quality

- Ask clarifying questions as soon as ambiguities arise during execution, especially when they could affect scope, behavior, APIs, data handling, compatibility, or tests. Do not wait until the task is complete, and do not silently guess when the answer requires a user decision.
- Make clarifying questions specific and actionable. When useful, present the viable interpretations or options and explain the trade-offs briefly.
- Give brief, constructive feedback on the quality of each task prompt. Identify missing context, unclear goals or acceptance criteria, conflicting requirements, and overly broad scope, then suggest concrete improvements or example wording.
- If a prompt is already clear and actionable, say so briefly rather than inventing criticism. Keep prompt feedback separate from implementation details and do not let it block an otherwise unambiguous task.

## Development workflow

1. Create and switch to a new Git branch for every newly prompted task. Choose a concise, descriptive branch name based on the task so its purpose is clear from the project history.
2. Inspect the current implementation and tests before changing code. Existing stubs may be incomplete or incorrect.
3. Keep each change focused and preserve exported APIs unless the task requires an API change.
4. Follow the layering and error-handling rules below. Do not move database or domain logic into HTTP handlers for convenience.
5. Run `gofmt` on every modified Go file.
6. Before finishing, run `go build ./...` and `go test -v ./...`; these are the same package patterns used by CI.
7. Review and update `AGENTS.md` as required above.
8. After completing the task, follow the commit approval workflow below for the current staged changes.

## Project structure

- `README.md`: Local Docker Compose setup, lifecycle commands, endpoint overview, and data-reset instructions.
- `main.go`: process entry point, API and Swagger server startup, and default SQLite filename.
- `server.go`: API and Swagger HTTP server construction, startup event seeding, dependency wiring, routes, and timeouts.
- `server_test.go`: Swagger UI and OpenAPI document tests, including coverage of every API route and DTO schema.
- `docs/`: Swaggo-generated OpenAPI JSON, YAML, and Go registration code; regenerate rather than editing manually.
- `design/`: Source design documents for models, DTOs, endpoints, architecture, and tech stack.
- `database/`: GORM/SQLite connection setup.
- `models/`: GORM persistence models for projects, agents, locations, location states, opinions, opinion states, relation states, and events.
- `dto/`: request and response DTOs plus conversions to and from models.
- `repositories/`: GORM persistence operations backed by `*gorm.DB`.
- `services/`: domain operations between handlers and repositories.
- `handlers/`: HTTP request decoding, response encoding, validation, and status handling.
- `routes/`: endpoint registration on `http.ServeMux`.
- `Dockerfile`: multi-stage static build and unprivileged Alpine runtime.
- `compose.yaml`: container configuration with a persistent `/data` volume.
- `.github/workflows/fulltest.yml`: Push-triggered full validation workflow covering formatting, builds, tests, static analysis, and Docker E2E tests.
- `e2e/container_test.go`: Docker-backed end-to-end tests behind the `e2e` build tag; `TestMain` builds and starts an isolated container before running HTTP API and Swagger document tests.

When adding an entity operation, implement the appropriate DTO, repository, service, handler, and route responsibilities, then wire its dependencies explicitly in `server.go`. Do not introduce package-level mutable dependencies.

## Go conventions

- Use the Go version declared in `go.mod`.
- Follow idiomatic Go and group imports into standard-library and third-party/project sections.
- Accept dependencies through constructors. Prefer descriptive method names without redundant type names such as `CreateAgentService` on `AgentService`.
- Pass `context.Context` through request-driven service and repository operations.
- Return and handle errors at every layer. Do not discard errors from database initialization, GORM operations, JSON encoding, or JSON decoding.
- Keep dependency additions minimal and update `go.mod` and `go.sum` only with Go module commands.
- Do not commit environment files, SQLite databases, coverage output, test binaries, or built application binaries.

## DTOs and models

- Keep transport DTOs separate from GORM models. Use explicit snake_case JSON field names and convert between DTOs and models in `dto`.
- DTO names follow `<Model>GetDTO` and `<Model>PostDTO`; Project DTOs are `ProjectInitGetDTO`, `ProjectInitPostDTO`, `ProjectStateGetDTO`, and `ProjectStatePostDTO`. Project DTOs have no `id`. `ProjectInitGetDTO` and `ProjectInitPostDTO` place `agents` before `opinions` and include `opinion_states`, `location_states`, and `relation_states`; `ProjectStateGetDTO` and `ProjectStatePostDTO` use `relation_states`, `opinion_states`, and `location_states`.
- GET DTOs include `id` and no other `gorm.Model` fields. POST DTOs have no `gorm.Model` fields, except `AgentPostDTO`, `LocationPostDTO`, and `OpinionPostDTO`, which include an `id` field inserted as supplied; their JSON keys are `agent_id`, `location_id`, and `opinion_id` respectively.
- All foreign-key fields in DTOs are snake_case IDs such as `agent_id`, `location_id`, `opinion_id`, `observer_id`, and `observee_id`.
- Models inherit `gorm.Model` and expose snake_case JSON tags on domain fields. Models use GORM associations for foreign keys. Explicit foreign-key ID fields (for example, `AgentID uint json:"-"`) back those associations and are hidden from model JSON.
- `Location.Links []uint` uses GORM's `serializer:json` tag for SQLite persistence.
- Do not return persistence models as HTTP responses; convert them to GET DTOs.

## Handlers and routes

- Collection model handlers expose `CreateHandler` and `GetAllHandler`. Event handlers expose `CreateHandler` and `GetByLayerHandler`. Project handlers expose `CreateProjectHandler`, `GetProjectHandler`, `CreateProjectStateHandler`, and `GetProjectStateHandler`.
- Create handlers decode the POST DTO, convert to models in the handler, call the service, return `400` on decode or insert failure, and otherwise return `201` with no body. The event create route uses `PATCH /event` with `EventPostDTO`.
- Collection GET handlers return `200` with a JSON DTO slice, using an empty slice for no rows. Singular GET handlers map `gorm.ErrRecordNotFound` to `404`; other service/encoding failures map to `500`. Event lookup reads a non-empty `layername` path value; invalid/missing values return `400`.
- Handler helpers reject malformed JSON and extra JSON values with `400`.
- Set JSON response content types, choose explicit status codes, and check encoding errors where possible.
- Translate service and repository failures into suitable HTTP responses without exposing internal errors or secrets.
- Keep path parsing, transport validation, and response formatting in handlers. Keep persistence out of handlers.
- Register routes centrally through the `routes` package and wire them in `NewMux`:
  - `GET/POST /project` and `GET/POST /project/state`
  - `GET/POST /agent`
  - `GET/POST /location` and `GET/POST /location/state`
  - `GET/POST /opinion` and `GET/POST /opinion/state`
  - `GET/POST /relation`
  - `PATCH /event` and `GET /event/{layername}`
- Keep Swaggo annotations on every handler synchronized with its route, DTOs, and status codes. Run `make docs` after changing API annotations or DTO schemas, and commit the regenerated `docs/` files.

## Services and repositories

- Services own domain behavior and coordinate repository calls. They accept dependencies through constructors, propagate errors, and avoid HTTP-specific concerns.
- Collection services expose `CreateMany` and `GetAll`. `EventService` exposes `CreateOne`, `GetFirstByLayer`, and `SeedStartupEvents`; `SeedStartupEvents` inserts the `engine` and `visualizer` events with status `NOT DONE` only when those layers are missing. `ProjectService` coordinates project initial-data and state operations; `GetState` returns `gorm.ErrRecordNotFound` when no relation, opinion, or location state rows exist.
- Repositories own GORM operations and return their errors. Simple collection repositories expose `InsertMany` and `GetAll`, ordered by `id ASC`. `EventRepo` exposes `InsertOne` and `GetFirstByLayer` (lowest `id` for an exact layer match). `ProjectRepo` exposes `GetFirst`, `InsertInit`, and `InsertState`.
- Project nested inserts use a database transaction and roll back the entire operation if any row fails. Batch inserts rely on GORM create behavior and return the insert error to the service/handler.
- Use request contexts for database operations and avoid shared mutable repository state beyond the configured database handle.

## Testing

- Add meaningful tests with each behavior change and cover both successful operations and failures.
- Place unit, HTTP, and cross-layer integration tests beside the package they exercise.
- Use table-driven tests for validation, success, empty, not-found, malformed-input, rollback, and propagated-error cases where relevant.
- Test HTTP behavior with `net/http/httptest`, including methods, paths, status codes, content types, and response bodies.
- Use isolated in-memory SQLite databases for tests, initialize the full schema, and never depend on a developer's `main.db`.
- Avoid global servers or databases that leak state between tests.
- Keep Docker-dependent end-to-end tests in `e2e/` behind the `e2e` build tag. The suite must build its own image, use an isolated uniquely named container and dynamic host ports, wait for API and Swagger HTTP readiness, and clean up Docker resources.

## Commands

```sh
go mod tidy          # Synchronize modules; run only when dependencies change
gofmt -w <files>     # Format modified Go files
go build ./...       # Build all packages
go test -v ./...     # Run all tests
go test -v ./... -run TestName
go vet ./...         # Optional static analysis
go run .             # Start the API on :8080 and Swagger UI on :8086 with main.db
make docs            # Regenerate the OpenAPI document and Swagger registration code
go test -v -tags=e2e ./e2e  # Build and run Docker-backed end-to-end tests
```

The `Makefile` provides `setup`, `docs`, `build`, `test`, and `run` targets, but some targets operate only on the root package or `main.go`. Prefer the `./...` commands above for full validation and `go run .` so all root-package files are included.

The `fulltest.yml` workflow runs on every push. It requires a clean repository-wide `gofmt -l .` check, then runs the build, standard tests, standard and E2E-tagged `go vet` checks, and the Docker E2E suite. Docker must be available when reproducing the complete workflow locally.

### Containers

See `README.md` for the full local Compose workflow, including logs, detached mode, persistence, and volume cleanup.

```sh
docker build -t gpt-backend .
docker run --rm -p 8080:8080 -p 8086:8086 -v gpt-backend-data:/data gpt-backend
# Or:
docker compose up --build
```

The image builds a static Linux binary and runs as an unprivileged user on Alpine. The container serves the API on port 8080 and Swagger UI on port 8086, and writes `main.db` under `/data`; mount a volume there to preserve data. Keep `.dockerignore` current so secrets, local databases, VCS metadata, and build artifacts stay out of the build context.

## Commits

### Post-task approval workflow

- After every completed task, inspect the current staged changes and draft an appropriate commit message in the chat.
- Present the proposed message and wait for explicit manual approval. Do not commit before receiving that approval.
- Once approved, commit the staged changes using the approved message. Do not include unrelated unstaged changes.
- After creating the approved commit, also update the local `main` branch to include the new commit (for example, by fast-forwarding or merging the task branch into `main`) so `main` stays current with approved changes.
- If there are no staged changes, report that fact and do not create an empty commit.

### Message format

Use [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/) with the format `<type>[optional scope]: <description>`, such as `feat(agents): add create endpoint` or `fix(database): handle connection errors`.

- Use a concise imperative description without a trailing period.
- Keep each commit focused on one logical change and include the corresponding `AGENTS.md` update.
- Mark breaking changes with `!` after the type or scope and add a `BREAKING CHANGE:` footer describing the impact and required migration.
