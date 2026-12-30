# Tool design (mistake-proofing the agent-computer interface)

The same model mistakes against two versions of one tool. This is the appendix advice of the article, not one of its workflows.

```
model -> edit_file("config","1","5") -> Sloppy: edits the wrong file everywhere, says "ok"
                                     -> Strict: "path must be absolute" -> "matches 2 places" -> correct edit
```

## Run (from `prototypes/`)

```sh
go run ./agent-patterns/workflows/tool-design
go test -race ./agent-patterns/workflows/tool-design/...
# real model, costs money, needs ANTHROPIC_API_KEY:  add -live
```

**The default replies are scripted.** The demo shows control flow, not model intelligence.
With `-live` a real model may not make the scripted mistakes, so the failure cases may not appear.

## What the demo shows

1. The sloppy tool edits the test config instead of production, and changes the timeout too.
2. The strict tool refuses both mistakes with errors that say how to fix the call.

## When to use

Always, for any tool that writes. Cheap to do and it needs no extra model calls on the happy path.

**Not when:** strictness that rejects legitimate calls only costs retries; offer an explicit option (such as replace-all) instead.

## Cost in model calls

Sloppy: 2 calls and a wrong result. Strict: 4 calls and a correct one. A model that gets it right first time pays 2.

## Where it is used

- [Anthropic: Building effective agents](https://www.anthropic.com/engineering/building-effective-agents), appendix 2: requiring absolute file paths removed a class of mistakes in their SWE-bench agent.

## Code, in reading order

```
internal/repository/fs.go        FS: in-memory, with a current directory
internal/service/editors.go      Editor: Sloppy and Strict, and the loop
internal/demo/demo.go            scenarios
```

Dependencies point inwards: `main -> demo -> service -> repository/domain`. Written here: the pattern itself and everything in the tree above. From the standard library: `path`, `strings`. No real files are touched. The model client, tool registry, budget and trace come from `agent-patterns/internal/agentkit`.

## Try or break

- Add a `replace_all` flag to Strict. How should it be described to the model?
- Improve an error message and think about what the model would do with the old one.
