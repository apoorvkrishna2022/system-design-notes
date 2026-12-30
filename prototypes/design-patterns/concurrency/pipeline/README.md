# Pipeline

**Problem.** A settlement file is too big to load at once, and parse, validate, and convert logic tangles into one loop.

    Source -> parse -> validate -> toUSD -> consumer
       (channels between stages; ctx cancels all of them)

Run: `go run ./design-patterns/concurrency/pipeline`.

**Use when** data flows through ordered steps, especially steps with different speeds or I/O.
**Avoid when** each step costs nanoseconds: channel hand-offs then cost more than the work. Criticism: error handling is awkward, and a stage without cancellation leaks goroutines.
**Idiomatic Go.** For synchronous streaming, `iter.Seq` or a `bufio.Scanner` loop is simpler.
**Seen in** Unix shell pipes; `io.Pipe`; the Go blog's [Pipelines and cancellation](https://go.dev/blog/pipelines), which this follows.
