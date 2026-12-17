# AGENTS.md

## Project overview

GPT-Backend is an early-stage Go HTTP backend for agents, locations, frames, and relations. The module path is `github.com/gpt-backend`. It uses the standard library's `net/http` package, GORM, SQLite through `github.com/glebarez/sqlite`, and Swaggo for OpenAPI documentation and Swagger UI.

The application starts in `main.go`, serves the API on `:8080`, serves Swagger UI on `:8086`, and writes to `main.db` by default. `NewServer`, `NewSwaggerServer`, and `NewMux` in `server.go` construct the HTTP servers and their dependencies. Swagger UI is available at `/swagger/index.html`, with the OpenAPI document at `/swagger/doc.json`. Passing a nil database filename to `database.NewDatabase` selects a shared in-memory SQLite database.

The code is still scaffolding. Repositories and services provide basic CRUD operations for all four models, with CRUD tests beside them. All four model handlers implement create, partial update, get-by-ID, and delete-by-ID behavior. Create returns 201 without a body, update and delete return 204 without a body, and get returns 200 with a response DTO as JSON. All four models are wired into `NewMux`, and `RegisterAgentMux`, `RegisterFrameMux`, `RegisterRelationMux`, and `RegisterLocationMux` expose their CRUD routes on the shared HTTP mux. `database.NewDatabase` runs GORM `AutoMigrate` for all four models after opening SQLite. Treat stubs as incomplete rather than evidence of working behavior, and complete the layers needed by each task.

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
- `server.go`: API and Swagger HTTP server construction, dependency wiring, routes, and timeouts.
- `server_test.go`: Swagger UI and OpenAPI document tests, including coverage of every API route and DTO schema.
- `docs/`: Swaggo-generated OpenAPI JSON, YAML, and Go registration code; regenerate rather than editing manually.
- `database/`: GORM/SQLite connection setup.
- `models/`: GORM persistence models for agents, locations, frames, and relations.
- `dto/`: request and response types plus conversions to and from models.
- `repositories/`: persistence operations backed by `*gorm.DB`.
- `services/`: domain operations between handlers and repositories.
- `handlers/`: HTTP request decoding, response encoding, validation, and status handling.
- `routes/`: endpoint registration on `http.ServeMux`.
- `Dockerfile`: multi-stage static build and unprivileged Alpine runtime.
- `compose.yaml`: container configuration with a persistent `/data` volume.
- `.github/workflows/fulltest.yml`: Push-triggered full validation workflow covering formatting, builds, tests, static analysis, and Docker E2E tests.
- `e2e/container_test.go`: Docker-backed end-to-end tests behind the `e2e` build tag; `TestMain` builds and starts an isolated container before running HTTP CRUD and Swagger document tests.

When adding an entity operation, implement the appropriate DTO, repository, service, handler, and route responsibilities, then wire its dependencies explicitly in `server.go`. Do not introduce package-level mutable dependencies.

## Go conventions

- Use the Go version declared in `go.mod`.
- Follow idiomatic Go and group imports into standard-library and third-party/project sections.
- Accept dependencies through constructors. Prefer descriptive method names without redundant type names such as `CreateAgentService` on `AgentService`.
- Pass `context.Context` through request-driven service and repository operations when adding or refactoring them.
- Return and handle errors at every layer. Do not discard errors from database initialization, GORM operations, JSON encoding, or JSON decoding.
- Keep dependency additions minimal and update `go.mod` and `go.sum` only with Go module commands.
- Do not commit environment files, SQLite databases, coverage output, test binaries, or built application binaries.

## DTOs and models

- Keep transport DTOs separate from GORM models. Use explicit JSON field names and convert between DTOs and models in `dto`.
- Create DTOs carry values for new records. Update DTOs use pointers so omitted fields can be distinguished from explicit zero values or empty slices; preserve that behavior when extending partial updates.
- Response DTOs expose the intended HTTP representation rather than returning persistence models by default.
- Agent records include the unsigned integer `StartPos`, exposed as `startPos` in create, update, and response DTOs. Its update DTO field is a `*uint` so omitted values remain unchanged while explicit zero values are applied.
- Be deliberate about slices and relationships. The existing `[]uint` fields on `Agent` and `Location` use GORM's `serializer:json` tag for SQLite persistence; preserve that strategy or deliberately replace it with an association model. New slice and relationship fields also need an explicit persistence strategy.
- Configure GORM migrations or other schema initialization deliberately. `database.NewDatabase` currently calls `AutoMigrate` for every domain model; do not assume a bare `gorm.Open` elsewhere in the codebase creates tables.
- The former `Space` model is now `Location`, persisted in the `locations` table; `Frame.Location` and its JSON field are `location`. This was a clean-break rename with no data migration, compatibility aliases, or `/space` routes. Existing SQLite files retain the unused `spaces` table and `frames.space` column; do not assume `AutoMigrate` renames or removes old schema.

