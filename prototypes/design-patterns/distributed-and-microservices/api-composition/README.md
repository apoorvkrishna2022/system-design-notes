# API composition

**Problem.** With a database per service you cannot SQL-join across services.

    composer --> orders service        (who ordered what)
             --> restaurant service    (names, one batched call)
             join in memory --> response

Run: `go run ./design-patterns/distributed-and-microservices/api-composition`

**Use when** the join is small and fresh data matters.

**Do not use when** you must filter/sort/paginate across services or join large sets: use a materialized view / CQRS. Criticism: availability is the product of all dependencies, and N+1 calls creep in.

**Idiomatic Go.** `sync.WaitGroup.Go` or `golang.org/x/sync/errgroup` with a context deadline.

**Seen in.** <https://microservices.io/patterns/data/api-composition.html>; Azure "Gateway Aggregation" <https://learn.microsoft.com/en-us/azure/architecture/patterns/gateway-aggregation>.
