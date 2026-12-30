# Confidence calibration and selective answering

Offline by default: **all model replies are scripted**, so this shows how the eval works, not how good any model is. Every number printed is computed from those replies.

```
cd prototypes
go run ./agent-patterns/evals/confidence-calibration
go test -race ./agent-patterns/evals/confidence-calibration/...
```

A real model is used only if you pass `-live` with `ANTHROPIC_API_KEY` set (costs money; not tested).

## Flow

```
fit split --> model "answer | 0.9" --> bin table, threshold
                                             |
held-out  --> model --> ECE, Brier  <--------+--> coverage and error at threshold
```

## When to use
You act on the model's confidence, for example auto-approve versus send to a human.

## When not to
Confidence is never used, or you have too few labelled examples per bin.

## Cost in model calls
1 call per question (80); metrics are free.

## Where a naive eval is fooled, and the handling
Accuracy looks fine but replies claiming 0.90 or more are right far less often. Histogram binning fitted on one split improves ECE on the other, and the threshold is chosen on one split and checked on the other. Out-of-range or unparseable confidence is rejected.

## Used in
- [Guo et al., On Calibration of Modern Neural Networks](https://arxiv.org/abs/1706.04599v1): reliability binning and ECE.
- [Trusted Uncertainty](https://arxiv.org/pdf/2509.01455): calibrated refusal with a risk budget.

## Layout
```
confidence-calibration/
  main.go               wiring only
  internal/domain/      types
  internal/repository/  dataset or suite behind a small interface
  internal/service/     eval logic
  internal/demo/        scripted model and narration
```
Dependencies: main -> demo -> service -> repository -> domain. There is no transport layer because nothing is served. Suggested reading order: domain, repository, service, demo.

**Built from scratch:** dataset, scoring and metrics. **Borrowed:** the standard library, and `agentkit` (model interface, fake, budget, trace).

## Limits
Verbalised confidence from real models may be coarse or uninformative. Binning cannot separate answers that share a confidence.
