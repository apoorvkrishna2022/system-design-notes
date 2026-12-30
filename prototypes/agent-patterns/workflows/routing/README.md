# Routing

Classify the input, then send it to a specialised prompt with only the tools that job needs.

```
                  +-> refund    (tool: issue_refund)
message -> ROUTER +-> technical        any handler --wrong_department--> one reroute
                  +-> general
                  +-> not an exact label ------------------------------> human
```

## Run (from `prototypes/`)

```sh
go run ./agent-patterns/workflows/routing
go test -race ./agent-patterns/workflows/routing/...
# real model, costs money, needs ANTHROPIC_API_KEY:  add -live
```

**The default replies are scripted.** The demo shows control flow, not model intelligence.
With `-live` a real model may not make the scripted mistakes, so the failure cases may not appear.

## What the demo shows

1. A keyword router sends a bug report to refunds; the model router does not.
2. Refunding someone else's order is refused by the tool, whatever the model asks.
3. A misroute is handed over once; a second bounce goes to a human.
4. A message that steers the router into a non-label goes to a human.

## When to use

There are clear categories that need different prompts, tools or model sizes, and classification is reliable.

**Not when:** categories overlap heavily, or every request needs the same treatment. A wrong route sends the whole request the wrong way.

## Cost in model calls

1 to classify, plus 1 or more in the handler (the demo: 1 to 4). Rules cost nothing but understand nothing.

## Where it is used

- [Anthropic: Building effective agents](https://www.anthropic.com/engineering/building-effective-agents): customer service queries; easy questions to a small model, hard ones to a larger one.
- [RouteLLM, Ong et al.](https://arxiv.org/pdf/2406.18665) learns to choose between a stronger and a weaker model to cut cost.

## Code, in reading order

```
internal/domain/domain.go      routes, orders, errors
internal/repository/orders.go  Orders: ownership and once-only refund
internal/service/classify.go   Classifier: keyword rules and model
internal/service/desk.go       dispatch, handlers, reroute limit
internal/demo/demo.go          scenarios
```

Dependencies point inwards: `main -> demo -> service -> repository/domain`. Written here: the pattern itself and everything in the tree above. From the standard library: `sync`, `strings`, `encoding/json`. The model client, tool registry, budget and trace come from `agent-patterns/internal/agentkit`.

## Try or break

- Give the refund tool to every route and rerun the tests.
- A steered router can still answer `refund` for anything. What protects the money then?
