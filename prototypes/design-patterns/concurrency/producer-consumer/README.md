# Producer-consumer (bounded buffer)

**Problem.** Checkout produces "send receipt" events faster than the email provider accepts them.

    producers -> [ ring buffer, capacity N ] -> consumers
                  full: Put blocks (backpressure)

Run: `go run ./design-patterns/concurrency/producer-consumer`.

**Use when** production and consumption rates differ and bursts must be absorbed.
**Avoid when** the caller needs the result now, or events must survive a crash: an in-memory queue loses them, so use a durable broker. Criticism: an unbounded queue only delays the failure; a bounded one forces you to choose block, drop, or reject.
**Idiomatic Go.** A buffered channel is this queue. Use the hand-written one only to learn.
**vs worker pool:** producer-consumer is about the buffer between two sides; a worker pool is about the fixed set of executors.
**Seen in** Go channels, Java `BlockingQueue`, message brokers such as Kafka.
