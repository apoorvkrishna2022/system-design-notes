# Todo-list driven agent

A normal tool loop plus a list the model maintains, with rules enforced in code.

**The replies are scripted.** The default run uses a fake model whose answers were written in advance, so it shows the control flow, not model intelligence. Tool results and checks are computed by the code.

```sh
# from prototypes/
go run ./agent-patterns/planning/todo-list          # offline, free
go run ./agent-patterns/planning/todo-list -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested here
go test -race ./agent-patterns/planning/todo-list
```

## Control flow

```
loop: model -> todo_write (whole list) -> rules -> list recited back
              -> work tool
              -> "finished" -> any item open? --yes--> nudge (max 2)
                                              --no--> done
     rules: one in_progress; nothing dropped; done only after in_progress AND real work
```

## When to use / not

- Use: long single-session tasks where steps get forgotten, and where a user wants to watch progress.
- Avoid: one or two step tasks: the list only adds calls.

## Cost in model calls

The work calls plus one call for each list update. The demo makes 8, of which 2 are successful work calls.

## Failure case in the demo

The model ticks an item before doing anything (refused), then says it is finished with an item open (nudged). The rules cannot tell whether the work was relevant, only that some happened. Work and `todo_write` in the same turn: the work is not yet counted.

## Code (read in this order)

`todo.go` (repository, rules, tool), `agent.go` (loop), `main.go`.

`TodoRepository` holds the list; `memoryTodos` stands in for a session file or database.

Built from scratch: the control flow and its guards. Borrowed: `encoding/json`, `strings`, `flag` for plumbing, plus the shared `internal/agentkit` (model interface, fake, tool registry, budget, trace).

## In real products and papers

- [Claude Agent SDK: todo tracking](https://code.claude.com/docs/en/agent-sdk/todo-tracking): documents todo/task tools, and says newer models can track multi-step work without them.
- [Manus: context engineering](https://manus.im/blog/Context-Engineering-for-AI-Agents-Lessons-from-Building-Manus): rewriting a `todo.md` keeps the plan near the end of the context ("recitation").
