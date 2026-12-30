# Graph of Thoughts

Thoughts are vertices in a directed acyclic graph. Unlike a tree, two thoughts can merge into one. Here: split a list, sort each part (keep the best candidate), merge pairwise, refine whatever scores badly.

**The model is a script.** Every reply is written in advance, so this shows control flow, not model intelligence. Checks, tool results, scores and counts are computed by the code.

```bash
cd prototypes
go run ./agent-patterns/reasoning/graph-of-thoughts           # offline, free, deterministic
go test -race ./agent-patterns/reasoning/graph-of-thoughts/...
```

`-live` (with `ANTHROPIC_API_KEY` set) uses a real model and costs money. It has not been run.

## Control flow

```
            input
      /     |     |     \
  sort    sort  sort   sort      (k candidates, keep best)
      \     /      \     /
       merge        merge        two parents each
           \        /
              merge -> refine (only while errors > 0, max 2)
```

## When to use

Tasks that split into parts whose results must be combined, with a cheap way to score a result.

**When not to:** No natural merge or score. For real sorting, call a sort function: this is a teaching task.

**Cost in model calls:** About (parts x candidates) + merges + refines. Demo: 10 calls.

## Failure cases shown

One-shot sorting loses and duplicates numbers. In the graph, scripted mistakes (a lost number, a swap, a dropped duplicate) are caught by the score and repaired. If refinement never helps, the best vertex is returned with its error count, so check `Errors`.

## Layout

```
main.go        wiring only
internal/
  domain/      Thought, Score
  repository/  Graph interface (refuses unknown parents, so no cycles)
  service/     the graph of operations
  demo/        scripted scenarios
```

Dependencies point one way: `main -> demo -> service -> repository -> domain`. `agentkit` is the shared core (model interface, fake, budget, trace).
No transport layer: this is a command-line demo.

Built from scratch: the control loop, parsers, checks and stores above. Borrowed from the standard library: string, regexp, sorting and concurrency basics, plus the shared `agentkit`.

Suggested reading order: `internal/demo`, then `internal/service`, then what it calls.

## Papers and products

- [Besta et al., Graph of Thoughts](https://arxiv.org/abs/2308.09687)
- [Official implementation](https://raw.githubusercontent.com/spcl/graph-of-thoughts/main/README.md)

## Try to break it

- Run the sorts and same-level merges in goroutines with distinct agent names.
