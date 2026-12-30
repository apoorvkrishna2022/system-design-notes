# LLMCompiler (parallel DAG)

The planner emits a dependency graph; a scheduler runs independent tool calls concurrently.

**The replies are scripted.** The default run uses a fake model whose answers were written in advance, so it shows the control flow, not model intelligence. Tool results and checks are computed by the code.

```sh
# from prototypes/
go run ./agent-patterns/planning/llm-compiler          # offline, free
go run ./agent-patterns/planning/llm-compiler -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested here
go test -race ./agent-patterns/planning/llm-compiler
```

## Control flow

```
question -> planner -> graph -> validate (ids, deps, cycles)
                                   |
                 +--- stock(pier) --+
     scheduler --+--- stock(mill) --+--> sum($1,$2,$3) --> joiner -> answer
                 +--- stock(park) --+
     a failed task's descendants are skipped, never run on missing input
```

## When to use / not

- Use: several slow, independent tool calls (searches, API reads).
- Avoid: chains where every call depends on the previous one, or tools whose side effects must happen in order.

## Cost in model calls

2 (planner and joiner). Latency follows the longest path through the graph, not the sum of all tools; the demo measures both.

## Failure case in the demo

One lookup fails and only its dependents are skipped. A cyclic graph is rejected before anything runs.

## Code (read in this order)

`dag.go` (validation and scheduler), `agent.go`, `main.go`.

No repository layer: the graph lives only for one run.

Built from scratch: the control flow and its guards. Borrowed: goroutines, channels, `encoding/json`, plus the shared `internal/agentkit` (model interface, fake, tool registry, budget, trace).

## In real products and papers

- [LLMCompiler, arXiv 2312.04511](https://arxiv.org/abs/2312.04511) (ICML 2024): planner, task fetching unit, executor; reports up to 3.7x latency speedup over ReAct.
- [LangChain: planning agents](https://www.langchain.com/blog/planning-agents): also streams the plan and lets the joiner re-plan. Neither is implemented here.
- [HuggingGPT, arXiv 2303.17580](https://arxiv.org/abs/2303.17580): subtasks carry a `dep` list and start when their prerequisites finish.
