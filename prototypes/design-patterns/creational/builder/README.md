# Builder

Run from `prototypes/`: `go run ./design-patterns/creational/builder` and `go test -race ./design-patterns/creational/builder/...`

## Problem
A query has optional parts and rules across them. Concatenating strings invites SQL injection and forgotten limits.

```
From("orders").Select(..).Where(..).Limit(50) --> Build() --> Query{SQL, Args} or all errors
```

## When to use
Many optional, repeatable or ordered steps, and validation that only makes sense once everything is collected.

## When NOT to use / common criticism
For a few optional settings it is noise. Errors surface late, at `Build`. A pointer-receiver builder that is reused can leak state between queries (here: value receivers plus `slices.Clip`).

## Idiomatic Go alternative
A config struct literal, or [functional options](../functional-options). Builders remain natural for SQL, requests and strings.

## In real systems and the Go standard library
`strings.Builder` shares the name (incremental assembly) but is not the GoF pattern in full. Real code should use `database/sql` placeholders; this builder only covers a small SELECT subset.

## Try to break it
Remove `slices.Clip` and run the tests: `TestBranchesDoNotShareState` should show siblings overwriting each other. Note: placeholders cannot carry table or column names, hence the identifier check.
