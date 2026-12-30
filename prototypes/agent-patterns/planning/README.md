# Planning patterns

How an agent decides what to do, in what order, and when it is finished. All demos run offline with a **scripted** fake model, so they show control flow, not model intelligence.

```sh
# from prototypes/
go run ./agent-patterns/planning/<folder>
go test -race ./agent-patterns/planning/...
```

| Folder | Who plans, when | Adapts to results? | Model calls | Stops when | Main guard shown |
|---|---|---|---|---|---|
| [plan-and-execute](plan-and-execute/) | once, up front | no | plan + ~2 per step + answer | steps run out | plan validated before running |
| [replanning](replanning/) | up front, again on failure | yes | 1 + replans | plan succeeds | repeated failed step, replan cap |
| [rewoo](rewoo/) | once, with placeholders | no | 2 | plan runs | references checked, errors become evidence |
| [llm-compiler](llm-compiler/) | once, as a graph | no | 2 | graph runs | cycle check, skip dependents |
| [hierarchical](hierarchical/) | only where a task fails | yes | per tree node | tree resolved | depth, size, ancestor repeat |
| [todo-list](todo-list/) | model edits a list | yes | work + list updates | list complete | done needs evidence, nudges |
| [long-running](long-running/) | feature list, once | per session | ~2 per feature | all checks pass | fresh context, verified `passes` |
| [goal-loop](goal-loop/) | no explicit plan | from checker feedback | 1 per iteration | code verifier passes | stall detection |
| [task-queue](task-queue/) | continuously | yes | ~3 per task | queue empty or limit | dedup, cap, round limit |

Choosing: start with the simplest loop that has a checker (goal-loop). Add an up-front plan when you want to inspect or parallelise it (plan-and-execute, ReWOO, LLMCompiler), replanning when observations invalidate plans, and files (long-running) when the work outlives a context window.

`internal/planio` holds schema-checked decoding of model replies and two offline tools. Each pattern's control flow is in its own folder. `task-queue` was added to the assigned list after searching for related planning designs.

Simplified: nothing was run against the real API (`-live` is wired but untested, and prompts may need tuning for a real model to follow the reply formats).
