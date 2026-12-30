# Idempotency key

**Problem.** A client that gets no response cannot know whether the payment happened. Retrying may charge twice; not retrying may lose the order.

```
client --key=order-42--> claim key -> run -> store response
client --same key again-> stored response (nothing runs)
```

Run: `go run ./design-patterns/resilience/idempotency-key`. Files: `store.go`, `main.go`.

**Use it** on every non-idempotent operation that clients or queues may retry: payments, orders, notifications.

**When not.** Naturally idempotent operations (GET, PUT of a full value, DELETE by id).

**Simplified here.** Records live in memory and are not pruned; a crash between the side effect and saving the record is the hard case that needs one database transaction (or the provider's own idempotency support).

**Design choice.** Here an error releases the key, so `op` must only return an error if nothing happened. Stripe's v1 API instead saves the first status and body, including 500s.

**Idiomatic Go.** HTTP middleware reading the `Idempotency-Key` header. `net/http`'s Transport treats requests carrying that header as safe to retry.

**Reading.** [Stripe: Idempotent requests](https://docs.stripe.com/api/idempotent_requests), [Stripe blog on idempotency](https://stripe.com/se/blog/idempotency)
