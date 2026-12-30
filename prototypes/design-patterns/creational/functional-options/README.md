# Functional options

Run from `prototypes/`: `go run ./design-patterns/creational/functional-options` and `go test -race ./design-patterns/creational/functional-options/...`

## Problem
An API client has sensible defaults and many optional knobs. A config struct cannot tell `Retries: 0` from "not set".

```
NewClient(transport, WithRetries(0,0), WithTimeout(..))
          |            |
       required     each Option = func(*Client) error, applied over defaults
```

## When to use
Public library constructors with several optional settings that will grow over time.

## When NOT to use / common criticism
Verbose to write and harder to discover than struct fields; options are opaque (cannot be printed or compared); overkill for internal code.

## Idiomatic Go alternative
A `Config` struct with documented zero values, or pointer fields. Prefer that until the zero value becomes a real problem.

## In real systems and the Go standard library
`grpc.NewServer(opt ...ServerOption)` ([docs](https://pkg.go.dev/google.golang.org/grpc)). Dave Cheney's [Functional options for friendly APIs](https://dave.cheney.net/2014/10/17/functional-options-for-friendly-apis) explains it and credits Rob Pike.

## Try to break it
Pass `WithRetries` twice (last one wins). Add `WithJitter`.
