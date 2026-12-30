# Least-to-most prompting

Stage 1 decomposes the problem into subproblems ordered simplest first. Stage 2 solves them in that order with earlier solutions in the prompt. The plan and composition checks are this prototype's additions.

**The model is a script.** Every reply is written in advance, so this shows control flow, not model intelligence. Checks, tool results, scores and counts are computed by the code.

```bash
cd prototypes
go run ./agent-patterns/reasoning/least-to-most           # offline, free, deterministic
go test -race ./agent-patterns/reasoning/least-to-most/...
```

`-live` (with `ANTHROPIC_API_KEY` set) uses a real model and costs money. It has not been run.

## Control flow

```
question -> [decompose] -> plan -> CheckPlan (parts only, simplest first, ends in question)
                                    |
          for each part: stored? reuse : [solve] with earlier solutions
                                    -> solved parts still present? -> store
```

## When to use

Problems built from smaller copies of themselves, especially longer than your examples.

**When not to:** Subproblems that are independent (run them in parallel) or unknown in advance (use ReAct or plan-and-execute style).

**Cost in model calls:** 1 + one call per new subproblem (7 in the demo, 2 for the follow-up thanks to reuse). At most 8 subproblems, each retried once.

## Failure cases shown

One shot gets the order of "after" wrong. A composed answer that loses a repetition is rejected. A plan that does not end in the question is refused. The composition check looks for presence, not order, so a wrong order in the last step would pass it.

## Layout

```
main.go        wiring only
internal/
  repository/  Solutions interface (memo, stands for a cache)
  service/     CheckPlan, decompose, step
  demo/        command interpreter used only for grading, scripted scenarios
  (no domain/: problems and answers are strings)
```

Dependencies point one way: `main -> demo -> service -> repository`. `agentkit` is the shared core (model interface, fake, budget, trace).
No transport layer: this is a command-line demo.

Built from scratch: the control loop, parsers, checks and stores above. Borrowed from the standard library: string, regexp, sorting and concurrency basics, plus the shared `agentkit`.

Suggested reading order: `internal/demo`, then `internal/service`, then what it calls.

## Papers and products

- [Zhou et al., Least-to-Most Prompting](https://arxiv.org/abs/2205.10625): includes the SCAN command benchmark that the demo's toy language imitates

## Try to break it

- Swap the two halves in the last scripted answer and see the check miss it.
