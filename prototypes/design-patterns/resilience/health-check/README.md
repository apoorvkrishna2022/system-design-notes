# Health check

**Problem.** A load balancer keeps sending requests to a server that is dead or not ready.

```
checker --GET /readyz--> app-1 ok | app-2 FAIL x3 -> removed | app-3 ok
```

Run: `go run ./design-patterns/resilience/health-check`. Files: `balancer.go`, `main.go`.

**Liveness vs readiness.** Liveness failing means restart. Readiness failing means stop routing. Startup probes hold the others off while booting.

**When not / criticism.** Deep checks that test shared dependencies can mark the whole fleet unhealthy at once. Keep liveness shallow; decide carefully what readiness includes, and fail open. A badly written liveness probe can cause cascading restarts.

**Idiomatic Go.** `mux.HandleFunc("GET /healthz", ...)`; flip readiness to false before `Server.Shutdown`.

**Real systems.** Kubernetes liveness, readiness and startup probes.

**Reading.** [Kubernetes: Liveness, Readiness, and Startup Probes](https://kubernetes.io/docs/concepts/workloads/pods/probes/)
