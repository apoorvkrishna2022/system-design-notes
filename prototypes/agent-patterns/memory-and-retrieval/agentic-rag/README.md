# Agentic RAG

The model decides what to search, how often, and when to stop.

The default run uses a **scripted model**: its replies come from fixed rules written for this demo. It shows control flow, not model intelligence.

```
cd prototypes
go run ./agent-patterns/memory-and-retrieval/agentic-rag          # offline
go run ./agent-patterns/memory-and-retrieval/agentic-rag -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested
go test ./agent-patterns/memory-and-retrieval/agentic-rag
```

```
question -> model --search/open--> tool --result--> model --...--> answer
            (max 8 steps; a repeated identical call is warned, then stops the run)
```

- **Use when:** Multi-hop questions, several sources, unclear queries.
- **Avoid when:** Simple lookups, or tight latency and cost limits.
- **Cost in model calls:** One call per step: the demo's two-hop question takes 4; plain RAG takes 1.
- **Failure case shown:** A wrong argument name is returned as an error the model can fix. A model that loops is stopped.
- **Files:** agent.go (control flow), main.go (scripted model and wiring), main_test.go.
- **Papers and products:** [Singh et al., Agentic RAG survey](https://arxiv.org/abs/2501.09136).
