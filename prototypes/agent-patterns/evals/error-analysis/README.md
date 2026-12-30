# Error analysis and failure taxonomy

**Where the naive eval is fooled:** one quality score looks fine and says nothing about what to fix.

```
go run ./agent-patterns/evals/error-analysis      # from prototypes/
go test -race ./agent-patterns/evals/error-analysis/...
```

Add `-live` with `ANTHROPIC_API_KEY` set to use a real model (costs money; not exercised by the authors, and results will differ). The default replies are scripted, so the demo shows the measurement, not model intelligence.

## Flow

```
traces -> person writes free notes (open coding) -> notes grouped into categories (axial coding) -> count and risk -> next evaluator
```

## Concepts

| concept | where (under internal/) |
|---|---|
| closed category list, "other" bucket | service/service.go `Code` |
| ranking by severity-weighted frequency | service/service.go `Analyse` |
| new categories per batch | service/service.go `Discovery` |

## When to use

- Use it for: at the start of any eval effort, and again after big changes.
- Not for: never skip the reading; a model only helps with grouping.

**Cost in model calls:** 1 per failing trace.

## What real production does differently

It has a domain expert read real traces and revise the categories by hand. Here the notes are fixtures and the taxonomy is given. Flat discovery counts suggest, but do not prove, saturation.

## Try or break

- Remove one category from the repository and watch "other" grow.
- Sort by count instead of risk: what would you fix first?

## Layout

```
main.go        wiring
  internal/domain/
  internal/repository/
  internal/service/
  internal/demo/
```

Dependencies point inwards: demo -> service -> domain; the repository supplies fixtures behind an interface. There is no transport layer because nothing is served.

**Built from scratch:** grouping, ranking, discovery curve.

**Borrowed from the standard library:** `slices`, `strings` (plumbing, not the lesson).

**Reading order:** domain, repository, service, demo.

## Sources

- [error analysis FAQ (Husain, Shankar)](https://hamel.dev/blog/posts/evals-faq/why-is-error-analysis-so-important-in-llm-evals-and-how-is-it-performed.html)
- [Langfuse cookbook](https://langfuse.com/guides/cookbook/error-analysis-llm-applications)
