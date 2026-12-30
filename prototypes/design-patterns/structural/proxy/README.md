# Proxy

Run from `prototypes/`: `go run ./design-patterns/structural/proxy`

**Problem.** A report warehouse is expensive to open, performs no access checks, and may live on another machine. Callers should not each have to deal with that.

```
client --> remote ==TCP==> server --> guard --> lazy --> warehouse
           (all but server implement Reports)
```

| Proxy kind | Controls | Here |
|---|---|---|
| virtual | when the object is created | `lazy` |
| protection | who may call | `guard` |
| remote | where the object is | `remote` + `serve` |

Read: `report.go`, then `remote.go`, then `main.go`.

**Use when** access to an object must be controlled without its clients changing. A *caching* proxy is the same shape; see the decorator folder's `Cache`.

**Do not use when** a plain check in the service layer is clearer. Common criticism: hidden cost and hidden failure. A remote proxy makes a network call look local, so give it timeouts and let errors through. A protection proxy is worthless if the real object is reachable another way.

**Idiomatic Go.** A struct implementing the same small interface; `sync.OnceValues` covers lazy creation when a failure may be cached (here it may not, hence the mutex).

**Seen in.** [`httputil.ReverseProxy`](https://pkg.go.dev/net/http/httputil#ReverseProxy) forwards a request to another server and returns its response; generated RPC client stubs are remote proxies; `database/sql.Open` defers connecting until needed.

**Proxy vs Decorator:** same structure. A decorator adds behaviour the caller chose to stack; a proxy stands in for the subject and controls access to it.
