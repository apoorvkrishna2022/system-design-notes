# ReAct (reason + act)

The model alternates a short thought with an action (a tool call); the observation goes back into the history and informs the next thought. The paper used a text format; this prototype uses native tool calls with the thought as text.

**The model is a script.** Every reply is written in advance, so this shows control flow, not model intelligence. Checks, tool results, scores and counts are computed by the code.

```bash
cd prototypes
go run ./agent-patterns/reasoning/react           # offline, free, deterministic
go test -race ./agent-patterns/reasoning/react/...
```

`-live` (with `ANTHROPIC_API_KEY` set) uses a real model and costs money. It has not been run.

## Control flow

```
question -> model --thought + tool call--> registry --> tool (read-only)
              ^                                  |
              +----------- observation ----------+
              |
              +-- no tool call --> answer
guards: step limit, budget, 3rd identical call refused, 4th stops
```

## When to use

The next step depends on what the last one returned: search, debugging, data lookup.

**When not to:** The steps are known in advance (write code instead), or latency matters and the tool calls are independent (plan them and run in parallel).

**Cost in model calls:** One call per turn plus the final one (5 in the demo). The history is resent each time, so input tokens grow with every step.

## Failure cases shown

A misspelled town returns an error observation listing valid names, and the next action corrects it. A model that repeats one action is warned, then stopped. The grounding check at the end is crude: it only looks for the last observation in the answer.

## Layout

```
main.go        wiring only
internal/
  repository/  Towns interface, in-memory (stands for a database/API)
  service/     Tools (allow-list), Agent loop
  demo/        scripted scenarios, grounding check
  (no domain/: a town is a name and a number)
```

Dependencies point one way: `main -> demo -> service -> repository`. `agentkit` is the shared core (model interface, fake, budget, trace).
No transport layer: this is a command-line demo.

Built from scratch: the control loop, parsers, checks and stores above. Borrowed from the standard library: string, regexp, sorting and concurrency basics, plus the shared `agentkit`.

Suggested reading order: `internal/demo`, then `internal/service`, then what it calls.

## Papers and products

- [Yao et al., ReAct](https://arxiv.org/abs/2210.03629)
- [LangGraph `create_react_agent`](https://reference.langchain.com/python/langgraph.prebuilt/chat_agent_executor/create_react_agent): the same loop as a library function (now deprecated there in favour of LangChain's `create_agent`)

## Try to break it

- Set `MaxSteps = 2` on the happy script.
- Add a tool that fails once and watch the error travel back.
