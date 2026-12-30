# Strategy

**Problem.** A load balancer must support several algorithms and switch between them. A switch statement grows forever and accepts typos.

```
Balancer (locking, in-flight counts) --> Strategy.Pick
                                          |-- RoundRobin
                                          |-- LeastConnections
                                          '-- SmoothWeighted
```

Run: `go run ./design-patterns/behavioral/strategy`

**Use when** there are several ways to do one job and the choice is made at run time.

**Do not use when** there is only one algorithm, or two that will never grow. Criticism: callers must know the options exist, and a one-method interface per algorithm can be ceremony.

**Idiomatic Go.** A func type is often enough: `slices.SortFunc` takes the comparison strategy as a function. Use an interface when the strategy has state or more than one method.

**Real systems.** `sort.Interface` and `sort.Reverse` show behaviour swapped by wrapping an interface ([Go for gophers](https://go.dev/talks/2014/go4gophers.slide)). Load balancers such as nginx expose selectable methods (round robin, least connections, weights).
