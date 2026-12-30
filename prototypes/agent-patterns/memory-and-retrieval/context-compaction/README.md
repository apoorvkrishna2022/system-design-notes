# Summarisation / context compaction

Replace old turns with a summary when the history grows.

The default run uses a **scripted model**: its replies come from fixed rules written for this demo. It shows control flow, not model intelligence.

```
cd prototypes
go run ./agent-patterns/memory-and-retrieval/context-compaction          # offline
go run ./agent-patterns/memory-and-retrieval/context-compaction -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested
go test ./agent-patterns/memory-and-retrieval/context-compaction
```

```
history over threshold? -> model summarises old turns -> code re-adds IMPORTANT lines
                        -> [summary] + newest 3 units
```

- **Use when:** Long tasks that would outgrow the context window.
- **Avoid when:** Exact old wording matters (keep files or references instead).
- **Cost in model calls:** 1 call per compaction.
- **Failure case shown:** The summary drops the user's contact preference; code restores it. Only lines marked IMPORTANT are protected: unmarked facts can still be lost. A refused summary falls back to dropping old turns. The threshold is tiny so the demo triggers.
- **Files:** agent.go (control flow), main.go (scripted model and wiring), main_test.go.
- **Papers and products:** [Anthropic: effective context engineering](https://anthropic.com/engineering/effective-context-engineering-for-ai-agents); [cookbook: automatic context compaction](https://platform.claude.com/cookbook/tool-use-automatic-context-compaction).
