# Splitter and Aggregator

Run from `prototypes/`: `go run ./design-patterns/messaging-and-integration/splitter-aggregator`

**Problem.** An order's items are handled by different services, but the customer needs one answer.

```
order --> Split --> part 0 --> warehouse --\
                --> part 1 --> warehouse ---> Aggregator (by order ID) --> shipment
                --> part 2 --> warehouse --/        '--> timeout: partial
```

Files: `aggregator.go` (split, completeness rule, dedup, expiry), `main.go`.

**Use when** one message contains independent items.

**Do not use when** the items must succeed or fail together (use a transaction or saga). Criticism: the aggregator is stateful, so it is the part that loses data on restart and complicates scaling: all parts of a group must reach the same instance.

**Idiomatic Go.** In process: `sync.WaitGroup` writing into a pre-sized slice, or `errgroup` (outside the stdlib).

**Real systems.** [Splitter and Aggregator](https://www.enterpriseintegrationpatterns.com/patterns/messaging/) in EIP; [Apache Camel](https://docs.redhat.com/en/documentation/red_hat_fuse/7.9/html/apache_camel_development_guide/introtoeip) implements both. MapReduce has the same shape.

**Versus scatter-gather.** Splitter sends different pieces of one message; scatter-gather sends the same question to many and collects answers.

**Try breaking it.** Remove the duplicate check and count `len(g.got)` with an integer instead.
