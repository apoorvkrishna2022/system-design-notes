# Tool-call evaluation

Grade the call the model asks for (tool and arguments), without running it.

```
go run ./agent-patterns/evals/tool-call-eval            # from prototypes/; offline, free
go test -race ./agent-patterns/evals/tool-call-eval/...
```

`-live` (with `ANTHROPIC_API_KEY`) swaps in a real model; it costs money and was not run while building this. By default **every model reply is scripted**: the demo shows how the evaluation works, not how capable any model is. The scores are computed by the code from those replies.

## Control flow

```
case (prompt + acceptable calls) -> model (1 turn) -> tool calls
tool calls -> known tool? -> schema valid? -> one-to-one match, values normalised -> pass/fail
                                              -> call precision and recall
```

## When to use it

You want a fast, cheap regression test for tool selection and argument filling, including the cases where no tool should be called.

**When not:** many different call sequences can solve the task, or what matters is the result. Use task-success (end state) or trajectory rules then.

**Cost in model calls:** 1 per case. Grading is free.

## The naive eval that gets fooled

Checking only the tool name passes swapped currencies, a needless call and a string where a number was required. Comparing argument strings fails `pune` against `Pune` and two parallel calls made in the other order.

**Failure handling:** a made-up tool name or bad arguments fail with a reason. A truncated or refused reply never passes, whatever it contains.

## Layout (dependencies point downwards)

```
main.go
internal/demo        tools, golden cases, scripted replies
internal/service     three graders behind one Grader interface, suite runner
internal/matching    bipartite matching (augmenting paths)
internal/repository  Cases interface, in-memory
internal/domain      Expected, Case, Verdict
```

Reading order: `domain/domain.go`, `service/graders.go`, `matching/matching.go`, `service/suite.go`.

**Built from scratch:** the graders, value normalisation, maximum bipartite matching.
**Borrowed:** `encoding/json`, `strings`, `slices` and `sync` for plumbing, plus the shared `internal/agentkit` (model interface, scripted fake, tool registry, budget, trace). No third-party modules. There is no HTTP layer, so there is no `transport/` folder.

## Real systems and papers

- The [Berkeley Function-Calling Leaderboard](https://sky.cs.berkeley.edu/project/berkeley-function-calling-leaderboard/) checks calls against expected ones and has an irrelevance category (the model should call nothing). Its [dataset card](https://huggingface.co/datasets/gorilla-llm/Berkeley-Function-Calling-Leaderboard) describes the format; the list-of-acceptable-values idea follows it.
- [An audit of BFCL v4 by Epoch AI](https://epoch.ai/benchmarks/berkeley-function-calling-leaderboard/review) is a reminder to review golden labels too.

## Things to try

1. Add `"fahrenheit"` to a case's accepted units.
2. Replace `matching.Max` with a greedy loop and run `TestMatchingBeatsGreedy`.
3. Add a case that needs two calls to the same tool with different arguments.

## Simplified

Normalisation does not know synonyms ("Bombay"/"Mumbai"): list them as accepted values. Only one model turn is graded.
