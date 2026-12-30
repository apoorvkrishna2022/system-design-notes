# Self-RAG

Decide whether to retrieve, then critique each candidate answer.

The default run uses a **scripted model**: its replies come from fixed rules written for this demo. It shows control flow, not model intelligence.

```
cd prototypes
go run ./agent-patterns/memory-and-retrieval/self-rag          # offline
go run ./agent-patterns/memory-and-retrieval/self-rag -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested
go test ./agent-patterns/memory-and-retrieval/self-rag
```

```
question -> retrieve? --no--> answer
               | yes
   for each passage: write -> critique {relevant, support, useful}
                        partial? -> revise once with feedback
   -> best supported candidate, or abstain
```

- **Use when:** Unsupported claims are costly and you can pay for checking.
- **Avoid when:** Latency matters; a single grounded call is good enough.
- **Cost in model calls:** 1 decision, then up to 3 passages x (write + critique) x 2 attempts.
- **Failure case shown:** An added claim is marked "partial" and removed on revision. An unreadable critique fails closed. The paper TRAINS a model to emit reflection tokens; this prompts separate calls.
- **Files:** agent.go (control flow), main.go (scripted model and wiring), main_test.go.
- **Papers and products:** [Asai et al., Self-RAG](https://arxiv.org/abs/2310.11511).
