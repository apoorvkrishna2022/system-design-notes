# Transaction Script vs Domain Model

**Problem.** Where does business logic live: in one procedure per request, or in objects that protect their own rules?

    Script:  request -> procedure(rows)
    Model:   request -> Account.Withdraw / ChargeFee -> debit (the one gate)

Run: `go run ./design-patterns/data-access-and-enterprise/transaction-script`

## When to use
Script: simple, independent operations. Model: overlapping rules and invariants that several operations must respect.

## When NOT to use / criticism
Scripts duplicate rules as the system grows. A domain model costs design effort and mapping to storage (data-mapper), which is wasted on CRUD.

## Idiomatic Go
Start with plain functions. When invariants appear, make fields unexported and expose methods.

## Seen in real systems
Most `net/http` handler-with-SQL code is a transaction script, and that is often the right call.
Sources: [Transaction Script](https://martinfowler.com/eaaCatalog/transactionScript.html), [Domain Model](https://martinfowler.com/eaaCatalog/domainModel.html)
