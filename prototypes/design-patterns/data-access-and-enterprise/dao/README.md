# DAO (Data Access Object)

**Problem.** Business code that knows the file format or query language is fragile and hard to test.

    notify() --> DeviceTokenDAO <-- MemoryDAO
                                <-- CSVDAO

Run: `go run ./design-patterns/data-access-and-enterprise/dao`

## When to use
You want one place per table for queries, with swappable data sources.

## When NOT to use / criticism
One pass-through DAO per table mirrors the schema into the code and pushes joins and multi-row rules into callers.

## DAO vs Repository
DAO is table/data-source shaped (`Upsert`, `Delete`, rows). Repository is domain shaped and collection-like (`DueBy(now)`, whole aggregates). Many teams use the names interchangeably.

## Idiomatic Go
A `TokenStore` struct holding `*sql.DB`; callers declare the small interface they need.

## Seen in real systems
The name comes from the Java EE "Core J2EE Patterns" catalogue. In Go, `sqlc`-generated `Queries` types play this role.
Closest Fowler entry: [Table Data Gateway](https://martinfowler.com/eaaCatalog/tableDataGateway.html)
