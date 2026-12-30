# Task validation: evaluating the eval

Offline by default: **all model replies are scripted**, so this shows how the eval works, not how good any model is. Every number printed is computed from those replies.

```
cd prototypes
go run ./agent-patterns/evals/task-validation
go test -race ./agent-patterns/evals/task-validation/...
```

A real model is used only if you pass `-live` with `ANTHROPIC_API_KEY` set (costs money; not tested).

## Flow

```
task + grader --> reference solutions must PASS --+
              --> known-bad outputs must FAIL ----+--> findings (no model calls)
              --> model trials: 0%? read the prompt and transcripts
```

## When to use
Before adding a task to a suite, and whenever a score is surprising.

## When not to
Do not skip it; only its depth should vary.

## Cost in model calls
The audit is free; trials cost tasks x n (15).

## Where a naive eval is fooled, and the handling
A 0% rate looks like a weak model but comes from a too-strict grader, a missing reference solution or an unstated answer; a 100% rate hides a grader that accepts wrong answers. The unstated answer passes the automated audit, so a human still has to read the task.

## Used in
- [Anthropic, Demystifying evals for AI agents](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents): reference solutions, and 0% as a sign of a broken task.

## Layout
```
task-validation/
  main.go               wiring only
  internal/domain/      types
  internal/repository/  dataset or suite behind a small interface
  internal/service/     eval logic
  internal/demo/        scripted model and narration
```
Dependencies: main -> demo -> service -> repository -> domain. There is no transport layer because nothing is served. Suggested reading order: domain, repository, service, demo.

**Built from scratch:** dataset, scoring and metrics. **Borrowed:** the standard library, and `agentkit` (model interface, fake, budget, trace).

## Limits
Known-bad outputs are hand-written; they only catch the failures someone thought of.
