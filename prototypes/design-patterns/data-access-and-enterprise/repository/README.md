# Repository

**Problem.** Business rules that know table layouts and query syntax break when storage changes, and cannot be tested without a database.

    service.Billing --> repository.Subscriptions (interface) <-- Memory
          |                                                  <-- File   (SQL in production)
          v
       domain.Subscription

The interface speaks the domain's language (`DueBy`), looks like a collection, and hides storage. `main.go` wires; dependencies point inward to `domain`.

Run: `go run ./design-patterns/data-access-and-enterprise/repository`

## When to use
- Business logic is non-trivial and you want to unit-test it with a fake.
- Queries have domain meaning and are reused.

## When NOT to use / criticism
- CRUD with no rules: a repository that only forwards to `database/sql` or an ORM is ceremony.
- Generic `Repository[T]` with `FindAll` tends to hide expensive queries and leaks filters back to callers.
- "We might swap databases" rarely happens; testability is the better reason.
- A per-object `Save` cannot make several changes atomic (see unit-of-work).

## Idiomatic Go
Declare a small interface next to the code that *uses* it (only the methods it needs); return concrete types from constructors.

## Seen in real systems
`database/sql` is one level lower (a driver abstraction, not a repository); `io/fs.FS` is the same idea for files: callers see a collection, implementations vary (`os.DirFS`, `embed.FS`, `fstest.MapFS`).
Source: [Fowler, Repository](https://martinfowler.com/eaaCatalog/repository.html)
