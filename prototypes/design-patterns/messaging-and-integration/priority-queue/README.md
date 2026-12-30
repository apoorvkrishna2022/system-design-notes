# Priority Queue

Run from `prototypes/`: `go run ./design-patterns/messaging-and-integration/priority-queue`

**Problem.** A login code waits behind a marketing blast in a FIFO queue.

```
OTP ----\
receipt -+--> [ heap ordered by key, then arrival ] --> sender (1 per tick)
promo --/        strict key = priority
                 aging  key = enqueued + priority*step
```

Files: `heap.go` (hand-written binary heap), `main.go` (policies and simulation).

**Use when** work differs in urgency and capacity is sometimes short.

**Do not use when** capacity always exceeds load, or everything is equally urgent. Criticism: strict priority starves low levels. Many teams prefer separate queues with dedicated workers per level, which isolates them without a heap. Aging only reorders work; it cannot create capacity. The demo runs at full load, so sending the promos necessarily delays later OTPs. A blast queued at one moment also ages all at once.

**Idiomatic Go.** `container/heap` (not used here, so you can read the sifting). For two levels, two channels and a `select` that checks the urgent one first.

**Real systems.** In the [Azure pattern catalog](https://learn.microsoft.com/en-us/azure/architecture/patterns/). RabbitMQ offers priority queues. The Go runtime keeps its timers in a heap.

**Try breaking it.** Change a step to 0 (becomes FIFO by arrival time) or 1000 (behaves like strict within this run).
