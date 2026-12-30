# Prototype

Run from `prototypes/`: `go run ./design-patterns/creational/prototype` and `go test -race ./design-patterns/creational/prototype/...`

## Problem
Each tenant's campaign starts from a preconfigured template. `cp := *template` copies maps, slices and pointers by reference, so customising one tenant rewrites everyone's.

```
Templates registry --New("shipped")--> Clone() --> private copy
      master (never handed out)
```

## When to use
Building from scratch is expensive or configuration-heavy, and variants differ slightly from a known-good original.

## When NOT to use / common criticism
Deep copy is easy to get wrong and silently rots when a field is added (the reflection test guards this, one level deep). Cyclic graphs need care.

## Idiomatic Go alternative
A function that returns a fresh value (`func shippedTemplate() Campaign`) is often simpler than cloning.

## In real systems and the Go standard library
`http.Request.Clone`, `http.Header.Clone`, `maps.Clone` and `slices.Clone` (the last two are shallow).

## Try to break it
Add `Tags []string`, set it in `base()` and do not update `Clone`: the test fails.
