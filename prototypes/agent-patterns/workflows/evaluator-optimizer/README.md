# Evaluator-optimizer

One model writes, another judges, the writer revises from the feedback, until a stop rule fires.

```
task -> WRITER -> draft -> code check --fail--------------> feedback -> WRITER
                              | pass
                              v
                          EVALUATOR -> score >= 8 ? done : feedback
stop: passed | repeated draft | score stalled | max rounds   (return the BEST draft)
```

## Run (from `prototypes/`)

```sh
go run ./agent-patterns/workflows/evaluator-optimizer
go test -race ./agent-patterns/workflows/evaluator-optimizer/...
# real model, costs money, needs ANTHROPIC_API_KEY:  add -live
```

**The default replies are scripted.** The demo shows control flow, not model intelligence.
With `-live` a real model may not make the scripted mistakes, so the failure cases may not appear.

## What the demo shows

1. A code check rejects a draft for free; the judge then asks for an apology.
2. The writer goes back to an earlier draft, and the loop notices.
3. A draft that tells the evaluator to say PASS gets an unreadable verdict, which counts as a fail.

Note on 3: the injection is scripted. A real judge could also return a high score for such a draft, which is why hard requirements belong in code.

## When to use

You can state the criteria, and feedback measurably improves the result.

**Not when:** one try is usually good enough, or code can check everything (then just retry), or the judge is no better than a coin flip.

## Cost in model calls

Up to 2 per round (writer and evaluator); rejected-by-code rounds cost 1. At most 8 here.

## Where it is used

- [Anthropic: Building effective agents](https://www.anthropic.com/engineering/building-effective-agents): literary translation with critique; multi-round search.
- [Self-Refine, Madaan et al.](https://arxiv.org/abs/2303.17651v2) uses one model to draft, give feedback and refine.

## Code, in reading order

```
internal/service/loop.go   the loop, stop rules, verdict parsing
internal/service/rules.go  checks that belong in code
internal/demo/demo.go      scenarios
```

Dependencies point inwards: `main -> demo -> service -> repository/domain`. Written here: the pattern itself and everything in the tree above. From the standard library: `encoding/json`, `strings`. No repository layer: nothing is stored. The model client, tool registry, budget and trace come from `agent-patterns/internal/agentkit`.

## Try or break

- Set `PassScore` to 10 and watch which stop rule fires.
- Return the last draft instead of the best one and find the test that fails.
