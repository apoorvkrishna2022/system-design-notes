# Code as action

Instead of one JSON tool call per turn, the model writes a short program that calls the tools; only what it prints comes back.

The default run uses a **scripted fake model** (programs written in advance); the interpreter and tools really run them.

```
go run ./agent-patterns/control-and-runtime/code-as-action
```

```
 A: model -> call -> result -> model -> call -> result -> ... (history grows each round)
 B: model -> program -> [ interpreter: loop, filter, sum ] -> printed output -> model
```

Files: `internal/interp` (lexer, parser, evaluator, about 440 lines), `main.go` (both agents).

**Safety:** never `eval` model code with a general language. This interpreter has no file, process or network access; only the functions the host passes in, with step, nesting, string and output limits. Production systems use real sandboxes (containers, microVMs, WebAssembly).

Failure cases: a runtime error fed back and fixed, a call to `exec`, an endless loop, a string that doubles forever.

**Use it** for loops, filtering and large intermediate data. **Do not** for a single action, or where each step must be approved.

**Cost:** compare the two `spent:` lines: fewer calls and tokens for B on this task. The token numbers are agentkit's rough estimate. The scripted A asks for one invoice per turn; a real model can send independent calls in one turn, which narrows the call gap (A would still put every result into the history).

**Sources:** [Executable Code Actions Elicit Better LLM Agents](https://arxiv.org/abs/2402.01030) (CodeAct); [smolagents CodeAgent](https://huggingface.co/docs/smolagents/reference/agents); [code execution with MCP](https://www.anthropic.com/engineering/code-execution-with-mcp).
