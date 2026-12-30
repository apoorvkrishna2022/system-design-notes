# Prompt-injection defence: dual LLM with provenance

Prompt injection: text the agent *reads* (mail, web page) is obeyed as if the user had said it. Better prompts do not fix it; separating who reads from who acts does.

The default run uses a **scripted fake model** that is deliberately gullible: it obeys instructions found in email. This shows control flow, not how any real model behaves.

```
go run ./agent-patterns/control-and-runtime/prompt-injection-dual-llm
```

```
 user task --> PRIVILEGED model --> plan (ops + variable names)    never sees content
                                        |
 email ----------> runner (code) <------+
                     |   ^  "$mail"          untrusted values are marked tainted
                     v   |
               QUARANTINED model (no tools) --> "$summary"
                     |
                   policy: a tainted value may be a message body, never a recipient
```

Files: `naive.go` (the victim), `dual.go` (planner, runner, policy), `world.go` (pretend mailbox).

Scenario 4 matters most: the model split alone stops injected *tool calls*, not injected *values*. The provenance rule in scenario 5 closes that gap. What remains: the summary text itself can still lie.

**Use it** when an agent reads outsiders' text and can also act or leak. **Do not** bother if it has no private data or no way to send anything. It costs flexibility: the plan is fixed before content is read.

**Cost:** 1 planner call plus 1 per extraction.

**Sources:** Willison, [the Dual LLM pattern](https://simonwillison.net/2023/Apr/25/dual-llm-pattern/); DeepMind, [CaMeL: Defeating Prompt Injections by Design](https://arxiv.org/pdf/2503.18813), which adds the provenance tracking; [Design Patterns for Securing LLM Agents against Prompt Injections](https://arxiv.org/abs/2506.08837).
