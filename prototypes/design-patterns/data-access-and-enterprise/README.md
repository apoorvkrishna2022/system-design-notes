# Data access and enterprise patterns

Run any of them from `prototypes/`: `go run ./design-patterns/data-access-and-enterprise/<folder>`.
Each demo shows the pain without the pattern, then the pattern.

Suggested order: transaction-script, table-data-gateway, active-record, data-mapper, dao, repository, identity-map, unit-of-work, lazy-loading, locking, value-object, specification, dto, service-layer, mvc, hexagonal.

| Folder | Scenario | How to tell it from its neighbours |
|---|---|---|
| [transaction-script](transaction-script) | account debits | One procedure per request, versus a Domain Model that owns its rules. |
| [table-data-gateway](table-data-gateway) | feature flags | One object per table (or per row), plain records, no rules. |
| [active-record](active-record) | login accounts | The object that has the rules also saves itself. |
| [data-mapper](data-mapper) | orders | A separate translator; the domain object never knows it is stored. |
| [dao](dao) | device tokens | Storage-shaped operations on a data source. |
| [repository](repository) | subscription billing | Domain-shaped, collection-like interface (`DueBy`). |
| [identity-map](identity-map) | customer edits | Consistency: one row, one object per session. Not a cache. |
| [unit-of-work](unit-of-work) | wallet payment | Collects changes and commits them atomically. |
| [lazy-loading](lazy-loading) | product reviews | Load on first use; beware N+1. |
| [locking](locking) | seat booking | Optimistic detects conflicts at write; pessimistic prevents them. |
| [value-object](value-object) | money, email | Equal by value, immutable, unlike an entity with identity. |
| [specification](specification) | fraud rules | A business rule as a composable object. |
| [dto](dto) | signup API | Shape of data crossing a boundary, not a domain object. |
| [service-layer](service-layer) | checkout | One use-case entry point shared by all callers. |
| [mvc](mvc) | support tickets | Splits presentation: input, model, output. |
| [hexagonal](hexagonal) | payments | Splits the whole app: core versus adapters; dependencies point inward. |

Pattern catalogue used to check the list: [Fowler, P of EAA](https://martinfowler.com/eaaCatalog/).
Catalogue entries not built here include Table Module, Query Object (see specification), Inheritance Mappers, Coarse-Grained and Implicit Lock, Session State, Front Controller and Special Case.
