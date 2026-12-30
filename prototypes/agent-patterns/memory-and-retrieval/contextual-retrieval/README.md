# Contextual retrieval

Prepend a short description of where each chunk comes from, before indexing.

The default run uses a **scripted model**: its replies come from fixed rules written for this demo. It shows control flow, not model intelligence.

```
cd prototypes
go run ./agent-patterns/memory-and-retrieval/contextual-retrieval          # offline
go run ./agent-patterns/memory-and-retrieval/contextual-retrieval -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested
go test ./agent-patterns/memory-and-retrieval/contextual-retrieval
```

```
chunk + document labels -> model writes one line -> line + chunk -> index
                             empty or too long? -> use the manual name
```

- **Use when:** Chunks are ambiguous on their own (which product? which year?).
- **Avoid when:** Documents short enough to index whole.
- **Cost in model calls:** 1 call per chunk at indexing time, none at query time.
- **Failure case shown:** Plain BM25 scores the two charging chunks identically. A rambling context line is replaced.
- **Files:** agent.go (control flow), main.go (scripted model and wiring), main_test.go.
- **Papers and products:** [Anthropic, Contextual Retrieval](https://anthropic.com/news/contextual-retrieval).
