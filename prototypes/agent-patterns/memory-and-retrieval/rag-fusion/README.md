# RAG-Fusion

Search several rewrites of the question and fuse the rankings.

The default run uses a **scripted model**: its replies come from fixed rules written for this demo. It shows control flow, not model intelligence.

```
cd prototypes
go run ./agent-patterns/memory-and-retrieval/rag-fusion          # offline
go run ./agent-patterns/memory-and-retrieval/rag-fusion -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested
go test ./agent-patterns/memory-and-retrieval/rag-fusion
```

```
question -> model writes variants (deduped, max 4) + the original
            each -> BM25 -> reciprocal rank fusion -> top 3
```

- **Use when:** Vague or multi-part questions.
- **Avoid when:** Precise queries; strict latency budgets.
- **Cost in model calls:** 1 call, plus one search per variant.
- **Failure case shown:** Duplicates and extra lines from the model are cut. Off-topic variants still vote, so fusion can drift.
- **Files:** agent.go (control flow), main.go (scripted model and wiring), main_test.go.
- **Papers and products:** [Rackauckas, RAG-Fusion](https://arxiv.org/abs/2402.03367); [a study of an industry deployment that questions the end-to-end benefit](https://arxiv.org/abs/2603.02153).
