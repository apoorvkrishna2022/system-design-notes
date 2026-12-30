# Factory method

Run from `prototypes/`: `go run ./design-patterns/creational/factory-method` and `go test -race ./design-patterns/creational/factory-method/...`

## Problem
The retry algorithm (open a connection, send, discard it if broken, try again) is the same for email and SMS. Only *which connection to open* differs. Fusing the two in a switch means retry rules get copied and diverge.

```
Deliver(ch)  -- calls -->  Channel.NewConn()   <- factory method
   |                          |          |
   |                        Email       SMS
   +-- Send / Close -------> emailConn  smsConn
```

## When to use
A fixed algorithm needs a product whose type varies, especially when it must create fresh instances repeatedly (reconnects).

## When NOT to use / common criticism
If nothing is shared around the creation step, this is ceremony. In class-based languages it forces a subclass per product.

## Idiomatic Go alternative
Go has no inheritance: the creator is a one-method interface, or simply a `dial func() (Conn, error)` field (see [object-pool](../object-pool), which does that).

## In real systems and the Go standard library
`database/sql/driver.Connector.Connect` is a factory method: the `sql.DB` pool calls it whenever it needs a new connection.

## Try to break it
Add a push channel without touching `Deliver`. Set `failNext` to 3 and watch it give up.
