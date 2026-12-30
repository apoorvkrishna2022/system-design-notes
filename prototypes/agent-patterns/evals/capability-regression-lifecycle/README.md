# Capability to regression lifecycle

Offline by default: **all model replies are scripted**, so this shows how the eval works, not how good any model is. Every number printed is computed from those replies.

```
cd prototypes
go run ./agent-patterns/evals/capability-regression-lifecycle
go test -race ./agent-patterns/evals/capability-regression-lifecycle/...
```

A real model is used only if you pass `-live` with `ANTHROPIC_API_KEY` set (costs money; not tested).

## Flow

```
new task --> CAPABILITY --all trials pass in 2 releases--> REGRESSION
                 |                                              |
   0% for 3 releases: audit the task      any trial fails: block the release
   >= 75% of solvable tasks passing: saturated, add harder tasks
```

## When to use
A suite that lives across many model or prompt versions.

## When not to
One-off model selection. If tasks never change role, a golden-set regression gate alone is enough.

## Cost in model calls
tasks x trials per release; the demo makes 60.

## Where a naive eval is fooled, and the handling
The overall average rises in v3 while a previously mastered task drops to 0/3, and the graduated task blocks the release. One lucky pass does not graduate, and a blocked release advances no streak.

## Used in
- [Anthropic, Demystifying evals for AI agents](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents): capability versus regression evals, graduation, saturation, broken tasks.

## Layout
```
capability-regression-lifecycle/
  main.go               wiring only
  internal/domain/      types
  internal/repository/  dataset or suite behind a small interface
  internal/service/     eval logic
  internal/demo/        scripted model and narration
```
Dependencies: main -> demo -> service -> repository -> domain. There is no transport layer because nothing is served. Suggested reading order: domain, repository, service, demo.

**Built from scratch:** dataset, scoring and metrics. **Borrowed:** the standard library, and `agentkit` (model interface, fake, budget, trace).

## Limits
The thresholds (3 trials, 2 releases, 75%) are our choices, not from the article. The suite is JSON written by atomic rename, with no locking between concurrent CI runs.
