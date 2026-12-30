# Hierarchical task decomposition (as needed)

Try a task directly; split it only if that fails, and recurse.

**The replies are scripted.** The default run uses a fake model whose answers were written in advance, so it shows the control flow, not model intelligence. Tool results and checks are computed by the code.

```sh
# from prototypes/
go run ./agent-patterns/planning/hierarchical          # offline, free
go run ./agent-patterns/planning/hierarchical -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested here
go test -race ./agent-patterns/planning/hierarchical
```

## Control flow

```
solve(task):  executor: can you do it? --yes--> result
                   |no
                   planner: 2-4 subtasks -> solve(each) -> composer -> result
     limits: depth 3, 4 children, 12 nodes, no subtask equal to an ancestor
```

## When to use / not

- Use: tasks of uneven difficulty, where easy parts should not pay for planning.
- Avoid: strongly interdependent subtasks: each child here sees only its own text.

## Cost in model calls

1 per node tried, plus a split and a compose for each node that is divided. The demo makes 9.

## Failure case in the demo

A planner returns the parent task as its own subtask (different spacing and case). The ancestor check stops the recursion.

## Code (read in this order)

`agent.go` (recursion and limits), `main.go`.

No repository layer: the tree is in memory and printed.

Built from scratch: the control flow and its guards. Borrowed: `encoding/json`, `strings`, `flag` for plumbing, plus the shared `internal/agentkit` (model interface, fake, tool registry, budget, trace).

## In real products and papers

- [ADaPT, arXiv 2311.05772](https://arxiv.org/pdf/2311.05772.pdf): decomposes only when the executor fails, recursively. This prototype follows that idea; the executor here judges its own success, which real systems should replace with an environment check.
- [Least-to-most prompting](https://webdocs.cs.ualberta.ca/~daes/papers/iclr23a.pdf): decompose, then solve in order, feeding answers forward.