## Handlers and routes

- Each model handler exposes exported `CreateHandler`, `UpdateHandler`, `GetOneByIdHandler`, and `DeleteOneByIdHandler` methods so the `routes` package can register them. Create and update decode their respective DTOs; update fetches the existing model before applying pointer-based partial updates. Get and delete parse a nonzero unsigned ID with `r.PathValue("id")`, and delete checks existence before deleting.
- Successful creates return 201, successful updates and deletes return 204, and successful gets return 200 with a response DTO serialized as JSON. Create, update, and delete do not return JSON bodies.
- Handler helpers reject malformed JSON and extra JSON values with 400, reject missing, invalid, or zero IDs with 400, map `gorm.ErrRecordNotFound` to 404, and map other service or response-encoding failures to 500.
- Write HTTP handlers with the signature `func(w http.ResponseWriter, r *http.Request)` or an equivalent method signature.
- Decode JSON request bodies into the appropriate DTO and reject malformed JSON or validation failures with HTTP 400. Avoid accepting multiple JSON values or an unexpectedly large body without a deliberate policy.
- Set JSON response content types, choose explicit status codes, and check encoding errors where possible.
- Translate service and repository failures into suitable HTTP responses without exposing internal errors or secrets.
- Keep path parsing, transport validation, and response formatting in handlers. Keep persistence out of handlers.
- Register routes centrally through the `routes` package and the server dependency-wiring path. Each `Register<Model>Mux` function registers `GET /<model>/{id}`, `POST /<model>`, `PATCH /<model>/{id}`, and `DELETE /<model>/{id}` using singular model path segments (`agent`, `frame`, `relation`, and `location`).
- Keep Swaggo annotations on every model handler synchronized with its route, DTOs, and status codes. Run `make docs` after changing API annotations or DTO schemas, and commit the regenerated `docs/` files.

## Services and repositories

- Services own domain behavior and coordinate repository calls. They should accept dependencies, propagate errors, and avoid HTTP-specific concerns.
- Each model service exposes `CreateOne`, `UpdateOne`, `DeleteOneById`, and `GetOneById`, returning repository outputs and errors directly. Service `CreateOne` currently delegates to repository `InsertOne`; keep this intentional naming difference until the repository creation methods are renamed to `CreateOne`.
- Repositories own GORM operations and return their errors. Do not ignore `Create`, query, update, delete, or migration errors.
- Each model repository exposes `InsertOne`, `UpdateOne`, `DeleteOneById`, and `GetOneById`. Insert and update methods accept model pointers and return errors; delete accepts a `uint` ID and returns an error; get returns a model pointer and an error. Updates use GORM `Save`, and deletes honor the soft-delete behavior inherited from `gorm.Model`.
- Use request contexts for database operations and avoid shared mutable repository state beyond the configured database handle.
- Check existence and affected-row semantics deliberately for read, update, and delete operations so missing records can become appropriate domain or HTTP errors.

## Testing

- Add meaningful tests with each behavior change and cover both successful operations and failures.
- Place unit, HTTP, and cross-layer integration tests beside the package they exercise.
- Use table-driven tests for validation, success, not-found, malformed-input, and propagated-error cases where relevant.
- Test HTTP behavior with `net/http/httptest`, including methods, paths, status codes, content types, and response bodies.
- Use isolated or shared in-memory SQLite databases for tests, initialize the required schema, and never depend on a developer's `main.db`.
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
- If there are no staged changes, report that fact and do not create an empty commit.

### Message format

Use [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/) with the format `<type>[optional scope]: <description>`, such as `feat(agents): add create endpoint` or `fix(database): handle connection errors`.

- Use a concise imperative description without a trailing period.
- Keep each commit focused on one logical change and include the corresponding `AGENTS.md` update.
- Mark breaking changes with `!` after the type or scope and add a `BREAKING CHANGE:` footer describing the impact and required migration.
