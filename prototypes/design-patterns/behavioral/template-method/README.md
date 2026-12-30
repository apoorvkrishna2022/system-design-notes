# Template Method

**Problem.** Every bank sends statements in a different format, but validation and de-duplication must be identical. Copy-pasted importers drift apart.

```
Import:  Parse (varies) -> validate -> dedupe -> post (all fixed)
           |-- CSVBank
           '-- JSONBank
```

Run: `go run ./design-patterns/behavioral/template-method`

**Use when** an algorithm has a fixed order of steps and a few of them vary.

**Do not use when** the variants need different step orders; you will pile up hooks and boolean switches. Criticism (of the classic inheritance version): subclasses are tightly coupled to the base class.

**Template Method vs Strategy.** Strategy replaces the whole algorithm. Template Method keeps the skeleton and replaces steps. In Go, both are "pass in an interface", so the difference is how much the caller controls.

**Idiomatic Go.** A function that takes an interface or funcs. Do not imitate inheritance with struct embedding: see `embedding.go`.

**Real systems.** `sort.Sort` owns the algorithm and calls your `Len`, `Less`, `Swap`. `net/http`'s server owns the connection loop and calls your `ServeHTTP`.
