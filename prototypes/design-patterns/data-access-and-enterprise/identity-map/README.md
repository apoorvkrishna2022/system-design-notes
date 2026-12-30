# Identity Map

**Problem.** Loading the same row twice gives two objects that disagree; saving both loses an update.

    Get(id) -> in map? yes: same pointer
                      no: load, remember

Run: `go run ./design-patterns/data-access-and-enterprise/identity-map`

## When to use
Inside an ORM-like unit of work, where object graphs reach the same row by several paths.

## When NOT to use / criticism
- It only protects within one session; other requests still need locking.
- Long-lived sessions serve stale data and leak memory.
- If a request loads each entity once, pass the pointer around instead.

## Identity map vs cache
A cache is for speed and is shared; an identity map is for consistency and lives for one transaction. The saved read is a side effect.

## Idiomatic Go
Rarely needed: explicit queries plus passing values down. A local `map[ID]*T` while assembling a graph is the same idea.

## Seen in real systems
Hibernate's first-level cache and SQLAlchemy's session identity map.
Source: [Fowler, Identity Map](https://martinfowler.com/eaaCatalog/identityMap.html)
