# Creational patterns

All run from `prototypes/`: `go run ./design-patterns/creational/<folder>`. Every demo shows the pain first, then the pattern.

| Folder | Question it answers | How to tell it from its neighbour |
|---|---|---|
| [simple-factory](simple-factory) | Which concrete type for this value? | One function with a switch; not GoF |
| [factory-method](factory-method) | What does my fixed algorithm create? | ONE product, chosen by the implementer of a method that the algorithm calls |
| [abstract-factory](abstract-factory) | Which matching family of objects? | SEVERAL products that must agree |
| [builder](builder) | How do I assemble a complex value in steps? | Product returned at the end by `Build`, with validation |
| [functional-options](functional-options) | How do I configure a constructor? | One call, variadic functions, defaults first (builder: a chain, then Build) |
| [prototype](prototype) | How do I make a variant of an existing object? | Copies a configured instance instead of constructing |
| [singleton](singleton) | How do I get exactly one? | One instance, global access |
| [lazy-initialization](lazy-initialization) | When do I create it? | About timing; keyed version is a multiton |
| [object-pool](object-pool) | How do I reuse a limited set? | Borrow and return N instances (singleton: share one forever) |
| [dependency-injection](dependency-injection) | Who creates my collaborators? | The caller does; the object never looks them up |
| [registry](registry) | How do plug-ins add themselves? | A factory whose table is filled from outside (simple factory: hard-coded) |

The five GoF creational patterns are factory method, abstract factory, builder, prototype and singleton. [Wikipedia](https://en.wikipedia.org/wiki/Creational_pattern) also lists dependency injection, lazy initialization and object pool.

## Built from scratch vs borrowed
Hand-written: the connection pool, `Once`, keyed lazy holder, DI container, registry, query builder, retry with backoff.
Borrowed: `sync`, `reflect` (needed for a runtime container), `crypto/hmac` with SHA-256 (never write your own). Databases, providers and networks are in-process fakes.

Layout is deliberately flat (one `main` package per pattern); only `registry` needs sub-packages. A layered repository layout would hide the pattern.
