# Orchestrator-workers

A central model decides at run time which subtasks exist; workers do them; code verifies before anything is committed.

```
goal -> ORCHESTRATOR -> plan --check--> worker(file a) --check--+
              ^           |             worker(file b) --check--+--> goal met? --yes--> commit --> summary
              +--replan---+             worker(file c) --check--+          \--no--> discard everything
```

## Run (from `prototypes/`)

```sh
go run ./agent-patterns/workflows/orchestrator-workers
go test -race ./agent-patterns/workflows/orchestrator-workers/...
# real model, costs money, needs ANTHROPIC_API_KEY:  add -live
```

**The default replies are scripted.** The demo shows control flow, not model intelligence.
With `-live` a real model may not make the scripted mistakes, so the failure cases may not appear.

## What the demo shows

1. A plan naming a file that does not exist is rejected and remade.
2. A worker that changes only one of two occurrences is retried.
3. A plan that forgets a file: every worker passes, but the goal check fails and nothing is committed.

The demo runs workers one at a time (`Parallel: 1`) so that the trace is stable; by default they run concurrently.

## When to use

You cannot list the subtasks in advance (which files must change, which sources to search).

**Not when:** the subtasks are fixed (use sectioning or chaining), or workers must see each other's work.

## Cost in model calls

1 plan + 1 per task (plus retries) + 1 summary; 7 in the successful run. Limits: 5 tasks, 2 plans, 2 attempts per worker.

## Where it is used

- [Anthropic: Building effective agents](https://www.anthropic.com/engineering/building-effective-agents): coding tools that change several files; search across many sources.
- [Anthropic's multi-agent research system](https://www.anthropic.com/engineering/multi-agent-research-system) uses a lead agent that delegates to parallel subagents.
- [Claude Code subagents](https://code.claude.com/docs/en/subagents).

## Code, in reading order

```
internal/repository/files.go      Files: all-or-nothing Commit
internal/service/orchestrator.go  plan, validate, fan out, verify, commit
internal/demo/demo.go             scenarios
```

Dependencies point inwards: `main -> demo -> service -> repository/domain`. Written here: the pattern itself and everything in the tree above. From the standard library: `sync`, `maps`, `encoding/json`. The model client, tool registry, budget and trace come from `agent-patterns/internal/agentkit`.

## Try or break

- Remove the goal check and rerun: what gets committed?
- Rename `timeout` to `timeout_secs`. Why does the "old name is gone" check break?
