# API gateway

**Problem.** Every client has to know every service, and every service re-implements auth, rate limiting and logging.

    client --> [ gateway: auth, rate limit, routing ] --> orders
                                                     \--> menus
                                                     \--> payments

Run: `go run ./design-patterns/distributed-and-microservices/api-gateway`

**Use when** several services face external clients and share edge concerns.

**Do not use when** you have one service. Criticism: an extra hop, a single point of failure (run replicas), and a magnet for business logic until it becomes a new monolith.

**Idiomatic Go.** `net/http/httputil.ReverseProxy` plus middleware `func(http.Handler) http.Handler`, as here. Often you buy it instead (Envoy, Kong, a cloud gateway).

**Seen in.** Pattern catalogs: <https://microservices.io/patterns/apigateway.html>, and Azure's gateway routing / offloading entries at <https://learn.microsoft.com/en-us/azure/architecture/patterns/>.
