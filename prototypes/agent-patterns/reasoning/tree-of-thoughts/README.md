# Tree of Thoughts

Instead of one line of reasoning, propose several next steps, have the model rate each resulting state, keep the best few (beam), and continue. Shown on the Game of 24.

**The model is a script.** Every reply is written in advance, so this shows control flow, not model intelligence. Checks, tool results, scores and counts are computed by the code.

```bash
cd prototypes
go run ./agent-patterns/reasoning/tree-of-thoughts           # offline, free, deterministic
go test -race ./agent-patterns/reasoning/tree-of-thoughts/...
```

`-live` (with `ANTHROPIC_API_KEY` set) uses a real model and costs money. It has not been run.

## Control flow

```
           {4 9 10 13}
        /       |        \
 {10 13 13}  {4 4 10}  {6 9 13}     propose -> validate and compute -> rate
    0.9         0.8       0.7       keep the best `width`
     |           |
  {3 13}       {4 6} -> {24}
```

## When to use

Puzzles and planning where early choices can be dead ends and a partial state can be judged.

**When not to:** No way to judge partial states, or cost matters: calls multiply with width and branching.

**Cost in model calls:** Per level and kept state: 1 proposal call + 1 rating call per legal child (the last level is judged by code). Demo: 8 calls at width 1 (fails), 11 at width 2.

## Failure cases shown

The rater over-values a dead end, so width 1 fails and width 2 succeeds. A proposal using a number that is not available is rejected; the program computes every result itself.

## Layout

```
main.go        wiring only
internal/
  domain/      Node, Apply (legal moves)
  repository/  Tree interface, in-memory
  service/     breadth-first beam search
  demo/        script keyed by state
```

Dependencies point one way: `main -> demo -> service -> repository -> domain`. `agentkit` is the shared core (model interface, fake, budget, trace).
No transport layer: this is a command-line demo.

Built from scratch: the control loop, parsers, checks and stores above. Borrowed from the standard library: string, regexp, sorting and concurrency basics, plus the shared `agentkit`.

Suggested reading order: `internal/demo`, then `internal/service`, then what it calls.

## Papers and products

- [Yao et al., Tree of Thoughts](https://arxiv.org/abs/2305.10601)
- Authors' code, linked from the paper page: https://github.com/princeton-nlp/tree-of-thought-llm

## Try to break it

- Change the dead end's rating to 0.1 and width 1 succeeds or fails depending on the next best.
