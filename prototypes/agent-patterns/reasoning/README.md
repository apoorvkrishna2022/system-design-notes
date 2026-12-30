# Reasoning patterns

Ways to get more out of a model by changing how it reasons. All demos are offline with a **scripted fake model**: they show control flow, not intelligence.

```bash
cd prototypes
go run ./agent-patterns/reasoning/react
go test -race ./agent-patterns/reasoning/...
```

| Pattern | One line | Who does the checking | Model calls | Reach for it when |
|---|---|---|---|---|
| [chain-of-thought](chain-of-thought/) | write the steps first | code re-computes each step | 1-3 | multi-step questions |
| [step-back](step-back/) | find the principle, then apply | code checks its assumptions | 2-4 | details hide the rule |
| [least-to-most](least-to-most/) | solve parts from easiest up | code checks plan and reuse | 1 + parts | problems made of smaller ones |
| [self-ask](self-ask/) | ask follow-ups, search answers | search supplies facts | 1 + hops | multi-hop facts |
| [react](react/) | think, act, observe | tools supply facts, loop guards | 1 per step | next step depends on the last result |
| [program-aided](program-aided/) | write code, interpreter computes | the interpreter | 1-3 | exact computation |
| [skeleton-of-thought](skeleton-of-thought/) | outline, expand in parallel | none | 1 + points | long independent sections |
| [tree-of-thoughts](tree-of-thoughts/) | branch, rate, keep the best | code validates moves, model rates | grows with width | dead ends are likely |
| [graph-of-thoughts](graph-of-thoughts/) | branch and merge | code scores each thought | parts + merges | split-and-combine tasks |
| [lats](lats/) | tree search over actions | environment reward | highest | retries are possible and scorable |

## How they relate

```
one path        chain-of-thought -> step-back (abstract first) -> least-to-most (decompose first)
path + world    self-ask (search) -> react (any tool) ; program-aided (interpreter)
many paths      tree-of-thoughts (branch) -> graph-of-thoughts (branch + merge)
paths + world   lats = react + tree search + reflection
latency only    skeleton-of-thought
```

Start at the top of the table and move down only when you can show the cheaper one failing.

Related patterns outside this folder: self-consistency (sample several chains and vote) is covered with the evaluation patterns in `../evals/`.

Sources are listed in each pattern's README.
