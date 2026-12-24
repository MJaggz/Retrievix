# Retrievix Agent Guidelines

## Project identity and scope

- The canonical product and repository name is **Retrievix**. Do not introduce the former name QueryForge in new files, package names, UI text, module paths, or commit messages.
- Follow `PLAN.md` as the source of truth for architecture and phase boundaries.
- This setup milestone establishes the foundation only. Do not implement document ingestion, indexing, BM25, autocomplete, or search behavior until setup checks pass and the next phase is approved.

## Architecture rules

- Keep the Go backend layered: HTTP/API handlers, application services, domain algorithms, and persistence adapters must remain separate.
- Keep custom search algorithms in focused packages. Do not use Elasticsearch, OpenSearch, SQLite FTS, or external search APIs for core retrieval.
- Keep SQLite behind repository interfaces. Use parameterized queries, explicit migrations, foreign keys, and transactions.
- Prefer the pure-Go SQLite driver `modernc.org/sqlite` for portability and simpler Linux CI. Reconsider the driver only after measured performance or feature requirements justify CGO.
- Use bounded queues, fixed worker pools, context cancellation, and graceful shutdown for future ingestion work.
- Do not introduce global mutable state. Make configuration explicit and inject dependencies where practical.
- Preserve deterministic behavior for tokenization, ranking, pagination, migrations, and tests.

## Go conventions

- Format all Go files with `gofmt` and keep `go vet` clean.
- Use standard-library packages unless a dependency has a documented purpose.
- Return wrapped errors with context; avoid panic for expected failures.
- Accept `context.Context` at I/O and service boundaries.
- Keep exported identifiers documented and avoid needless exported APIs.
- Write table-driven unit tests for algorithms and package-level smoke tests for wiring.
- Run the race detector for concurrency-related changes.

## Frontend conventions

- Use TypeScript with strict type checking; do not use `any` to bypass a type error.
- Keep API types separate from presentation components.
- Use functional React components and small, composable components.
- Keep Tailwind classes readable; extract a component when markup or styling becomes repetitive.
- Keep browser behavior accessible: semantic HTML, labels, keyboard navigation, and visible focus states.
- Use Vitest for fast unit/component tests and Playwright for user-flow tests.

## Testing requirements

Before a pull request, run the relevant checks from `Makefile`:

- `make fmt-check`
- `make backend-check`
- `make frontend-check`
- `make infra-check`

For changes involving concurrency, persistence, or API behavior, also run integration tests and `go test -race ./...`. New behavior requires tests at the lowest practical layer and at least one integration or smoke test when wiring is affected.

## Git workflow

- Keep `main` stable and buildable.
- Use `feature/<name>`, `fix/<name>`, `docs/<name>`, or `chore/<name>` branches.
- Make small, meaningful, imperative commits. Do not mix unrelated formatting or generated files with feature changes.
- Pull requests must describe behavior, checks run, migration impact, and known limitations.
- Never commit secrets, local databases, build output, dependency caches, or environment files containing credentials.
