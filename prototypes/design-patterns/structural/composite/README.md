# Composite

Run from `prototypes/`: `go run ./design-patterns/structural/composite`

**Problem.** Service readiness depends on a tree: all of the database, any one replica, extras that may fail. Hand-written `if`s encode one shape and break when it changes.

```
shop-api (All)
 |- database (All) -- primary, replicas (Any) -- replica-1, replica-2
 |- payment-gateway
 '- extras (Optional) -- recommendations
```

Read: `health.go`, then `main.go`.

**Use when** data is genuinely a tree and callers should treat one item and a group the same way.

**Do not use when** the structure is flat (a slice will do) or leaves and groups need very different operations. Common criticism: the shared interface gets methods such as `Add` that make no sense on a leaf; keeping the interface to `Run` avoids that. Very deep or cyclic trees need guards, which this demo does not have.

**Idiomatic Go.** A small interface plus a slice-typed or struct node, as here. `io.MultiWriter` is a composite in one function.

**Seen in.** `io.MultiWriter` and `io.MultiReader` are groups that satisfy the same interface as one item; `go/ast` and `text/template/parse` are node trees. Health endpoints with nested component status and file-system trees follow the same shape.
