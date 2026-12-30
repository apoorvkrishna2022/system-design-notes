# Adaptive RAG

Route each question to no, single-step or multi-step retrieval.

The default run uses a **scripted model**: its replies come from fixed rules written for this demo. It shows control flow, not model intelligence.

```
cd prototypes
go run ./agent-patterns/memory-and-retrieval/adaptive-rag          # offline
go run ./agent-patterns/memory-and-retrieval/adaptive-rag -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested
go test ./agent-patterns/memory-and-retrieval/adaptive-rag
```

```
question -> router -> none   -> answer
                   -> single -> retrieve -> "SEARCH: x"? -> escalate to multi
                   -> multi  -> up to 3 rounds
```

- **Use when:** Mixed traffic where most questions are easy.
- **Avoid when:** Uniform traffic; a router call would be pure overhead.
- **Cost in model calls:** Router + 1 for none or single; up to router + 3 for multi.
- **Failure case shown:** A two-hop question that looks simple is routed "single" and escalated when the model asks to search again. Escalation is this prototype's addition; the paper relies on a trained classifier.
- **Files:** agent.go (control flow), main.go (scripted model and wiring), main_test.go.
- **Papers and products:** [Jeong et al., Adaptive-RAG](https://arxiv.org/abs/2403.14403); [authors' code](https://github.com/starsuzi/Adaptive-RAG).
