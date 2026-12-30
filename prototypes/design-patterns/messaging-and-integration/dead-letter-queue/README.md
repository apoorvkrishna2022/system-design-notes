# Dead-Letter Queue

Run from `prototypes/`: `go run ./design-patterns/messaging-and-integration/dead-letter-queue`

**Problem.** A message that can never succeed (a "poison message") is retried forever and blocks everything behind it.

```
[ queue ] --> consumer --ok--> done
    ^            |--transient, receives < 3 --> back of queue
    |            '--permanent, or 3rd failure --> [ dead-letter queue ]
    '---------------------- redrive after a fix ------------'
```

Files: `queue.go` (receive count, dead-letter rule, redrive), `main.go`.

**Use when** a consumer can fail for reasons specific to one message and you cannot afford to lose it.

**Do not use when** strict ordering is required: moving `m3` aside lets later messages overtake it. Criticism: an unmonitored DLQ is only slow data loss, so alert on its depth. A long outage with a low receive limit dead-letters healthy messages.

**Idiomatic Go.** In process: a second channel or slice for failures, with `errors.Is` to separate permanent from transient errors.

**Real systems.** Amazon SQS uses a redrive policy with `maxReceiveCount` ([docs](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html)) and can [redrive back to the source](https://aws.amazon.com/blogs/compute/introducing-amazon-simple-queue-service-dead-letter-queue-redrive-to-source-queues). RabbitMQ has dead-letter exchanges; EIP calls it the [Dead Letter Channel](https://www.enterpriseintegrationpatterns.com/patterns/messaging/).

**Try breaking it.** Set `MaxReceives` to 1 and see `m2`, a healthy message, end up dead.
