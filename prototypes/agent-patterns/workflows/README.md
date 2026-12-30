# Workflow patterns

The patterns of [Anthropic: Building effective agents](https://www.anthropic.com/engineering/building-effective-agents). In a **workflow** your code decides the path; in an **agent** the model does.
The article advises the simplest thing that works, and adding steps only when they measurably help.

All demos run offline with a **scripted fake model**: they show control flow, not model intelligence.

```sh
# from prototypes/
go run ./agent-patterns/workflows/prompt-chaining
go test -race ./agent-patterns/workflows/...
```

## Suggested order

| # | Folder | Who decides the steps | Model calls | Main risk | Failure shown |
|---|---|---|---|---|---|
| 1 | [augmented-llm](augmented-llm/) | model picks tools | 1 + tool rounds | poisoned retrieved text | injected memory |
| 2 | [prompt-chaining](prompt-chaining/) | code, fixed | 1 per step | a bad step feeds the next | gate stops the chain |
| 3 | [routing](routing/) | code, after classifying | 1 + handler | wrong route | junk label, misroute |
| 4 | [parallel-sectioning](parallel-sectioning/) | code, fixed | 1 per section | partial failure read as success | reviewer errors |
| 5 | [parallel-voting](parallel-voting/) | code, fixed | 1 per voter | correlated mistakes | all voters miss |
| 6 | [orchestrator-workers](orchestrator-workers/) | model plans, code checks | plan + tasks + summary | bad or incomplete plan | forgotten file |
| 7 | [evaluator-optimizer](evaluator-optimizer/) | code loops on a verdict | 2 per round | endless or fooled loop | oscillation, injection |
| 8 | [autonomous-agent](autonomous-agent/) | model | 1 per step | compounding errors | false "done", loop |
| 9 | [composed-workflow](composed-workflow/) | code | 1 to 4 per item | complexity that buys nothing | budget runs out |
| 10 | [tool-design](tool-design/) | (a practice, not a workflow) | 2 to 4 | tool accepts mistakes | wrong file edited |

## Choosing

```
one call with retrieval/tools enough? ........ augmented-llm, stop here
steps known in advance?
  in sequence ................................ prompt-chaining
  independent ................................ parallel-sectioning
  same question, need confidence ............. parallel-voting
  depends on the kind of input ............... routing
steps known only after seeing the input ...... orchestrator-workers
clear criteria and feedback helps ............ evaluator-optimizer
steps unpredictable, results verifiable ...... autonomous-agent
```

## Layout

Each folder has `main.go` (wiring), `internal/service` (the pattern), `internal/demo` (scenarios).
`internal/repository` and `internal/domain` exist only where something is stored.
Shared model client, fake, tools, budget and trace: [`../internal`](../internal/).

Not tested against the real API: `-live` was never run.
