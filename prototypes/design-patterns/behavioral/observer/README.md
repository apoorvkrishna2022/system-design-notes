# Observer

**Problem.** Placing an order must update inventory, analytics and email. Direct calls make checkout as slow as its slowest reaction and force an edit for each new one.

```
checkout --Publish--> Bus --queue--> inventory
                          --queue--> analytics
                          --queue--> email (slow: fills up, drops)
```

Run: `go run ./design-patterns/behavioral/observer`

**Use when** one event has several independent reactions that the publisher should not know about.

**Do not use when** a reaction must succeed for the operation to succeed (call it directly and check the error). Criticism: control flow becomes invisible, ordering across observers is not guaranteed, and forgotten subscriptions leak.

**Observer vs Pub/Sub.** Observer is in-process. Pub/Sub puts a broker between the parties and usually adds durability; here nothing survives a crash (see the outbox pattern for that).

**Idiomatic Go.** Channels plus goroutines, or simply a slice of funcs for synchronous notification.

**Real systems.** `signal.Notify` registers channels for OS signals and, like this bus, does not block when a channel is full; `signal.Stop` unsubscribes. `http.Server.RegisterOnShutdown` registers callbacks.
