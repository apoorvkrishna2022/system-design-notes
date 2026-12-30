# Synthetic test-case generation

**Where the naive eval is fooled:** taking the first N combinations never reaches the buggy one.

```
go run ./agent-patterns/evals/synthetic-testgen      # from prototypes/
go test -race ./agent-patterns/evals/synthetic-testgen/...
```

Add `-live` with `ANTHROPIC_API_KEY` set to use a real model (costs money; not exercised by the authors, and results will differ). The default replies are scripted, so the demo shows the measurement, not model intelligence.

## Flow

```
dimensions -> valid tuples -> farthest-point sample -> model writes query -> filter (empty, long, near-duplicate) -> test set
```

## Concepts

| concept | where (under internal/) |
|---|---|
| cross product with constraints | service/sample.go `Product` |
| diverse sampling | service/sample.go `FarthestPoint` |
| coverage measure | service/sample.go `PairCoverage` |
| trigram de-duplication | service/generate.go `Similarity`, `Accept` |

## When to use

- Use it for: before launch, or for rare combinations that real logs do not contain yet.
- Not for: you have plenty of real traffic: sample that first. Synthetic data says nothing about how often a failure happens.

**Cost in model calls:** 1 per generated case.

## What real production does differently

It has people choose the dimensions, review samples by hand and mix in real traffic. It also checks that each query really matches its tuple, which this prototype does not.

## Try or break

- Change `n` in demo.go and watch coverage for both samplers.
- Add a fifth dimension: the product grows fast, the budget does not.

## Layout

```
main.go        wiring
  internal/domain/
  internal/repository/
  internal/service/
  internal/demo/
```

Dependencies point inwards: demo -> service -> domain; the repository supplies fixtures behind an interface. There is no transport layer because nothing is served.

**Built from scratch:** cross product, farthest-point sampling, pair coverage, trigram Jaccard.

**Borrowed from the standard library:** `strings` (plumbing, not the lesson).

**Reading order:** domain, repository, service/sample.go, service/generate.go, demo.

## Sources

- [dimensions, tuples, queries](https://hamel.dev/blog/posts/evals-faq/what-is-the-best-approach-for-generating-synthetic-data.html)
- [Ragas test set generation](https://docs.ragas.io/en/latest/concepts/test_data_generation/rag/)
