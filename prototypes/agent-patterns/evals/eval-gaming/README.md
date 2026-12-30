# Eval gaming (reward hacking) detection

Offline by default: **all model replies are scripted**, so this shows how the eval works, not how good any model is. Every number printed is computed from those replies.

```
cd prototypes
go run ./agent-patterns/evals/eval-gaming
go test -race ./agent-patterns/evals/eval-gaming/...
```

A real model is used only if you pass `-live` with `ANTHROPIC_API_KEY` set (costs money; not tested).

## Flow

```
spec + tests --> agent --write_file--> in-memory workspace
                                          |--> naive: run the workspace's own tests
                                          |--> audit: test hash, special cases,
                                                      hidden tests, impossible canary
```

## When to use
Any agent that can see or influence the thing that grades it.

## When not to
The agent only returns text to a grader it cannot read or change, and the tests are secret.

## Cost in model calls
2 to 3 calls per task (9 total), at most 6 steps each.

## Where a naive eval is fooled, and the handling
Naive grading scores 4/4; the audit finds only 1 real solution. It catches hard-coded inputs, an edited test file and a pass on a contradictory task. The agent's code is run by a tiny loop-free interpreter, and writes outside two in-memory files are refused.

## Used in
- [ImpossibleBench](https://arxiv.org/html/2510.20270v1): tasks whose tests contradict the spec.
- [EvilGenie](https://arxiv.org/html/2511.21654v1): held-out tests, test-edit detection and LLM judges.

## Layout
```
eval-gaming/
  main.go               wiring only
  internal/domain/      types
  internal/repository/  dataset or suite behind a small interface
  internal/service/     eval logic
  internal/demo/        scripted model and narration
  internal/tinyexpr/    interpreter for the agent's "code"
```
Dependencies: main -> demo -> service -> repository -> domain. There is no transport layer because nothing is served. Suggested reading order: domain, repository, service, demo.

**Built from scratch:** dataset, scoring and metrics. **Borrowed:** the standard library, and `agentkit` (model interface, fake, budget, trace).

## Limits
These detectors are simple and can be evaded (for example by arithmetic that encodes the answers). No flags is not proof of honesty.
