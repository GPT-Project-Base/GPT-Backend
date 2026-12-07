# AGENTS.md

## Project overview

GPT-Backend is an early-stage Go HTTP backend for agents, spaces, frames, and relations. It uses the standard library's `net/http` routing, GORM for persistence, and SQLite through `github.com/glebarez/sqlite`. The application entry point is `main.go`; the default server listens on `:8080` and uses `main.db`.

Much of the code is still scaffolding. Preserve the intended layered design, complete incomplete implementations when required by a task, and do not assume that existing stubs establish correct behavior.

## Task backlog

- `TODO.md` is the backlog for tasks to perform. Check it for outstanding work and keep task statuses current as work is completed. The file follows the [Todo.md format](https://github.com/todomd/todo.md); preserve that format when completing tasks.

## Commands

Use the Go version declared in `go.mod` (currently Go 1.26.11).

```sh
go mod tidy          # Synchronize dependencies; only run when needed
go build ./...       # Build every package (matches CI)
go test -v ./...     # Run all tests (matches CI)
go test -v ./... -run TestName
go run .             # Start the application
gofmt -w <files>     # Format modified Go files
go vet ./...         # Optional static checks before submitting changes
```

The `Makefile` also provides `setup`, `build`, `test`, and `run` targets, but some targets operate only on the root package. Prefer the `./...` commands above for full validation.

Build and run the containerized application with:

```sh
docker build -t gpt-backend .
docker run --rm -p 8080:8080 -v gpt-backend-data:/data gpt-backend
```

The multi-stage `Dockerfile` builds a static Linux binary and runs it as an unprivileged user on Alpine. The container listens on port 8080 and writes `main.db` under `/data`; mount a volume there to preserve SQLite data. Keep `.dockerignore` updated to exclude secrets, local databases, VCS metadata, and build artifacts from the build context.

## Project structure

- `main.go`: process startup and default database filename.
- `server.go`: HTTP server construction, dependency wiring, and timeouts.
- `database/`: GORM/SQLite connection setup. A nil database filename selects shared in-memory SQLite.
- `models/`: GORM persistence models for the core domain entities.
- `dto/`: HTTP request/response types and conversions to and from models.
- `repositories/`: database operations using `*gorm.DB`.
- `services/`: domain operations between handlers and repositories.
- `handlers/`: HTTP request decoding, response encoding, and status handling.
- `routes/`: endpoint registration on `http.ServeMux`.
- `main_test.go`: HTTP-level tests using `httptest`.
- `Dockerfile`: multi-stage static build and unprivileged Alpine runtime.
- `.dockerignore`: excludes local state and artifacts from Docker build contexts.

When adding an entity operation, keep responsibilities separated: define transport data in `dto`, persistence in `repositories`, domain behavior in `services`, HTTP behavior in `handlers`, and route registration in `routes`. Wire dependencies explicitly in server construction rather than introducing package-level mutable state.

## Coding conventions

- Follow idiomatic Go and run `gofmt` on every modified Go file. Group imports into standard-library and third-party/project sections.
- Use descriptive names without redundant suffixes such as `Service` on individual methods; retain existing exported APIs unless a change requires otherwise.
- Accept dependencies through constructors and keep database access out of handlers. Pass `context.Context` through request-driven operations when adding or refactoring APIs.
- Return and handle errors at every layer. Do not ignore errors from GORM, JSON encoding/decoding, or database initialization; translate failures into appropriate HTTP responses at the handler boundary.
- Validate and decode request bodies in handlers, reject malformed input, set JSON response content types, and choose explicit status codes. Do not leak internal errors or secrets to clients.
- Keep transport DTOs separate from GORM models. Be deliberate about JSON field names and persistence tags, especially for slices and relationships that SQLite cannot store directly without serialization or association handling.
- Use GORM migrations or schema initialization deliberately; do not assume opening a database creates tables.
- Keep changes focused and dependency additions minimal. Update `go.mod`/`go.sum` only through Go module commands.
- Do not commit `.env`, SQLite databases, coverage artifacts, or built binaries.

## Commit policy

Write commit messages according to the [Conventional Commits 1.0.0 specification](https://www.conventionalcommits.org/en/v1.0.0/#specification).

- Use the format `<type>[optional scope]: <description>`, for example `feat(agents): add create endpoint` or `fix(database): handle connection errors`.
- Use `feat` for new features and `fix` for bug fixes. Other useful types include `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, and `revert`.
- Keep the description concise and imperative, without a trailing period. Use an optional body to explain context, motivation, or implementation details that are not clear from the subject.
- Keep each commit focused on one logical change and separate unrelated cleanup when practical.
- Indicate breaking changes by adding `!` after the type or scope, such as `feat(api)!: change agent response fields`, and include a `BREAKING CHANGE:` footer explaining the impact and any required migration.

## Testing guidance

- Add `*_test.go` files beside the package under test. Use table-driven tests for validation and error cases.
- Test HTTP behavior with `net/http/httptest`, including method, status code, response body, and malformed input where relevant.
- Use isolated or shared in-memory SQLite databases for repository/integration tests; never depend on a developer's local `main.db`.
- Cover both successful operations and propagated failures. Avoid global test servers or databases that introduce cross-test state.
- Before finishing, run `gofmt`, `go build ./...`, and `go test -v ./...`. CI runs the same build and test commands on pushes and pull requests to `main`.
