# Abstract factory

Run from `prototypes/`: `go run ./design-patterns/creational/abstract-factory` and `go test -race ./design-patterns/creational/abstract-factory/...`

## Problem
A service uses a blob store, a queue and a URL signer from one provider. Chosen independently, they can be mixed: the producer writes an `alpha://` URI that the `beta://` worker cannot read, and it only fails at runtime.

```
           CloudFactory
          /            \
   AlphaCloud        BetaCloud
   store+queue+sign  store+queue+sign
          \            /
      Upload(f) / Process(f)   (never names a provider)
```

## When to use
Several related objects must be swapped together: cloud provider, region stack, test-double stack, SQL dialect.

## When NOT to use / common criticism
Only one product, or products that are legitimately mixed. Adding a new product kind changes the interface and every factory.

## Idiomatic Go alternative
A struct of interfaces (`type Deps struct{Blobs BlobStore; Q Queue}`) built by `NewAlphaDeps()`. Same guarantee, less indirection.

## In real systems and the Go standard library
`database/sql/driver` is a family: a Driver yields Conns that yield Stmts and Txs that only work together.

## Try to break it
Add `Metrics()` to the factory and count how many places the compiler makes you change.
