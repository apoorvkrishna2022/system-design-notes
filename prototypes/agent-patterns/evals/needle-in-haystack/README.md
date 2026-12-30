# Long-context needle in a haystack

Offline by default: **all model replies are scripted**, so this shows how the eval works, not how good any model is. Every number printed is computed from those replies.

```
cd prototypes
go run ./agent-patterns/evals/needle-in-haystack
go test -race ./agent-patterns/evals/needle-in-haystack/...
```

A real model is used only if you pass `-live` with `ANTHROPIC_API_KEY` set (costs money; not tested).

## Flow

```
filler --> plant a code at depth d --> prompt (question last) --> model
                                                                   |
        grid[length][depth]  <------- exact-match score <----------+
```

## When to use
Before trusting long prompts: long documents, long agent histories, large retrieval contexts.

## When not to
As proof of long-context reasoning. Finding one planted string is shallow; multi-hop and aggregation need their own tests.

## Cost in model calls
1 call per grid cell (15) plus 1 multi-needle probe. Input tokens grow with length.

## Where a naive eval is fooled, and the handling
One short document scores 1. The grid shows the middle of long documents failing. A missing fact must be answered NOT_FOUND, and a substring scorer passes a reply that sprays extra codes.

## Used in
- [RULER](https://arxiv.org/html/2404.06654v2): multi-needle and harder long-context tasks.
- [Kamradt's needle-in-a-haystack tool](https://raw.githubusercontent.com/gkamradt/needle-in-a-haystack/HEAD/README.md): length by depth sweep.

## Layout
```
needle-in-haystack/
  main.go               wiring only
  internal/domain/      types
  internal/repository/  dataset or suite behind a small interface
  internal/service/     eval logic
  internal/demo/        scripted model and narration
```
Dependencies: main -> demo -> service -> repository -> domain. There is no transport layer because nothing is served. Suggested reading order: domain, repository, service, demo.

**Built from scratch:** dataset, scoring and metrics. **Borrowed:** the standard library, and `agentkit` (model interface, fake, budget, trace).

## Limits
The offline subject is a simulation that reads only the head and tail of the prompt. We planted that blind spot; it says nothing about any real model. Length is in words, not tokens.
