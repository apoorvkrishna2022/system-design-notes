# RAG (retrieve, augment, generate)

Retrieve once, paste into the prompt, answer from it.

The default run uses a **scripted model**: its replies come from fixed rules written for this demo. It shows control flow, not model intelligence.

```
cd prototypes
go run ./agent-patterns/memory-and-retrieval/rag          # offline
go run ./agent-patterns/memory-and-retrieval/rag -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested
go test ./agent-patterns/memory-and-retrieval/rag
```

```
question -> BM25 top-2 -> no hits? -> "NOT FOUND" (no model call)
                  |
                  v
  prompt = question + passages -> model -> all citations retrieved? -> answer / reject
```

- **Use when:** Answers must come from your own documents and one lookup is usually enough.
- **Avoid when:** Multi-hop or whole-corpus questions; corpora small enough to put in the prompt.
- **Cost in model calls:** 1 call per question, 0 when nothing is retrieved.
- **Failure case shown:** An invented citation is rejected by code. "reimbursement" finds nothing because BM25 needs shared words (see hybrid-search-rerank). A real citation does not prove the sentence is supported (see self-rag).
- **Files:** agent.go (control flow), main.go (scripted model and wiring), main_test.go.
- **Papers and products:** [Lewis et al., Retrieval-Augmented Generation](https://arxiv.org/abs/2005.11401).
