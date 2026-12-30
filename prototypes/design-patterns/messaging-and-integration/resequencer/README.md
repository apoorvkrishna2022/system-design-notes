# Resequencer

Run from `prototypes/`: `go run ./design-patterns/messaging-and-integration/resequencer`

**Problem.** Parallel consumers reorder events, so a withdrawal is applied before the account exists.

```
in:  ann#3, ann#1, ann#2 --> [ per-account buffer, next=1 ] --> ann#1, ann#2, ann#3
```

Files: `resequencer.go` (buffer per key, bounded, gap reporting), `main.go`.

**Use when** order matters per key and the producer can number messages.

**Do not use when** you can avoid reordering in the first place: route each key to one partition with one consumer (Kafka partitions, SQS FIFO message groups, [Sequential Convoy](https://learn.microsoft.com/en-us/azure/architecture/patterns/)). Criticism: the buffer is state that adds latency, and a lost message forces a choice between waiting forever and skipping. Skipping is shown here; for money, parking the account is usually safer. This version also only checks the limit on arrival, not on a timer.

**Idiomatic Go.** One goroutine per key range fed by its own channel keeps order without a buffer.

**Real systems.** [Resequencer](https://www.enterpriseintegrationpatterns.com/patterns/messaging/) in EIP. TCP does this with byte sequence numbers.

**Try breaking it.** Set the buffer limit to 0 and watch `ann#3` skip ahead of her account being opened.
