# Planning quality: check a plan by simulating it

Actions have written preconditions and effects, so a plan can be executed on paper. No judge is needed. The demo problem is upgrading two servers without taking both out of service.

```
planner --plan text--> parse (untrusted) --> simulate step by step --> report
   ^                                              |  precondition, goal,
   |                                              |  safety rule, detours
   +------ reason for rejection (max 3 tries) ----+
breadth-first search over states --> shortest safe plan (efficiency baseline)
```

## Run

From `prototypes/`:

```
go run ./agent-patterns/evals/planning-quality
go test -race ./agent-patterns/evals/planning-quality/...
```

The default run is offline and free. **The model replies are scripted**, so the demo shows how the measurement behaves, not how good any model is. `-live` (with `ANTHROPIC_API_KEY`) swaps in a real model; this has not been run here.

## Where a naive eval is fooled

Two naive scorers are compared with the simulator. *Action F1* gives 1.00 to a plan in the wrong order and to one that causes an outage. *Exact match* rejects a plan that is just as good as the reference but upgrades server b first. A goal-only check would also pass the outage plan, which reaches all five goal facts.

## When to use

Deployment runbooks, workflow agents, robotics, game or puzzle planning: anywhere actions and their effects can be written down.

## When not to use

Open-ended work (writing, research) where effects cannot be formalised. Writing the world model then costs more than a rubric or an outcome check. Breadth-first search for the optimum only works for small state spaces.

## Cost in model calls

Scoring costs **0** calls. The planner loop costs 1 to 3 calls. Report first-shot validity separately from validity after feedback: the second measures planner plus validator.

## Layout

```
main.go
internal/domain/    world.go (facts, actions, invariants), report.go
internal/service/   evaluate.go (simulator, search, naive scorers), planner.go
internal/demo/      sample plans and the scripted planner
```

`main.go` -> `demo` -> `service` -> `domain`. There is no repository layer: the world is a constant and nothing is stored.

Suggested reading order: `domain/world.go`, `service/evaluate.go`, `service/planner.go`, `demo/demo.go`.

**Built from scratch:** plan parser, plan simulator, breadth-first search, redundant-step detection.
**Borrowed from the standard library:** only strings, slices and formatting. The model interface, fake, budget and trace come from `../../internal/agentkit`.

## Things to try

- Delete the safety rule in `domain.Upgrade` and watch the optimal plan shrink or the outage plan become valid.
- Add a third server and see how the search space grows.

## Sources

- PlanBench (planning domains, plans checked with a validator): https://arxiv.org/abs/2206.10498
- Frontier models re-checked with the VAL plan validator: https://arxiv.org/html/2511.09378
- Survey on Evaluation of LLM-based Agents: https://arxiv.org/abs/2503.16416
