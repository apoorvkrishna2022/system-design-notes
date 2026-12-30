# Multi-turn evaluation with a simulated user

A second program plays the customer, so whole conversations can be tested.

```
go run ./agent-patterns/evals/multi-turn-simulated-user            # from prototypes/; offline, free
go test -race ./agent-patterns/evals/multi-turn-simulated-user/...
```

`-live` (with `ANTHROPIC_API_KEY`) swaps in a real model; it costs money and was not run while building this. By default **every model reply is scripted**: the demo shows how the evaluation works, not how capable any model is. The scores are computed by the code from those replies.

## Control flow

```
goal (hidden from agent)
   |
simulated user <---- text ----> agent ---- book_table ----> bookings
   |  (max 8 turns)
transcript + bookings -> goal met? values invented? repeats? finished? simulator faithful?
```

## When to use it

Success depends on several turns: collecting details, clarifying, keeping constraints.

**When not:** one request and one answer is the real usage. Simulated users are not real users: keep some human and production checks.

**Cost in model calls:** per turn, 1 agent call plus 1 per tool round; a model-played user adds 1 per turn. The rule-based user is free.

## The naive eval that gets fooled

Every agent's first reply is a fine question, so a single-turn eval passes all four. Only the full conversation shows one inventing a party size, one dropping the outdoor seating and one asking the same question until cut off.

**Failure handling:** conversation and tool rounds are capped. A simulator that states something outside its goal makes the trial invalid (rerun it) rather than blaming the agent.

## Layout (dependencies point downwards)

```
main.go
internal/demo        goal, four scripted agent policies, a drifting simulator
internal/service     rule and model users, conversation loop, fact extractor, grader
internal/repository  Bookings interface, in-memory
internal/domain      Facts, Turn
```

Reading order: `service/users.go`, `service/converse.go`, `service/grade.go`, `service/extract.go`.

**Built from scratch:** the simulator, conversation loop, groundedness and fidelity checks.
**Borrowed:** `encoding/json`, `strings`, `slices` and `sync` for plumbing, plus the shared `internal/agentkit` (model interface, scripted fake, tool registry, budget, trace). No third-party modules. There is no HTTP layer, so there is no `transport/` folder.

## Real systems and papers

- [tau-bench](https://arxiv.org/abs/2406.12045) pairs the agent with a language-model user simulator.
- LangSmith documents [multi-turn simulation](https://docs.langchain.com/langsmith/multi-turn-simulation).
- [Goal Alignment in LLM-Based User Simulators](https://arxiv.org/pdf/2507.20152) studies simulators failing to stick to their goals, the reason for the fidelity check.

## Things to try

1. Make the rule user change its mind once and check the agent books the newer value.
2. Lower `MaxTurns` to 4.
3. Add a persona that volunteers two facts in one sentence.

## Simplified

The fact extractor only understands this demo's phrasing. The agents are hand-written policies standing in for a model. With `-live` the agent is real and the user is still the rule-based one, so unexpected wording from the agent may confuse it.
