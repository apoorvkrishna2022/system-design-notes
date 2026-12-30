# Unit of Work

**Problem.** One business action changes several rows. Writing them one by one leaves half-done state after a crash.

    Get ----> UnitOfWork (remembers version, new / dirty / deleted)
    Update -> UnitOfWork
    Commit ------- one atomic batch -------> Store

Run: `go run ./design-patterns/data-access-and-enterprise/unit-of-work`
Read: `store.go` (atomic apply), `uow.go` (change tracking), `main.go`.

## When to use
Multi-row invariants (debit + credit + stock), or many small edits you want flushed in one round trip.

## When NOT to use / criticism
- Single-row writes: just write.
- Hidden flushing in ORMs surprises people: the query runs far from the line that caused it.
- It covers one database only. Across services you need a saga or outbox.
- Never hold it across a user's think time without the version check shown here.

## Idiomatic Go
`tx, _ := db.BeginTx(ctx, nil); defer tx.Rollback()` ... `tx.Commit()`, usually wrapped in a `WithTx(ctx, func(*sql.Tx) error)` helper. Explicit statements replace change tracking.

## Seen in real systems
`database/sql.Tx` (the transaction underneath); ORM sessions such as Hibernate's or SQLAlchemy's do the tracking part.
Source: [Fowler, Unit of Work](https://martinfowler.com/eaaCatalog/unitOfWork.html)
