# HyDE (Hypothetical Document Embeddings)

Search with a made-up answer instead of the question.

The default run uses a **scripted model**: its replies come from fixed rules written for this demo. It shows control flow, not model intelligence.

```
cd prototypes
go run ./agent-patterns/memory-and-retrieval/hyde          # offline
go run ./agent-patterns/memory-and-retrieval/hyde -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested
go test ./agent-patterns/memory-and-retrieval/hyde
```

```
question -> model writes a plausible passage -> embed -> nearest real documents
question ------------------------------------> embed -> nearest documents
                       both lists -> reciprocal rank fusion
```

- **Use when:** Users' words differ a lot from the documents' words.
- **Avoid when:** Exact identifiers, or topics the model knows nothing about.
- **Cost in model calls:** 1 call per query.
- **Failure case shown:** A confidently wrong passage pulls the search off topic. Fusing with the original query keeps the right page in the top 2 but not first, and on the first query fusion pushes the good hit down to second. It softens errors; it does not remove them. The embedding is a toy (hashed words plus a small synonym table).
- **Files:** agent.go (control flow), main.go (scripted model and wiring), main_test.go.
- **Papers and products:** [Gao et al., Precise Zero-Shot Dense Retrieval](https://arxiv.org/abs/2212.10496); [authors' code](https://github.com/texttron/hyde).
