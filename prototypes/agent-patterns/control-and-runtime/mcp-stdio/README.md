# MCP-style tool server over stdio JSON-RPC

Tools move out of the agent into a separate process that any host can plug in. The host starts the server and exchanges one JSON message per line on stdin/stdout.

The default run uses a **scripted fake model** (replies written in advance); the subprocess, protocol and tools are real.

```
go run ./agent-patterns/control-and-runtime/mcp-stdio
```

```
 model <-> host (agent loop, allow-list) <-> client ==stdin/stdout==> server process (tools)

 client: server/discover ---- modern server: result
                         \--- old server: error -> initialize -> notifications/initialized
         tools/list, tools/call
```

Files: `protocol.go` (messages), `server.go`, `client.go`, `main.go` (spawn, agent loop).

Two kinds of failure: a **protocol error** (unknown tool: JSON-RPC error) and a **tool error** (bad input: a normal result with `isError: true`, so the model can fix it). Also handled: parse errors, unsupported version, non-protocol text on stdout, a hung server (deadline), and a server offering more tools than the host wants.

**Use it** when tools are reused by several hosts or written by another team. **Do not** for tools that only one program needs; a function call is simpler. A third-party server is untrusted code and its descriptions reach your model.

**Cost:** no extra model calls; one process and a round trip per tool call. Every exposed definition costs input tokens (see `../progressive-loading`).

**Spec (revision 2026-07-28):** [stdio transport](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports/stdio), [discovery](https://modelcontextprotocol.io/specification/2026-07-28/server/discover), [tools](https://modelcontextprotocol.io/specification/2026-07-28/server/tools), [changes](https://modelcontextprotocol.io/specification/latest/changelog); older [lifecycle](https://modelcontextprotocol.io/specification/2025-11-25/basic/lifecycle).

This is a teaching subset, not a conformant implementation: no pagination, resources, prompts, cancellation, or HTTP transport, and one request at a time.
