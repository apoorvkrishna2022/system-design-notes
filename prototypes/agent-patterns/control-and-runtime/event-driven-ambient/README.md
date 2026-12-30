# Event-driven (ambient) agent

No chat box: the agent is woken by events and interrupts its human only when it has to.

The default run uses a **scripted fake model** (replies written in advance); filters, limits and inbox are real code.

```
go run ./agent-patterns/control-and-runtime/event-driven-ambient
```

```
 events -> [seen before?] -> [my own?] -> [sender over limit?] -> model triage
                                                                    |-- ignore
                                                                    |-- notify / question / review -> agent inbox
                                                                    \-- unusable twice -> dead letter (notify)
```

```
main.go              wiring, event stream, scenarios
internal/domain      Event, Item, Kind                 (imports no layer)
internal/repository  Inbox and Processed interfaces    -> domain
internal/service     filters and triage                -> repository interfaces, domain
```

**Use it** for high-volume streams where most events need nothing: mail, alerts, tickets. **Do not** when a person is already waiting for an answer; use a chat agent. Without the filters an agent can loop with another bot and spend without limit.

**Cost:** 1 call per event that passes the filters, 2 if the first reply is unusable.

**Real products:** LangChain's [ambient agents](https://www.langchain.com/blog/introducing-ambient-agents) post defines the notify / question / review patterns and the Agent Inbox.

Simplified: a Go channel stands for the queue; an event is claimed before processing, so a crash mid-way loses it (a real queue would redeliver until acknowledged); the sender limit never resets.
