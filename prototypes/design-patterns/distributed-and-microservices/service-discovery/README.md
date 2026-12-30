# Service discovery

**Problem.** Instances scale, crash and move; configured addresses go stale.

    instance --heartbeat (lease)--> registry <--lookup-- client --> picks an instance

Run: `go run ./design-patterns/distributed-and-microservices/service-discovery`

**Client-side** discovery (shown): the client queries and balances. **Server-side**: a load balancer does it and clients know one name.

**Use when** instances are dynamic. **Do not use when** the set is static, or your platform already gives you a stable DNS name. Criticism: the registry is critical infrastructure and every view is slightly stale.

**Idiomatic Go.** `net.LookupSRV`, or simply a DNS service name.

**Seen in.** Consul and etcd are used as registries; Kubernetes offers it through Services and DNS. <https://microservices.io/patterns/client-side-discovery.html>, <https://microservices.io/patterns/service-registry.html>.
