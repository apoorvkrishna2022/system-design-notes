# Short-term memory: sliding window

Send only the newest part of the conversation.

The default run uses a **scripted model**: its replies come from fixed rules written for this demo. It shows control flow, not model intelligence.

```
cd prototypes
go run ./agent-patterns/memory-and-retrieval/short-term-window          # offline
go run ./agent-patterns/memory-and-retrieval/short-term-window -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested
go test ./agent-patterns/memory-and-retrieval/short-term-window
```

```
[ old turns ........ | newest turns that fit the token limit ] -> model
  optional: pin the first message
  a tool call and its result are one unit and are never split
```

- **Use when:** Chats where only recent turns matter.
- **Avoid when:** Facts from early turns are needed later (use compaction or long-term memory).
- **Cost in model calls:** No extra calls.
- **Failure case shown:** "Last N messages" orphans a tool result, which an API rejects. A valid window still forgets the order number; pinning fixes that one case only. The newest unit is kept even if it alone exceeds the limit.
- **Files:** agent.go (control flow), main.go (scripted model and wiring), main_test.go.
- **Papers and products:** [LangChain: short-term memory](https://docs.langchain.com/oss/langchain/short-term-memory).
