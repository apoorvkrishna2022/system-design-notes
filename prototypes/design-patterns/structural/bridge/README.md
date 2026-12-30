# Bridge

Run from `prototypes/`: `go run ./design-patterns/structural/bridge`

**Problem.** Notification kinds (alert, digest, OTP) and channels (email, SMS, push) vary independently. One type or function per pair means kinds x channels pieces of code that drift apart.

```
Notification (what + policy)  ---- uses ---->  Channel (how)
  Alert  Digest  OTP                            email  sms  push
```

Read: `notify.go`, then `main.go`.

**Use when** there are two independent axes of change and both will grow.

**Do not use when** only one axis varies: that is just an interface (Strategy). Common criticism: designed up front for a second axis that never appears. Also, the implementation interface tends to leak: here `Limit()` exists because policies need to know it.

**Idiomatic Go.** This *is* the idiom: a struct or method that takes an interface. No class hierarchy is needed, so most Go code does it without naming it.

**Seen in.** `database/sql` is the application-facing side and [`database/sql/driver`](https://pkg.go.dev/database/sql/driver) the set of interfaces drivers implement, so both evolve separately. `log/slog` similarly splits `Logger` from `Handler`.

**Bridge vs Adapter:** Bridge is designed in advance so two sides can vary; Adapter is fitted afterwards to code that does not match.
