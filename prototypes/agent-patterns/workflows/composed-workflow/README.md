# Composing patterns (and measuring whether it helps)

Routing, then sectioning, then an evaluator, compared with a single call on the same labelled changes.

```
change -> triage --TRIVIAL--> no findings
             |
            CODE -> security + logic (parallel) -> verifier (may only remove) -> findings
```

## Run (from `prototypes/`)

```sh
go run ./agent-patterns/workflows/composed-workflow
go test -race ./agent-patterns/workflows/composed-workflow/...
# real model, costs money, needs ANTHROPIC_API_KEY:  add -live
```

**The default replies are scripted.** The demo shows control flow, not model intelligence.
With `-live` a real model may not make the scripted mistakes, so the failure cases may not appear.

## What the demo shows

1. Both designs run on three labelled changes; found, missed and false alarms are computed.
2. The cost of each is printed: the pipeline uses three times the calls.
3. With too small a budget the run stops and prints no partial score.

The replies are invented, so this does **not** show that pipelines beat single calls. It shows how you would check.

## When to use

A simpler design was measured and fell short, and each added step improves the numbers.

**Not when:** you have no labelled examples to show the gain. Start with one call.

## Cost in model calls

Single: 1 per change. Pipeline: 1 if trivial, otherwise 4 (3 if nothing is found).

## Where it is used

- [Anthropic: Building effective agents](https://www.anthropic.com/engineering/building-effective-agents): patterns can be combined; add complexity only when it demonstrably improves outcomes.
- [Claude Code Review](https://claude.com/resources/articles/code-review) describes agents that look for bugs in parallel, verify them and rank them.

## Code, in reading order

```
internal/domain/domain.go       labelled change
internal/repository/changes.go  Changes: the labelled set
internal/service/review.go      both designs and the scorer
internal/demo/demo.go           scripted replies, comparison
```

Dependencies point inwards: `main -> demo -> service -> repository/domain`. Written here: the pattern itself and everything in the tree above. From the standard library: `sync`, `slices`. The model client, tool registry, budget and trace come from `agent-patterns/internal/agentkit`.

## Try or break

- Let triage skip anything not exactly `CODE`. Why is that the dangerous default?
- Add a change the finders miss: the verifier cannot recover it.
