# Simple factory

Run from `prototypes/`: `go run ./design-patterns/creational/simple-factory` and `go test -race ./design-patterns/creational/simple-factory/...`

## Problem
Checkout, refund and reconciliation all need "the gateway for this method". If each has its own `switch`, one of them is eventually missed: money is charged through a wallet that the refund path has never heard of. (Not one of the GoF patterns; it is the everyday idiom the two GoF factories build on.)

```
checkout --\
             > NewGateway("upi") --> Gateway <|-- card | upi | wallet
refund   --/
```

## When to use
The concrete type depends on runtime data (request field, config) and more than one caller needs it.

## When NOT to use / common criticism
One caller and one type: call the constructor. The switch still has to be edited for each new type; if outsiders must add types, use a [registry](../registry).

## Idiomatic Go alternative
A plain `NewX(kind) (Interface, error)` function, or a `map[string]func() Gateway`. Return an error, never a nil interface.

## In real systems and the Go standard library
Go's `hash` constructors and `http.NewRequest` are plain constructor functions; choosing among implementations by a name is what `database/sql.Open` does (through a registry).

## Try to break it
Add a `netbanking` gateway: one new case. Then add it to `checkoutWithout` only and see the drift again.
