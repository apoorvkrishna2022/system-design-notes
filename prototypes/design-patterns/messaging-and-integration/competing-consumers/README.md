# Competing Consumers

Run from `prototypes/`: `go run ./design-patterns/messaging-and-integration/competing-consumers`

**Problem.** One thumbnail worker cannot keep up with uploads, and if it dies the job it held is lost.

```
                         +--> worker 1
uploads --> [ queue ] ---+--> worker 2    each job goes to ONE of them
                         +--> worker N
```

Files: `queue.go` (lease, visibility timeout, ack), `main.go`.

**Use when** jobs are independent and you want to scale throughput by adding workers.

**Do not use when** order matters. The demo shows the large `photo-00` finishing after later jobs. For per-key order see `../resequencer`, or partition by key. Delivery is at-least-once, so handlers need `../idempotent-consumer`. A visibility timeout shorter than the job causes duplicate work.

**Idiomatic Go.** A worker pool: N goroutines ranging over one channel. That is this pattern without durability or redelivery.

**Real systems.** Amazon SQS has this exact [visibility timeout](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html). Kafka consumer groups, RabbitMQ work queues.

**Versus publish/subscribe.** Here one message is handled by one consumer; there every subscriber gets a copy.

**Try breaking it.** Set the visibility timeout below the work time and count duplicates. Remove the `Ack` call.
