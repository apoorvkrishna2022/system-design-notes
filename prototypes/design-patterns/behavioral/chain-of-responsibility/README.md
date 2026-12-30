# Chain of Responsibility

**Problem.** A payments API must authenticate, rate-limit, validate and fraud-check every call. Copy-pasting the checks means one endpoint eventually misses one.

```
request -> [auth] -> [ratelimit] -> [validate] -> [fraud] -> handler
              \ 401        \ 429         \ 400       \ 403   (stop early)
```

Run: `go run ./design-patterns/behavioral/chain-of-responsibility` (from `prototypes/`).

**Use when** a request passes through an ordered, configurable set of checks, any of which may stop it.

**Do not use when** there are two fixed checks (write two ifs). Criticism: the flow is implicit, order matters but the compiler does not check it, and it is harder to step through in a debugger.

**Two flavours.** Classic GoF passes the request along until *one* handler takes it. Backend middleware lets *every* handler run unless one aborts. This prototype is the middleware flavour.

**Idiomatic Go.** `func(next http.Handler) http.Handler` middleware: functions, no `SetNext` objects.

**Real systems.** Kubernetes admission controllers are called in a chain, mutating before validating ([docs](https://kubernetes.io/docs/reference/access-authn-authz/admission-controllers)). `net/http` middleware is built by wrapping `http.Handler` values, e.g. `http.StripPrefix` and `http.TimeoutHandler`.
