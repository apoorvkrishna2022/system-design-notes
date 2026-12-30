# Eval: field-level extraction scoring

Score structured output field by field with the categories correct, incorrect, partial, missing and spurious, comparing values by type (money, date, id, text).

**Invoices are invented; the model replies are scripted.** No model is called and there is no `-live` flag: these metrics score stored outputs, so the demo shows how the measurement behaves, not how good any model is.

```
cd prototypes
go run ./agent-patterns/evals/extraction-scoring
go test -race ./agent-patterns/evals/extraction-scoring/...
```

## Flow

```
raw reply -> JSON parse (failure = all fields missing) -> for each field: gold vs predicted by field type
   -> COR INC PAR MIS SPU -> P=(COR+0.5PAR)/ACT, R=(COR+0.5PAR)/POS -> per-field F1
```

## Where the naive eval is fooled

Whole-record string equality fails every document, including a fully correct one in another format. "Is it valid JSON" passes most documents while the amount field is mostly wrong.

## Use it when / not when

- Use: document extraction, form filling, tool arguments: anywhere the output has named slots.
- Avoid: free-form prose. Nested or repeated line items need an alignment step first, which this prototype does not do.

## Cost in model calls

One call per document; scoring is free.

## Structure

```
main.go                  wiring: repository -> demo
internal/domain/         value types, no imports from other layers
internal/repository/     interface Invoices + in-memory fixtures (production: a versioned dataset store)
internal/service/        the metric, hand-written
internal/demo/           narrated scenarios, reads data only through the interface
```

Dependencies point inward: demo -> service, repository -> domain. The service functions take plain domain values, so they need no repository. There is no transport layer because nothing serves requests.

Reading order: `domain.go`, `repository.go`, `service/metric.go`, `demo.go`.

Built from scratch: typed normalisers, verdicts, per-field aggregation. Borrowed from the standard library: `encoding/json`, `strconv`, `time` (date parsing).

## Real use

- The categories and formulas follow the MUC / SemEval-2013 style as implemented by [nervaluate](https://github.com/MantisAI/nervaluate) (originally for named entities; applied here to invoice fields, and without its span-boundary schemas).

Simplified: "partial" means one text value contains the other as whole words; money is limited to two decimals.

## Try or break

- Change d2's vendor to `Blue` and see the verdict.
- Add a reply with an invented key; it lands in `(unknown)` as spurious.
