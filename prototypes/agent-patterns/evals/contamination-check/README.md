# Benchmark contamination checks

**Where the naive eval is fooled:** a high score comes from memorised answers.

```
go run ./agent-patterns/evals/contamination-check      # from prototypes/
go test -race ./agent-patterns/evals/contamination-check/...
```

Add `-live` with `ANTHROPIC_API_KEY` set to use a real model (costs money; not exercised by the authors, and results will differ). The default replies are scripted, so the demo shows the measurement, not model intelligence.

## Flow

```
items -> model -> score          \
items with new numbers -> score  -+-> gap + McNemar test
corpus (if available) -> canary string, n-gram overlap
```

## Concepts

| concept | where (under internal/) |
|---|---|
| n-gram overlap | service/service.go `NGramOverlap` |
| canary string | service/service.go `HasCanary` |
| paired variant probe | service/service.go `Probe` |
| exact McNemar test | service/service.go `McNemar` |

## When to use

- Use it for: picking a model on public benchmarks, or publishing your own test set.
- Not for: your eval set is private and fresh, drawn from your own traffic.

**Cost in model calls:** 2 per item.

## What real production does differently

It uses many more items and several variants each. A gap can also mean the variants are harder, and no detected overlap does not prove the data is clean.

## Try or break

- Change the n-gram length to 3 and 13.
- Give the items different wording: what happens to the 30% floor?

## Layout

```
main.go        wiring
  internal/domain/
  internal/repository/
  internal/service/
  internal/demo/
```

Dependencies point inwards: demo -> service -> domain; the repository supplies fixtures behind an interface. There is no transport layer because nothing is served.

**Built from scratch:** n-gram index, canary search, McNemar test.

**Borrowed from the standard library:** `math`, `strings` (plumbing, not the lesson).

**Reading order:** domain, repository, service, demo.

## Sources

- [how to measure contamination (ConTAM)](https://arxiv.org/html/2411.03923v1)
- [taxonomy of contamination and mitigations](https://arxiv.org/pdf/2608.29463)
