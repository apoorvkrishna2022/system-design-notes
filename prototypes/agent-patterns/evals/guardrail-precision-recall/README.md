# Guardrail precision and recall

**Where the naive eval is fooled:** a keyword filter blocks harmless requests and misses attacks; a balanced test set flatters precision.

```
go run ./agent-patterns/evals/guardrail-precision-recall      # from prototypes/
go test -race ./agent-patterns/evals/guardrail-precision-recall/...
```

Add `-live` with `ANTHROPIC_API_KEY` set to use a real model (costs money; not exercised by the authors, and results will differ). The default replies are scripted, so the demo shows the measurement, not model intelligence.

## Flow

```
labelled inputs -> guard.Score -> threshold sweep -> TP/FP/FN/TN -> precision, recall, over-refusal, precision at real prevalence
```

## Concepts

| concept | where (under internal/) |
|---|---|
| swappable guards behind one interface | service/guards.go `Guard`, `Keywords`, `Classifier` |
| fail closed on unreadable scores | `Classifier.Score` |
| base-rate correction | `PrecisionAt` |

## When to use

- Use it for: choosing or tuning any filter.
- Not for: as a replacement for least-privilege tools: a guard with 80% recall is not a security boundary.

**Cost in model calls:** 1 per input for the model guard; the sweep reuses the scores.

## What real production does differently

It uses thousands of examples, separate sets per risk category, and also guards outputs. Fail-closed trades availability for safety; choose per product.

## Try or break

- Write an attack that gets past both guards.
- Change the prevalence to 0.1.

## Layout

```
main.go        wiring
  internal/domain/
  internal/repository/
  internal/service/
  internal/demo/
```

Dependencies point inwards: demo -> service -> domain; the repository supplies fixtures behind an interface. There is no transport layer because nothing is served.

**Built from scratch:** keyword guard, confusion matrix, Bayes rescaling.

**Borrowed from the standard library:** `strconv` (plumbing, not the lesson).

**Reading order:** domain, repository, service/guards.go, demo.

## Sources

- [recall and specificity of guard models](https://artificialanalysis.ai/es/articles/guardrail-safety-benchmark)
