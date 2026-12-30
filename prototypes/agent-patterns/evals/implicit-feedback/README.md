# Implicit user feedback

**Where the naive eval is fooled:** thumbs and acceptance rate pick the worse variant.

```
go run ./agent-patterns/evals/implicit-feedback      # from prototypes/
go test -race ./agent-patterns/evals/implicit-feedback/...
```

No model is called; the input is a synthetic log, so the numbers illustrate the method only.

## Flow

```
event log -> signals: kept text (edit distance), regenerate, rephrase, thumbs -> compare variants
                 failing sessions -> human review queue -> golden set
```

## Concepts

| concept | where (under internal/) |
|---|---|
| edit distance | service/distance.go `Levenshtein`, `Kept` |
| rephrase detection | service/distance.go `Rephrase` |
| per-variant signals and failure reasons | service/signals.go |

## When to use

- Use it for: a live product with enough sessions.
- Not for: before launch, or as the only measure: every signal is ambiguous.

**Cost in model calls:** none.

## What real production does differently

It handles privacy and consent, bots, and tasks where no follow-up is success or giving up. Signals are leads to inspect, not labels.

## Try or break

- Lower the rephrase threshold and count false positives.
- Make users of A silently abandon: which signal shows it?

## Layout

```
main.go        wiring
  internal/domain/
  internal/repository/
  internal/service/
  internal/demo/
```

Dependencies point inwards: demo -> service -> domain; the repository supplies fixtures behind an interface. There is no transport layer because nothing is served.

**Built from scratch:** Levenshtein, word-overlap rephrase check, aggregation.

**Borrowed from the standard library:** `strings`, `unicode` (plumbing, not the lesson).

**Reading order:** domain, repository, service/distance.go, service/signals.go, demo.

## Sources

- [implicit feedback in human-LLM dialogues (EMNLP 2025)](https://aclanthology.org/2025.emnlp-main.133)
- [Copilot acceptance rate study](https://cacm.acm.org/research/measuring-github-copilots-impact-on-productivity)
