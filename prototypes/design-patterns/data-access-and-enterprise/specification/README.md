# Specification

**Problem.** Selection rules get copied into queries and `if` statements and combine into endless `FindByXAndYAndZ` methods.

            And
           /   \
        Not     Or
         |     /   \
    Verified  AmountOver  And(Young, From)
      each node: IsSatisfiedBy(obj)  +  SQL()

Run: `go run ./design-patterns/data-access-and-enterprise/specification`

## When to use
Rules combined dynamically (search filters, eligibility, fraud), shared between validation and querying.

## When NOT to use / criticism
- Two or three fixed conditions: write an `if`.
- The in-memory and SQL forms can still disagree (NULLs, collation, case); test them against a real database.
- Heavy composition gives unreadable, unindexable queries.

## Idiomatic Go
`type Predicate func(T) bool` with `slices.DeleteFunc` for in-memory filtering; a small query-builder struct for SQL.

## Seen in real systems
The same composite-predicate idea appears in LINQ-style and query-builder APIs.
Related: Fowler's [Query Object](https://martinfowler.com/eaaCatalog/queryObject.html) (the SQL half of this).
Source: [Evans and Fowler, Specifications](https://martinfowler.com/apsupp/spec.pdf)
