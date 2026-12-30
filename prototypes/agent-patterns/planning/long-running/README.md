# Long-running agent with a progress file

Many short sessions with empty context windows, joined only by files.

**The replies are scripted.** The default run uses a fake model whose answers were written in advance, so it shows the control flow, not model intelligence. Tool results and checks are computed by the code.

```sh
# from prototypes/
go run ./agent-patterns/planning/long-running          # offline, free
go run ./agent-patterns/planning/long-running -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested here
go test -race ./agent-patterns/planning/long-running
```

## Control flow

```
initializer (once) -> features.json + progress.txt
 session n (fresh context):
   read files -> re-check passing features -> pick first failing one
   -> coder writes files -> harness CHECKS the file -> set passes, append log
 repeat until all pass (max 8 sessions, 4 calls each)
```

## When to use / not

- Use: work larger than one context window, or that must survive crashes and restarts.
- Avoid: anything that fits in one session, or work with no checkable definition of done.

## Cost in model calls

1 to initialise, then about 2 per session. The demo makes 8.

## Failure case in the demo

Session 2 claims success without writing anything: the check fails and the next session retries. Session 3 loses its connection after writing: the file is checked anyway and the log records the crash. A test reopens a feature that was broken after passing.

## Code (read in this order)

`repo.go` (file repository), `harness.go` (sessions), `main.go`.

`ProgressRepository` has a file implementation. `os.Root` confines all paths to a temp dir, writes are temp-file-then-rename, and the model can write only `.md` files, never the feature list. The demo deletes its temp dir on exit.

Built from scratch: the control flow and its guards. Borrowed: `os.Root`, `encoding/json`, plus the shared `internal/agentkit` (model interface, fake, tool registry, budget, trace).

## In real products and papers

- [Anthropic: effective harnesses for long-running agents](https://anthropic.com/engineering/effective-harnesses-for-long-running-agents): initializer plus coding agent, `claude-progress.txt`, a JSON feature list where only `passes` changes, one feature per session.
- Differences here: no git history or init script, the check is a substring test instead of end-to-end tests, and the harness (not the agent) sets `passes`.
