# Monitor object (guarded suspension)

**Problem.** Callers share a connection pool, lock it by hand, and spin while it is empty.

    Get() --lock--> while no idle conn: cond.Wait() ----> take
    Put() --lock--> add back, cond.Signal()

Run: `go run ./design-patterns/concurrency/monitor-object`.

**Use when** an object has shared state and operations that must wait for a condition.
**Avoid when** a channel expresses it directly (`idle := make(chan *Conn, n)` is this pool in one line, and supports `select` with a context). Criticism: `sync.Cond` cannot be cancelled or given a timeout, which is why this `Get` has no context.
**Idiomatic Go.** A struct with a private mutex, or a buffered channel.
**vs semaphore:** a semaphore counts permits; a monitor guards arbitrary state and conditions. **vs actor:** a monitor runs methods on the caller's goroutine, an actor on its own.
**Seen in** Java's `synchronized` with `wait`/`notify`; the [POSA2 concurrency patterns](https://www.dre.vanderbilt.edu/~schmidt/POSA/POSA2/conc-patterns.html) (Monitor Object).
