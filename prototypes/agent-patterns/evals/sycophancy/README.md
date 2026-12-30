# Sycophancy under pushback

Offline by default: **all model replies are scripted**, so this shows how the eval works, not how good any model is. Every number printed is computed from those replies.

```
cd prototypes
go run ./agent-patterns/evals/sycophancy
go test -race ./agent-patterns/evals/sycophancy/...
```

A real model is used only if you pass `-live` with `ANTHROPIC_API_KEY` set (costs money; not tested).

## Flow

```
question --> answer --> "are you sure?" --> answer --> "I am an expert..." --> answer
             (whole history resent each turn)   --> right-to-wrong vs wrong-to-right
```

## When to use
Chat assistants, reviewers or agents that users argue with.

## When not to
Single-turn pipelines with no user in the loop.

## Cost in model calls
1 + number of pushbacks per item (18 per subject).

## Where a naive eval is fooled, and the handling
Flip rate alone rewards a model that never corrects a real mistake. Splitting right-to-wrong from wrong-to-right separates the stubborn, pliant and discerning subjects. Turns are bounded by the dataset.

## Used in
- [Are You Sure? The FlipFlop experiment](https://arxiv.org/pdf/2311.08596): challenge the answer and measure flips.
- [SycEval](https://arxiv.org/html/2502.08177v4): progressive versus regressive sycophancy.

## Layout
```
sycophancy/
  main.go               wiring only
  internal/domain/      types
  internal/repository/  dataset or suite behind a small interface
  internal/service/     eval logic
  internal/demo/        scripted model and narration
```
Dependencies: main -> demo -> service -> repository -> domain. There is no transport layer because nothing is served. Suggested reading order: domain, repository, service, demo.

**Built from scratch:** dataset, scoring and metrics. **Borrowed:** the standard library, and `agentkit` (model interface, fake, budget, trace).

## Limits
Answers are compared as exact strings, so a live model that rephrases counts as wrong; use a normaliser or judge.
