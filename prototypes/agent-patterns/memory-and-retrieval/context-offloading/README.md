# Context offloading to files

Write large tool results to files; keep a short pointer in context.

The default run uses a **scripted model**: its replies come from fixed rules written for this demo. It shows control flow, not model intelligence.

```
cd prototypes
go run ./agent-patterns/memory-and-retrieval/context-offloading          # offline
go run ./agent-patterns/memory-and-retrieval/context-offloading -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested
go test ./agent-patterns/memory-and-retrieval/context-offloading
```

```
fetch_logs -> 12 KB? -> file in a temp dir -> "saved to result-1.txt (...)"
model -> grep / read_lines -> only the matching lines (max 2000 bytes)
```

- **Use when:** Big tool outputs: logs, pages, query results.
- **Avoid when:** Small results; cases where the model must read everything.
- **Cost in model calls:** Often one extra call (the grep); far fewer tokens on every later call.
- **Failure case shown:** A path escape is refused by os.Root. Compare the printed history sizes. The temp dir is deleted at the end.
- **Files:** repository.go (file store behind an interface), agent.go (control flow), main.go (scripted model and wiring), main_test.go.
- **Papers and products:** [Manus: context engineering](https://manus.im/blog/Context-Engineering-for-AI-Agents-Lessons-from-Building-Manus); [MemGPT](https://arxiv.org/abs/2310.08560).
