# Fan-out / fan-in (scatter-gather)

**Problem.** A travel search calls suppliers one after another; users wait for the sum of all latencies.

              +-> supplier A -+
    request --+-> supplier B -+--> one channel -> sort -> response
              +-> supplier C -+      (deadline cuts stragglers)

Run: `go run ./design-patterns/concurrency/fan-out-fan-in`.

**Use when** sub-tasks are independent and partial results are acceptable or all are quick.
**Avoid when** steps depend on each other. Criticism: one request becomes N downstream calls, which multiplies load, and tail latency is set by the slowest of N. Bound N (see `../semaphore`).
**Idiomatic Go.** For all-or-nothing, use `errgroup` (see `../structured-concurrency`) writing into `results[i]`.
**Seen in** search engines querying many shards; API gateways composing responses; fan-out as described in the [Go pipelines blog](https://go.dev/blog/pipelines).
