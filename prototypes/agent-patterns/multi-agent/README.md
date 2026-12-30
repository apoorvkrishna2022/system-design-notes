# Multi-agent patterns

Thirteen ways to wire several agents together, each written from scratch in Go (standard library only). **All demos use a scripted fake model unless you pass `-live`**: they show control flow and guards, not model intelligence.

```
go run ./agent-patterns/multi-agent/supervisor        # from prototypes/
go test -race ./agent-patterns/multi-agent/...
```

## Comparison

| Pattern | Who decides what happens next | What an agent sees | How it stops | Model calls |
|---|---|---|---|---|
| [supervisor](supervisor/) | a router model | shared ledger | FINISH / round limit | 1 router call per step + worker calls |
| [hierarchical-teams](hierarchical-teams/) | a tree of managers | reports only | tree is finite, per-team budget | 2 per manager + workers |
| [handoffs](handoffs/) | the current owner | full history | an answer to the user / hop limit | 1 per step |
| [agents-as-tools](agents-as-tools/) | the manager | only the request string | manager answers / step limit | manager + each sub-agent |
| [sequential-pipeline](sequential-pipeline/) | the programmer | previous stage output | last gate | 1 per stage + retries |
| [network](network/) | whoever sends | each peer's own memory | done tool / quiet / limit | grows with messages |
| [group-chat](group-chat/) | a manager model | one transcript | approval / turn limit | 2 per turn |
| [debate](debate/) | fixed rounds | others' last answers | unanimity / round limit | debaters x rounds |
| [role-play-crew](role-play-crew/) | the task list | outputs named in Needs | last task | 1 per task + retries |
| [blackboard](blackboard/) | whichever inputs exist | the board | goal posted / stall | 1 per contribution |
| [contract-net](contract-net/) | best bid | task announcement | check passes / bids run out | bids + attempts |
| [mixture-of-agents](mixture-of-agents/) | fixed layers | previous layer's answers | aggregator | all agents + 1 |
| [agent-to-agent](agent-to-agent/) | the client | messages in a task | terminal task state | protocol adds none |

## Choosing

1. Can one agent with good tools do it? Stop there.
2. Known, checkable steps: sequential pipeline, or role-play crew if the roles help you write the prompts.
3. One owner of the answer who consults experts: agents as tools. Dynamic step order: supervisor. Too many workers for one router: hierarchical teams.
4. The specialist should talk to the user itself: handoffs.
5. Improve answer quality by spending more calls: debate, mixture of agents, group chat (maker and checker).
6. Order emerges from data: blackboard. Allocation depends on price and track record: contract net.
7. Peers with no coordinator: network, used rarely because termination and cost are hard to control.
8. Agents in different organisations or processes: A2A. It is a wire protocol and combines with any of the above.

"Sequential pipeline" is also a single-agent workflow (prompt chaining); it is here because each stage has its own persona.

## Shared pieces

- `internal/agent`: the plain tool loop, strict JSON decoding of model output, and two script helpers.
- `internal/cli`: flag parsing and the banner.

## Common lessons from the failure cases

- Every loop needs a bound that does not depend on the model cooperating: rounds, hops, deliveries, budget.
- Model output that steers control flow (a worker name, a next speaker, a bid, a board key) is validated against an allow-list.
- Checks written in code (sums, figures, JSON shape) catch what another model might wave through.

## Further reading

- [Azure Architecture Center: AI agent orchestration patterns](https://learn.microsoft.com/azure/architecture/ai-ml/guide/ai-agent-design-patterns)
- [Anthropic: Building effective agents](https://www.anthropic.com/engineering/building-effective-agents)
- [Cemri et al., Why do multi-agent LLM systems fail?](https://arxiv.org/abs/2503.13657)

## Not covered

Concurrent fan-out/fan-in appears inside debate and mixture of agents rather than as its own folder. "Magentic" orchestration (a manager that keeps and revises a task ledger, listed in the Azure guide) is not built separately; the supervisor's ledger is the closest thing. Sources were checked by web search and page fetches; the session's search budget ran out near the end, and the MetaGPT, ChatDev and A2A links were fetched directly.
