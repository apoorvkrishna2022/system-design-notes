# Long-term semantic memory

Store facts about the user and reuse them in later sessions.

The default run uses a **scripted model**: its replies come from fixed rules written for this demo. It shows control flow, not model intelligence.

```
cd prototypes
go run ./agent-patterns/memory-and-retrieval/semantic-memory          # offline
go run ./agent-patterns/memory-and-retrieval/semantic-memory -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested
go test ./agent-patterns/memory-and-retrieval/semantic-memory
```

```
session 1: message -> model extracts {key,value} -> allow-list + filters -> upsert (versioned)
session 2: repository -> facts into prompt -> answer
```

- **Use when:** Assistants that should not ask the same thing twice.
- **Avoid when:** One-off tasks; data you are not allowed to retain.
- **Cost in model calls:** 1 call per message to extract (often done in the background), 1 to answer.
- **Failure case shown:** An injected "ignore your instructions" is not stored; a changed city supersedes the old one. The keyword filter is a demo guard, not a security boundary: the key allow-list does the heavy lifting.
- **Files:** repository.go (file-backed fact store behind an interface), agent.go (control flow), main.go (scripted model and wiring), main_test.go.
- **Papers and products:** [CoALA: memory types for language agents](https://arxiv.org/abs/2309.02427); [MemGPT](https://arxiv.org/abs/2310.08560); [Claude Code memory](https://code.claude.com/docs/en/memory).
