# State-machine / graph agent

Instead of "loop until the model stops", you draw the allowed steps. The model works inside nodes; code owns the transitions.

The default run uses a **scripted fake model** (replies written in advance); routing and limits are real.

```
go run ./agent-patterns/control-and-runtime/state-machine-graph
```

```
 classify --billing--> billing ---\
    |  \--technical--> technical --> review --APPROVE--> END
    |                      ^__________/ (not yet, fewer than 3 drafts)
    \--unknown label--> escalate <----/ (3 drafts used)
                           \--> END
```

Files: `graph.go` (the engine), `support.go` (the ticket graph).

Failure cases: a reviewer that never approves, a label with no route, and a misspelled edge found by `Check` before any money is spent.

**Use it** when the process is known and must be auditable. **Do not** when the steps cannot be predicted; a plain tool loop adapts better.

**Cost:** one call per model node visited: 3 on the straight path, 2 more per revision loop.

**Real products:** [LangGraph's StateGraph](https://docs.langchain.com/oss/python/langgraph/graph-api) has nodes, conditional edges and a [recursion limit](https://docs.langchain.com/oss/python/langgraph/graph-api#recursion-limit).
