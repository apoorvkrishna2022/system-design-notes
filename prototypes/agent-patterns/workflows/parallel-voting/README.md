# Parallelization: voting

Ask the same question several ways and apply a threshold chosen in code.

```
            +-> voter "literal" --+
comment ----+-> voter "context" --+--> tally (FLAG / SAFE / abstain) --> at least k flags?
            +-> voter "target"  --+                                  cannot tell -> human
```

## Run (from `prototypes/`)

```sh
go run ./agent-patterns/workflows/parallel-voting
go test -race ./agent-patterns/workflows/parallel-voting/...
# real model, costs money, needs ANTHROPIC_API_KEY:  add -live
```

**The default replies are scripted.** The demo shows control flow, not model intelligence.
With `-live` a real model may not make the scripted mistakes, so the failure cases may not appear.

## What the demo shows

1. The same votes scored with k = 1, 2, 3: precision and recall are computed from the labelled set.
2. An unreadable reply is an abstention, and if it could change the result nobody guesses.
3. A sarcastic insult that all voters miss: voting cannot fix a shared blind spot.

The verdicts are invented and the set has 6 items, so the numbers show the method only.
Precision and recall leave out undecided items; the undecided count is printed beside them.

## When to use

One judgement matters enough to pay several times, and you want to tune false positives against false negatives.

**Not when:** the voters make the same mistakes, or the answer is open text that cannot be counted.

## Cost in model calls

Voters x items (3 x 6 = 18). Trying another threshold on stored votes costs nothing.

## Where it is used

- [Anthropic: Building effective agents](https://www.anthropic.com/engineering/building-effective-agents): several prompts reviewing code for vulnerabilities; content moderation with vote thresholds.
- [Self-consistency, Wang et al.](https://arxiv.org/abs/2203.11171) samples several reasoning paths and takes the most consistent answer.

## Code, in reading order

```
internal/domain/domain.go        labelled comment
internal/repository/comments.go  Comments: the labelled set
internal/service/vote.go         voters, tally, threshold rule
internal/service/score.go        precision and recall
internal/demo/demo.go            scripted verdicts
```

Dependencies point inwards: `main -> demo -> service -> repository/domain`. Written here: the pattern itself and everything in the tree above. From the standard library: `sync`, `strings`. The model client, tool registry, budget and trace come from `agent-patterns/internal/agentkit`.

## Try or break

- Add two voters and a threshold of 3 of 5.
- Make all three prompts identical. With a real model, what happens to their disagreement?
