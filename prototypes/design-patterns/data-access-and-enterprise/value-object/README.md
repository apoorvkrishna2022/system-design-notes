# Value Object

**Problem.** Money as `float64` drifts, currencies get mixed, and every function re-validates strings.

    Money{minor, currency}   immutable, equal by value, operations return new values

Run: `go run ./design-patterns/data-access-and-enterprise/value-object`

## When to use
Money, emails, date ranges, coordinates, IDs: anything with validation or behaviour but no identity.

## When NOT to use / criticism
Wrapping every primitive adds conversion noise. Value objects need explicit mapping for JSON and SQL.

## Idiomatic Go
Small structs with unexported fields and value receivers; `==` works if all fields are comparable. The zero value cannot be forbidden, so make it harmless or check it. `time.Time` and `netip.Addr` are value types (but compare times with `Equal`).

## Seen in real systems
Payment APIs take integer amounts in the currency's minor unit ([Stripe currencies](https://docs.stripe.com/currencies)); decimal places differ by currency, which `String` here ignores.
Sources: [Value Object](https://martinfowler.com/eaaCatalog/valueObject.html), [Money](https://martinfowler.com/eaaCatalog/money.html)
