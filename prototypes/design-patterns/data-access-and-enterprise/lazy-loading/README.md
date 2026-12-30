# Lazy Loading

**Problem.** Loading a whole object graph wastes queries on data nobody reads.

    Product.Reviews = Lazy{load}   first Get -> query;  later Gets -> memory

Run: `go run ./design-patterns/data-access-and-enterprise/lazy-loading`

## When to use
Expensive, rarely used associations; costly client or config initialisation.

## When NOT to use / criticism
- **N+1 queries** (shown in the demo) is the classic failure.
- A field access can now do I/O, fail or block, often after the session closed.
- Data read late may be inconsistent with data read early.

## Idiomatic Go
Make I/O explicit (`ReviewsFor(ctx, ids)`). For one-time initialisation use `sync.Once`, `sync.OnceValue` or `sync.OnceValues`; note that they cache errors too. Holding a mutex during I/O means waiters cannot give up on context cancellation.

## Seen in real systems
`sync.OnceValues` in the standard library; lazy associations in Hibernate and Rails.
Four classic variants: lazy initialisation, virtual proxy, value holder (used here), ghost.
Source: [Fowler, Lazy Load](https://martinfowler.com/eaaCatalog/lazyLoad.html)
