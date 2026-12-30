# Active Record

**Problem.** For simple tables, rules scattered across every caller drift. Put the row, its rules and its persistence in one object.

    Account{ID, Email, Failures}
      .Save() .Delete() .Locked()  ----> accounts table

Run: `go run ./design-patterns/data-access-and-enterprise/active-record`

## When to use
CRUD-heavy apps where objects mirror tables one to one.

## When NOT to use / criticism
- Domain and schema are welded together; a schema change ripples everywhere.
- Unit tests need a database (or a fake table, as here).
- Persistence calls hide inside innocent-looking objects, causing N+1 queries.
- Whole-row `Save` loses concurrent updates (shown in the demo).

## Idiomatic Go
Not common. Go code usually keeps plain structs and passes them to a store (`store.SaveAccount(ctx, a)`), which is DAO/Repository style.

## Seen in real systems
Ruby on Rails' Active Record implements this pattern ([Rails guide](https://guides.rubyonrails.org/active_record_basics.html)); Django models follow the same style.
**vs Data Mapper:** here the object saves itself; there the object does not know it is saved.
Source: [Fowler, Active Record](https://martinfowler.com/eaaCatalog/activeRecord.html)
