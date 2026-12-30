# Autonomous agent loop

The model chooses every step. The program runs it, reports what really happened, and decides when to stop.

```
task -> MODEL -> tool call -> workspace -> result --+
          ^                      |                   |
          |                 delete? ask a human      |
          +----------------------------------------- +
MODEL says "done" -> run the check -> pass: stop | fail: tell the model
also stops on: repeated action, max steps, budget
```

## Run (from `prototypes/`)

```sh
go run ./agent-patterns/workflows/autonomous-agent
go test -race ./agent-patterns/workflows/autonomous-agent/...
# real model, costs money, needs ANTHROPIC_API_KEY:  add -live
```

**The default replies are scripted.** The demo shows control flow, not model intelligence.
With `-live` a real model may not make the scripted mistakes, so the failure cases may not appear.

## What the demo shows

1. The agent claims success too early; the check says no; it finishes the job.
2. Reading `../../etc/passwd` is refused by `os.Root`, and a deletion is denied by the human.
3. An agent re-reading one file is stopped as stuck.

## When to use

The number of steps cannot be predicted, the environment gives real feedback, and mistakes are contained.

**Not when:** a fixed workflow would do, you cannot verify the result, or actions are irreversible and unreviewed. Errors compound.

## Cost in model calls

One per step (3 to 6 in the demo). Capped at 8 steps and 10 calls. The history is resent every step, so tokens grow faster than steps.

## Where it is used

- [Anthropic: Building effective agents](https://www.anthropic.com/engineering/building-effective-agents): a coding agent solving SWE-bench tasks, and computer use.
- [ReAct, Yao et al.](https://arxiv.org/abs/2210.03629) interleaves reasoning and actions with observations.

## Code, in reading order

```
internal/repository/workspace.go  Workspace: a directory the agent cannot leave
internal/service/agent.go         the loop, tools, stop rules, approval
internal/service/check.go         ground truth for "done"
internal/demo/demo.go             scenarios
```

Dependencies point inwards: `main -> demo -> service -> repository/domain`. Written here: the pattern itself and everything in the tree above. From the standard library: `os.Root`. Tools run no commands and no code; files live in a temp directory. The model client, tool registry, budget and trace come from `agent-patterns/internal/agentkit`.

## Try or break

- Remove the check and trust "Fixed.": which scenario now lies?
- Have the fake alternate between two reads. Which rule catches it, and after how many steps?
