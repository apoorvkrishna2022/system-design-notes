# Drift detection

**Where the naive eval is fooled:** the mean score is unchanged while the distribution split in two.

```
go run ./agent-patterns/evals/drift-detection      # from prototypes/
go test -race ./agent-patterns/evals/drift-detection/...
```

Add `-live` with `ANTHROPIC_API_KEY` set to use a real model (costs money; not exercised by the authors, and results will differ). The default replies are scripted, so the demo shows the measurement, not model intelligence.

## Flow

```
launch window --+--> KS / PSI (scores), PSI (intents), unseen words (text) --> alert -> sample and grade
this week ------+
fixed probes -> today's model -> compare with recorded answers
```

## Concepts

| concept | where (under internal/) |
|---|---|
| PSI | service/stats.go `psi`, `PSINumeric`, `PSICategorical` |
| Kolmogorov-Smirnov | service/stats.go `KS` |
| text drift proxy | service/stats.go `NewWords` |
| provider model change | service/probe.go `Probe` |

## When to use

- Use it for: any long-running deployment, especially with a hosted model that can change.
- Not for: windows are tiny; statistics are noise.

**Cost in model calls:** 1 per probe; statistics are free.

## What real production does differently

It compares embeddings rather than new words, tunes thresholds on history and runs probes on a schedule. Exact-match probes are too strict for free text.

## Try or break

- Set the current window equal to the reference and check nothing alerts.
- Try 5 and 50 bins in the small-sample case.

## Layout

```
main.go        wiring
  internal/domain/
  internal/repository/
  internal/service/
  internal/demo/
```

Dependencies point inwards: demo -> service -> domain; the repository supplies fixtures behind an interface. There is no transport layer because nothing is served.

**Built from scratch:** PSI, two-sample KS, unseen-word rate, probes.

**Borrowed from the standard library:** `math`, `slices`, `math/rand/v2` (seeded fixtures) (plumbing, not the lesson).

**Reading order:** domain, repository, service/stats.go, service/probe.go, demo.

## Sources

- [embedding sensitivity to data drift](https://arxiv.org/html/2312.02337v1)
