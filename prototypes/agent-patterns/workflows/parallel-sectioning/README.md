# Parallelization: sectioning

Split a job into independent parts, run one focused call per part at the same time, and combine in code.

```
            +-> security    --+
diff -------+-> performance --+--> code: any failure -> INCOMPLETE
            +-> errors      --+          any issue   -> CHANGES REQUESTED
```

## Run (from `prototypes/`)

```sh
go run ./agent-patterns/workflows/parallel-sectioning
go test -race ./agent-patterns/workflows/parallel-sectioning/...
# real model, costs money, needs ANTHROPIC_API_KEY:  add -live
```

**The default replies are scripted.** The demo shows control flow, not model intelligence.
With `-live` a real model may not make the scripted mistakes, so the failure cases may not appear.

## What the demo shows

1. The same three calls run one at a time, then together. The demo adds a 100 ms delay per call to the fake and measures the difference.
2. Token cost is identical; only waiting time changes.
3. One reviewer fails, so the report is INCOMPLETE rather than silently clean.

## When to use

Parts do not need each other, and each does better with its own focused prompt (for example a guardrail screen beside the main answer).

**Not when:** later parts depend on earlier ones, or you are short of rate limit: parallel calls arrive all at once.

## Cost in model calls

One per section (3). Latency is roughly the slowest call instead of the sum.

## Where it is used

- [Anthropic: Building effective agents](https://www.anthropic.com/engineering/building-effective-agents): a separate model screening input for guardrails; one call per aspect in evaluations.
- [Skeleton-of-Thought](https://arxiv.org/abs/2307.15337) writes an outline, then expands the points in parallel to cut latency.

## Code, in reading order

```
internal/service/review.go  bounded fan-out, stable order, verdict
internal/demo/demo.go       scenarios and the simulated latency
```

Dependencies point inwards: `main -> demo -> service -> repository/domain`. Written here: the pattern itself and everything in the tree above. From the standard library: `sync`, `time`. No repository layer: nothing is stored. The model client, tool registry, budget and trace come from `agent-patterns/internal/agentkit`.

## Try or break

- Set the limit to 2 and predict the time before running.
- Make `Verdict` ignore errors and see which test fails.
