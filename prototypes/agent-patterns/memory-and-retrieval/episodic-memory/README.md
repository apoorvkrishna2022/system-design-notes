# Long-term episodic memory

Record what happened and recall it for similar tasks.

The default run uses a **scripted model**: its replies come from fixed rules written for this demo. It shows control flow, not model intelligence.

```
cd prototypes
go run ./agent-patterns/memory-and-retrieval/episodic-memory          # offline
go run ./agent-patterns/memory-and-retrieval/episodic-memory -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested
go test ./agent-patterns/memory-and-retrieval/episodic-memory
```

```
task -> recall (relevance + recency + importance) -> act -> world says ok / fail
                                        any failure -> model writes a lesson -> store
```

- **Use when:** Repeating tasks where past mistakes are informative.
- **Avoid when:** Unrelated one-off tasks, or environments that change faster than the lessons.
- **Cost in model calls:** No calls to recall here; 1 extra reflection call after a failure.
- **Failure case shown:** The first attempt fails on low battery; the second charges first. Success is read from the tool result, not the model's claim. A wrong or stale lesson would be recalled just as readily.
- **Files:** repository.go (episode log), agent.go (control flow), main.go (scripted model and wiring), main_test.go.
- **Papers and products:** [Park et al., Generative Agents](https://arxiv.org/abs/2304.03442); [CoALA](https://arxiv.org/abs/2309.02427).
