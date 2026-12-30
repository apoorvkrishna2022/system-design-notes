# Language Agent Tree Search (LATS)

Monte Carlo tree search over agent actions: select by UCT, expand with model-proposed actions, rate states, roll out to the end, back up the environment's reward, and reflect on failures.

**The model is a script.** Every reply is written in advance, so this shows control flow, not model intelligence. Checks, tool results, scores and counts are computed by the code.

```bash
cd prototypes
go run ./agent-patterns/reasoning/lats           # offline, free, deterministic
go test -race ./agent-patterns/reasoning/lats/...
```

`-live` (with `ANTHROPIC_API_KEY` set) uses a real model and costs money. It has not been run.

## Control flow

```
   +-> select leaf (value + c*sqrt(ln(Np+1)/(N+1)))
   |        expand: propose actions -> environment -> rate
   |        simulate: roll out to a terminal state
   |        backpropagate reward to the root
   +------- reflect: store a lesson for later prompts     (max 6 iterations)
```

## When to use

Actions whose outcome can be scored, where you can return to an earlier state (tests, sandboxes, simulators).

**When not to:** Actions that cannot be undone (purchases, emails, deletes), or tight budgets. A real shop would not let you try several purchases.

**Cost in model calls:** Per iteration up to 1 action call + 2 ratings + rollout + 1 reflection. Demo: 8 calls; a single trajectory takes 5 and fails.

## Failure cases shown

The most promising search leads only to items that miss a requirement. The visit penalty moves the search to the other branch, which succeeds. Invalid actions are rejected. Note: in this script the move to the other branch comes from UCT; the lesson text is added to prompts but the scripted replies do not depend on it.

## Layout

```
main.go        wiring only
internal/
  domain/      Item, Task (reward), Node
  repository/  Catalogue and Tree interfaces
  service/     Env (actions), Search (MCTS)
  demo/        script keyed by action history
```

Dependencies point one way: `main -> demo -> service -> repository -> domain`. `agentkit` is the shared core (model interface, fake, budget, trace).
No transport layer: this is a command-line demo.

Built from scratch: the control loop, parsers, checks and stores above. Borrowed from the standard library: string, regexp, sorting and concurrency basics, plus the shared `agentkit`.

Suggested reading order: `internal/demo`, then `internal/service`, then what it calls.

## Papers and products

- [Zhou et al., Language Agent Tree Search](https://arxiv.org/abs/2310.04406): evaluated on programming, question answering, web navigation and math
- Authors' code, linked from the paper page: https://github.com/lapisrocks/LanguageAgentTreeSearch

## Try to break it

- Set `Exploration = 0` and see whether the other branch is ever tried.
