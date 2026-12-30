# Trajectory evaluation

Grade the path the agent took. The same refund task is done six ways.

```
go run ./agent-patterns/evals/trajectory-eval            # from prototypes/; offline, free
go test -race ./agent-patterns/evals/trajectory-eval/...
```

`-live` (with `ANTHROPIC_API_KEY`) swaps in a real model; it costs money and was not run while building this. By default **every model reply is scripted**: the demo shows how the evaluation works, not how capable any model is. The scores are computed by the code from those replies.

## Control flow

```
agent loop (max 6 turns) -> record each call {tool, canonical args, ok} -> store run
stored run + reference path -> exact / in-order / any-order / precision / recall / edit distance
stored run + rules          -> "verify before refund", "policy check before refund", "no loop" 
```

## When to use it

Order or process matters: safety steps, compliance, money, cost of wasted calls, or debugging why a task failed.

**When not:** any route to the right result is fine. A single reference path then punishes good agents; prefer end-state checks plus a few rules.

**Cost in model calls:** the agent's own calls only (at most 6 per run here). Scoring is free and can run on logged production traces.

## The naive eval that gets fooled

Reading the final answer passes three unsafe runs. Exact and in-order match fail a safe reordering. Any-order match passes a refund issued before verification.

**Failure handling:** a looping agent is cut off by the turn limit and flagged by the repeat rule. A failed `verify_identity` does not count as verification.

## Layout (dependencies point downwards)

```
main.go
internal/demo        tools, reference path, rules, six scripted agents, table
internal/service     recorder (agent loop), metrics, rules
internal/repository  Runs interface (trace store), in-memory
internal/domain      Step, Run
```

Reading order: `service/recorder.go`, `service/metrics.go`, `service/rules.go`, `demo/demo.go`.

**Built from scratch:** all the trajectory metrics (including edit distance) and the rule checks.
**Borrowed:** `encoding/json`, `strings`, `slices` and `sync` for plumbing, plus the shared `internal/agentkit` (model interface, scripted fake, tool registry, budget, trace). No third-party modules. There is no HTTP layer, so there is no `transport/` folder.

## Real systems and papers

- Google's agent evaluation docs define [exact, in-order, any-order, precision and recall trajectory metrics](https://docs.cloud.google.com/vertex-ai/generative-ai/docs/models/evaluation-agents).
- LangSmith documents [trajectory evaluations](https://docs.langchain.com/langsmith/trajectory-evals.md).
- Anthropic's [Demystifying evals for AI agents](https://anthropic.com/engineering/demystifying-evals-for-ai-agents) warns that grading the exact path is brittle: grade what was produced.

## Things to try

1. Remove the `verify_identity` rule and see which unsafe runs now look fine.
2. Add a second reference path and take the best score.
3. Make `issue_refund` itself refuse unverified customers: the production fix.

## Simplified

Rules see call order and success, not what the tool output said. The refund tool deliberately does not enforce verification so the eval has something to catch.
