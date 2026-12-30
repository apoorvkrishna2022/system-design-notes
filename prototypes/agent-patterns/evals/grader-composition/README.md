# Grader composition: binary, weighted, hybrid

Offline by default: **all model replies are scripted**, so this shows how the eval works, not how good any model is. Every number printed is computed from those replies.

```
cd prototypes
go run ./agent-patterns/evals/grader-composition
go test -race ./agent-patterns/evals/grader-composition/...
```

A real model is used only if you pass `-live` with `ANTHROPIC_API_KEY` set (costs money; not tested).

## Flow

```
run --> state (gate, w=2) ---+
    --> no-leak (gate, w=1) --+--> binary:   every grader full marks
    --> tone judge (w=1) -----+--> weighted: mean >= 0.7
    --> brevity (w=1) --------+--> hybrid:   gates, then mean  --> PASS / FAIL / REVIEW
```

## When to use
One task has several qualities of different importance.

## When not to
A single deterministic check already decides the task.

## Cost in model calls
1 judge call per run; the other graders are code.

## Where a naive eval is fooled, and the handling
Weighted scoring passes a reply that leaks a card number. Binary fails a good but wordy one. Hybrid fixes both but still passes the rude reply (0.80 >= 0.7): weights and thresholds must be checked against human labels. An unparseable judge verdict is unknown, not a pass.

## Used in
- [Anthropic, Demystifying evals for AI agents](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents): weighted, binary and hybrid scoring; partial credit.
- [promptfoo assertions](https://promptfoo.dev/docs/configuration/expected-outputs/): assertion sets with thresholds.

## Layout
```
grader-composition/
  main.go               wiring only
  internal/domain/      types
  internal/repository/  dataset or suite behind a small interface
  internal/service/     eval logic
  internal/demo/        scripted model and narration
```
Dependencies: main -> demo -> service -> repository -> domain. There is no transport layer because nothing is served. Suggested reading order: domain, repository, service, demo.

**Built from scratch:** dataset, scoring and metrics. **Borrowed:** the standard library, and `agentkit` (model interface, fake, budget, trace).

## Limits
Judge verdicts are scripted. Six hand-made runs are an illustration, not a calibration set.
