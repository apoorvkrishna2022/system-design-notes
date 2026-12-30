# Tool use (function calling)

The model does not run code. It replies "call `order_total` with these arguments"; the program checks the request, runs it, and sends the result back.

The default run uses a **scripted fake model**: its replies are written in advance, so this shows control flow, not intelligence. Tool results are computed by the real tool code.

```
go run ./agent-patterns/control-and-runtime/tool-use        # from prototypes/
```

```
 user question
      |
      v
  +-------+   tool_use    +----------------------+
  | model | ------------> | registry             |
  +-------+               |  1 allow-listed name |
      ^                   |  2 schema check      |
      |   tool_result     |  3 Run: value checks |
      +------------------ +----------------------+
      |        (errors are results too)
      v text reply
   answer            guards: call budget, repeated-call detector, stop reason
```

Files: `agent.go` (loop), `tools.go` (tools), `main.go` (scenarios).

Failure cases shown: unknown tool, wrong argument type, out-of-range value, and a model that repeats one call forever.

**Use it** when the answer needs live data or an action. **Do not** when the model can answer from the prompt, or when the steps are fixed (call the functions yourself, it is cheaper and predictable).

**Cost:** one model call per round, plus one for the final answer. Each round resends the whole history and all tool definitions.

**In real systems:** [how tool use works](https://platform.claude.com/docs/en/agents-and-tools/tool-use/how-tool-use-works) in the Claude API; the [MCP tools specification](https://modelcontextprotocol.io/specification/2026-07-28/server/tools) standardises how tools are offered.
