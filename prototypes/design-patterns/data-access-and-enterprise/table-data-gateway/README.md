# Table Data Gateway (and Row Data Gateway)

**Problem.** SQL for a table spread through the code is hard to review and tune.

    FlagGateway (one per TABLE)  Insert / FindAll / DisableAll --> feature_flags
    FlagRow     (one per ROW)    fields + Update               --> one row

Run: `go run ./design-patterns/data-access-and-enterprise/table-data-gateway`

## When to use
Thin-logic services and reporting or bulk operations; every query for a table in one file.

## When NOT to use / criticism
Rich domains: records are bare data, so rules end up in procedural callers. Row gateways invite query-per-row loops.

## The data-source family
| Pattern | Object per | Has business rules |
|---|---|---|
| Table Data Gateway | table | no |
| Row Data Gateway | row | no |
| Active Record | row | yes |
| Data Mapper | separate from the domain object | the domain object does |

## Idiomatic Go
A `store` package of functions or methods around `*sql.DB` is already a table data gateway.

Sources: [Table Data Gateway](https://martinfowler.com/eaaCatalog/tableDataGateway.html), [Row Data Gateway](https://martinfowler.com/eaaCatalog/rowDataGateway.html)
