# Claim Check

Run from `prototypes/`: `go run ./design-patterns/messaging-and-integration/claim-check`

**Problem.** Brokers cap message size and large messages waste their capacity.

```
producer --1. put payload--> [ blob store ] <--3. get, verify-- consumers
   '-------2. publish claim {key,size,sha256}--> [ bus ] ----------'
```

Files: `store.go` (`BlobStore` repository, checksum, delete after last reader), `main.go`.

**Use when** payloads are large or only some consumers need the body.

**Do not use when** messages are small: you add a round trip and a second system that can fail. Criticism: blob cleanup is the hard part. A consumer that never reads leaves an orphan (use a TTL in production), and a redelivery after `Release` finds nothing. The publish can fail after the put, which also leaves an orphan.

**Idiomatic Go.** In process, just pass a slice or pointer; this pattern only matters across a wire.

**Real systems.** The SQS [Extended Client Library](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-s3-messages.html) stores large payloads in S3 and sends a reference. [Claim Check](https://learn.microsoft.com/en-us/azure/architecture/patterns/) is in the Azure catalog.

**Try breaking it.** Release before processing and imagine the consumer crashing: the payload is gone.
