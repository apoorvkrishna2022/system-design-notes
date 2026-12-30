# Data Mapper

**Problem.** Objects and tables want different shapes. If the object knows its table, one cannot change without the other.

    Order (rules, no DB)  <---- Mapper ---->  orders + order_lines

Run: `go run ./design-patterns/data-access-and-enterprise/data-mapper`

## When to use
Complex domain logic, schema owned by someone else, one object spread over several tables.

## When NOT to use / criticism
Simple CRUD where struct and table match: hand-written mapping is boilerplate that can silently forget a new field (round-trip tests like `mapper_test.go` catch that). Reflection ORMs remove the typing and add hidden queries.

## Idiomatic Go
A few `scanOrder(row)` functions beside the SQL, or generated code (`sqlc`) plus a small conversion to domain types.

## Seen in real systems
`encoding/json` maps between structs and a different representation; Hibernate and SQLAlchemy's ORM are data mappers.
Data Mapper is the object/table translator; a Repository is the collection-like interface that may use one inside.
Source: [Fowler, Data Mapper](https://martinfowler.com/eaaCatalog/dataMapper.html)
