# Long-term procedural memory

Save a tool sequence that worked and replay it.

The default run uses a **scripted model**: its replies come from fixed rules written for this demo. It shows control flow, not model intelligence.

```
cd prototypes
go run ./agent-patterns/memory-and-retrieval/procedural-memory          # offline
go run ./agent-patterns/memory-and-retrieval/procedural-memory -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested
go test ./agent-patterns/memory-and-retrieval/procedural-memory
```

```
task -> known skill? -> replay without the model -> verified? done
             | no, or failed (disable it)
         model plans -> verified? save as next version
```

- **Use when:** Frequent, stable workflows.
- **Avoid when:** Tasks whose right steps depend on details of each case.
- **Cost in model calls:** 0 calls on a successful replay; several when planning.
- **Failure case shown:** A policy change breaks the replay; the skill is disabled, replanned and saved as v2. An unverified "done" is never saved. There is one skill and no task matching, to keep the lifecycle visible.
- **Files:** repository.go (skill store), agent.go (control flow), main.go (scripted model and wiring), main_test.go.
- **Papers and products:** [Voyager: a skill library of code](https://arxiv.org/abs/2305.16291); [CoALA](https://arxiv.org/abs/2309.02427).
