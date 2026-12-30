# Skeleton-of-thought

One call writes a short numbered outline; each point is then expanded by its own call, in parallel; results are joined in outline order. Its aim is latency.

**The model is a script.** Every reply is written in advance, so this shows control flow, not model intelligence. Checks, tool results, scores and counts are computed by the code.

```bash
cd prototypes
go run ./agent-patterns/reasoning/skeleton-of-thought           # offline, free, deterministic
go test -race ./agent-patterns/reasoning/skeleton-of-thought/...
```

`-live` (with `ANTHROPIC_API_KEY` set) uses a real model and costs money. It has not been run.

## Control flow

```
question -> [skeleton] -> 1. 2. 3.
                           |  |  |     concurrent calls (bounded)
                          [p1][p2][p3]
                            \  |  /
                      join in outline order
```

## When to use

Long answers made of independent sections: overviews, comparisons, FAQs.

**When not to:** Step-by-step reasoning where point 3 depends on point 2. Parallel writers cannot see each other, so they may repeat or contradict.

**Cost in model calls:** 1 + one call per point. Same number of calls as sequential expansion; only wall time changes (demo: about 600 ms vs 200 ms, with simulated 200 ms latency).

## Failure cases shown

One expansion fails twice and is marked as missing while the others are kept. Outlines over 5 points are trimmed; prose with no numbered points is an error.

## Layout

```
main.go        wiring only
internal/
  service/     Skeleton, Expand (bounded concurrency), Write
  demo/        simulated latency, scripted scenarios
  (no domain/ or repository/: nothing is stored)
```

Dependencies point one way: `main -> demo -> service -> agentkit`. `agentkit` is the shared core (model interface, fake, budget, trace).
No transport layer: this is a command-line demo.

Built from scratch: the control loop, parsers, checks and stores above. Borrowed from the standard library: string, regexp, sorting and concurrency basics, plus the shared `agentkit`.

Suggested reading order: `internal/demo`, then `internal/service`, then what it calls.

## Papers and products

- [Ning et al., Skeleton-of-Thought](https://arxiv.org/abs/2307.15337)

## Try to break it

- Set `Concurrency` to 2 and predict the elapsed time before running.
