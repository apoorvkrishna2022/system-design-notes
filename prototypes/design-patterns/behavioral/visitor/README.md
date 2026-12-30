# Visitor

**Problem.** An invoice has several line-item types and ever more operations on them (total, tax, print, export). Scattered type switches silently miss new types.

```
item.Accept(visitor) -> visitor.Compute(item) | .Storage(item) | .Support(item) | .Bundle(item)
```

Run: `go run ./design-patterns/behavioral/visitor`

**Use when** the set of types is stable and you keep adding operations.

**Do not use when** you keep adding types: every visitor must change (the "expression problem"). Criticism: verbose, and indirect to follow.

**Visitor vs Iterator.** Iterator hands you elements one by one. Visitor runs different code per element type.

**Idiomatic Go.** A type switch with a `default` that returns an error is usually fine, and clearer. The interface version buys compile-time completeness.

**Real systems.** `go/ast.Walk` takes a `Visitor` whose `Visit` is called for each node; `ast.Inspect` is the closure form ([go/ast](https://pkg.go.dev/go/ast)). Go's version has one `Visit` method, so you still type-switch inside it.
