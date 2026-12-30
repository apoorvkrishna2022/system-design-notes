# Leader election (lease based)

**Problem.** Replicas exist for availability, but some jobs must run on only one of them.

    w1, w2, w3 --compare-and-set--> lease {holder, term, expiry}
    holder renews; if it stops, the lease expires and another takes over

Run: `go run ./design-patterns/distributed-and-microservices/leader-election`

**Use when** a singleton task needs automatic failover.

**Do not use when** workers can simply share work (partitioning, competing consumers). Criticism: there is a gap with no leader after a crash, and a paused old leader may still believe it leads. Protect its writes with a fencing token (the term; see `../distributed-lock`).

**Simplified here.** Time is passed in and there is one store. The store itself needs consensus (Raft/Paxos) to be highly available.

**Idiomatic Go.** A `time.Ticker` renew loop that cancels the job's `context` when renewal fails.

**Seen in.** Kubernetes client-go's leaderelection package uses Lease objects <https://pkg.go.dev/k8s.io/client-go/tools/leaderelection>; <https://learn.microsoft.com/en-us/azure/architecture/patterns/leader-election>.
