# Registry (self-registering factory)

Run from `prototypes/`: `go run ./design-patterns/creational/registry` and `go test -race ./design-patterns/creational/registry/...`

## Problem
A central `switch` over drivers forces the core to import every implementation and to be edited for each new one.

```
main --blank import--> drivers/memory  init() --Register("memory")--\
     --blank import--> drivers/file    init() --Register("file")   ---> internal/storage
main -------------------------- Open("file", dir) ------------------->
```

## When to use
Plug-ins chosen by name from config: database drivers, codecs, auth providers.

## When NOT to use / common criticism
Global mutable state with import side effects: a forgotten import fails at runtime, and it is hard to see what is registered.

## Idiomatic Go alternative
An explicit `map[string]Factory` built in `main` and passed where needed.

## In real systems and the Go standard library
`sql.Register` with `sql.Open` ([docs](https://pkg.go.dev/database/sql)); `image.RegisterFormat` works the same way.

## Try to break it
Delete a blank import in `main.go` and run. `internal/` is used here because the pattern only exists across package boundaries.
