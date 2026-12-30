# State

**Problem.** A payment may only be captured after confirmation, refunded after capture, and so on. Boolean flags let illegal combinations through.

```
created --confirm--> authorized --capture--> captured --refund--> refunded
   \                      \
    '------cancel----------'--> canceled
```

Run: `go run ./design-patterns/behavioral/state`

**Use when** behaviour depends on a lifecycle stage and the same `if status ==` checks repeat across methods.

**Do not use when** there are two or three states and few operations. A transition table (`map[[2]string]string`) or a `switch` is shorter and shows the whole machine at once; the test in this folder uses exactly such a table. Criticism: logic is scattered across many types.

**State vs Strategy.** Same shape. A strategy is picked by the caller and stays; a state replaces itself as operations happen.

**Limits.** The mutex protects one process. With a database, use a conditional update (`UPDATE ... WHERE status = 'authorized'`), and persist status with the money movement in one transaction. A real `capture` calls a bank and needs intermediate states.

**Idiomatic Go.** State functions: `type stateFn func(*lexer) stateFn`, used by the `text/template` lexer ([Pike's talk](https://go.googlesource.com/talks/+/master%5E/content/2011/lex.slide)).

**Real systems.** Stripe PaymentIntents move through statuses such as `requires_payment_method`, `requires_action`, `processing`, `requires_capture`, `succeeded` and `canceled` ([lifecycle](https://docs.stripe.com/payments/paymentintents/lifecycle)).
