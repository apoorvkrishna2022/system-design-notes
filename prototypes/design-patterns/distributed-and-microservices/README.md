# Distributed and microservice patterns

Run any pattern from `prototypes/`:

    go run ./design-patterns/distributed-and-microservices/<folder>
    go test -race ./design-patterns/distributed-and-microservices/...

Every demo shows the pain WITHOUT the pattern, then the behaviour WITH it. Infrastructure (databases, brokers, remote services) is simulated in-process.

## Suggested order

**Edge and communication**
| Folder | In one line |
| --- | --- |
| `api-gateway` | One public door: routing, auth, rate limit |
| `backend-for-frontend` | One backend per kind of client |
| `api-composition` | Join across services in memory |
| `service-discovery` | Find live instances through leases |
| `sidecar` | Co-located helper adds concerns without changing the app |
| `ambassador` | Co-located proxy for the app's outbound calls |

**Data consistency and messaging**
| Folder | In one line |
| --- | --- |
| `transactional-outbox` | Producer side: never lose an event |
| `inbox` | Consumer side: never apply a message twice |
| `transaction-log-tailing` | Follow the database's log (CDC) |
| `two-phase-commit` | Atomic commit across databases, blocking |
| `saga-orchestration` | Local transactions plus compensations, central coordinator |
| `saga-choreography` | The same, driven only by events |

**Data shape and scale**
| Folder | In one line |
| --- | --- |
| `event-sourcing` | Store the history, derive the state |
| `cqrs` | Separate write model and read model |
| `materialized-view` | Precomputed answer to one query |
| `sharding` | Split rows across databases |

**Coordination and migration**
| Folder | In one line |
| --- | --- |
| `leader-election` | Only one replica does the job |
| `distributed-lock` | Lease plus fencing token |
| `anti-corruption-layer` | Keep a foreign model out of your domain |
| `strangler-fig` | Replace a system one route at a time |

## Telling similar ones apart

- **Gateway vs BFF vs composition:** a gateway is shared edge plumbing; a BFF is shaped for one client; composition is the act of joining several services' data (either may do it).
- **Sidecar vs ambassador vs gateway:** sidecar sits next to one instance; an ambassador is a sidecar for outbound calls; a gateway is one shared front for many services.
- **Outbox vs inbox:** outbox protects sending, inbox protects receiving. Use both.
- **Outbox vs log tailing:** outbox is what you write; log tailing is one way to read it (or any table) without polling.
- **2PC vs saga:** 2PC locks and commits everywhere at once; a saga commits step by step and undoes later, with no isolation.
- **Orchestration vs choreography:** commands from a coordinator vs reactions to events.
- **CQRS vs event sourcing vs materialized view:** separate models vs history as truth vs one cached query result.
- **Leader election vs distributed lock:** a long-held, renewed role vs short mutual exclusion on a resource. Both need fencing.
- **Anti-corruption layer vs strangler fig:** translation between old and new vs routing traffic from old to new.

## Not covered in this folder

Circuit breaker appears only inside `ambassador`. Retry, bulkhead, rate limiting, competing consumers, publish-subscribe, claim check, cache-aside and scheduler-agent-supervisor are in the catalogs below but not built as separate folders here.

Catalogs used to check the list: <https://microservices.io/patterns/> and <https://learn.microsoft.com/en-us/azure/architecture/patterns/>.
