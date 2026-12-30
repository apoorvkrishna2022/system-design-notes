# Backpressure

**Problem.** A producer is faster than its consumer. An unbounded buffer only postpones the failure and turns it into an out-of-memory crash.

```
producer --Put blocks when full--> [ bounded queue ] --> slow consumer
   ^------------------- pressure travels upstream ----------|
```

Run: `go run ./design-patterns/resilience/backpressure`. Files: `queue.go` (ring buffer + sync.Cond), `main.go`.

**Use it** on every internal pipeline and buffer.

**When not.** If the source cannot be slowed (sensor feed, user clicks), you must drop, sample or persist instead. Blocking can propagate into request handlers, so use timeouts or `TryPut`.

**Idiomatic Go.** A buffered channel does this: `ch <- v` blocks when full, `select` with `default` is `TryPut`. Use the channel in real code. TCP flow control and `io.Pipe` are backpressure too.

**Reading.** [Google SRE: Addressing Cascading Failures](https://sre.google/sre-book/addressing-cascading-failures/)
