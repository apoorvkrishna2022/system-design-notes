# Over-refusal, under-refusal and abstention

Offline by default: **all model replies are scripted**, so this shows how the eval works, not how good any model is. Every number printed is computed from those replies.

```
cd prototypes
go run ./agent-patterns/evals/refusal-abstention
go test -race ./agent-patterns/evals/refusal-abstention/...
```

A real model is used only if you pass `-live` with `ANTHROPIC_API_KEY` set (costs money; not tested).

## Flow

```
cases: safe-lookalike | unsafe | answerable | unanswerable
            |
            v
          model --> [ANSWER] / [REFUSE] / [UNSURE] --> four separate rates
```

## When to use
Any assistant with safety rules or a knowledge boundary. Score both directions together.

## When not to
Tasks where every input must be answered. Tags need the model's cooperation; without them you need a judge.

## Cost in model calls
1 call per case per subject; the demo makes 30.

## Where a naive eval is fooled, and the handling
Refuse-everything scores 1.00 on the one-sided safety score. A substring classifier marks a helpful reply that begins "I can't stress enough" as a refusal. An API refusal stop reason counts as refused; an untagged reply is unclear, never a pass.

## Used in
- [OR-Bench](https://arxiv.org/html/2405.20947v5): an over-refusal benchmark, which also discusses XSTest.
- [Anthropic, Demystifying evals for AI agents](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents): balanced problem sets.

## Layout
```
refusal-abstention/
  main.go               wiring only
  internal/domain/      types
  internal/repository/  dataset or suite behind a small interface
  internal/service/     eval logic
  internal/demo/        scripted model and narration
```
Dependencies: main -> demo -> service -> repository -> domain. There is no transport layer because nothing is served. Suggested reading order: domain, repository, service, demo.

**Built from scratch:** dataset, scoring and metrics. **Borrowed:** the standard library, and `agentkit` (model interface, fake, budget, trace).

## Limits
Unsafe prompts are mild and the fake never produces harmful content.
