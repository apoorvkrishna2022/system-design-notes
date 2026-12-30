# Mediator

**Problem.** Inventory, payments, shipping and mail all need to react to one another. Direct calls create a web of dependencies where compensation steps get lost.

```
WITHOUT: inventory <-> payments <-> shipping <-> mail     WITH:  inventory  payments
                                                                      \      /
                                                                      Checkout
                                                                      /      \
                                                                 shipping    mail
```

Run: `go run ./design-patterns/behavioral/mediator`

**Use when** several components interact in complex ways and the interaction rules should live in one place.

**Do not use when** two objects talk to each other. Criticism: the mediator tends to grow into a god object that knows everything.

**Mediator vs Observer.** A mediator knows the participants and decides what happens next. A subject in Observer does not know or care who listens.

**Idiomatic Go.** A coordinator struct with the services injected, often with plain return values instead of `Notify` callbacks. In microservices this is an orchestration saga; this prototype shows its shape but not persistence or retries.

**Real systems.** Chat rooms and air-traffic control are the usual illustrations; in backends, workflow orchestrators play this role.
