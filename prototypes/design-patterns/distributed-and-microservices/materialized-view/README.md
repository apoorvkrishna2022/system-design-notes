# Materialized view

**Problem.** A frequent query aggregates or joins a lot of data every time.

    sales (source of truth) --on change--> view {product -> units, revenue} <-- dashboard

Run: `go run ./design-patterns/distributed-and-microservices/materialized-view`

**Use when** reads far outnumber writes and the query is known in advance.

**Do not use when** data must be exact at read time and updates are async, or queries are ad hoc. Criticism: write amplification, staleness, and drift if the update logic has a bug (hence: keep rebuild possible).

**Simplified here.** The view is updated synchronously inside the insert; production usually updates it from an event or log stream.

**Idiomatic Go.** Prefer the database's own materialized views or a trigger before writing this in application code.

**Seen in.** PostgreSQL has `CREATE MATERIALIZED VIEW` (refreshed on demand). <https://learn.microsoft.com/en-us/azure/architecture/patterns/materialized-view>.
