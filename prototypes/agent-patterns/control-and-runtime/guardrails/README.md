# Input and output guardrails

Checks that sit outside the model, so they hold even when the model misbehaves.

The default run uses a **scripted fake model** (replies written in advance); the rails are real code.

```
go run ./agent-patterns/control-and-runtime/guardrails
```

```
 user -> [length] [override phrases] [redact cards] -> model -> [no foreign email] [no promises] -> user
              trip: model not called                              trip: retry once, then fixed reply
```

The last scenario is a deliberate miss: a paraphrase passes the keyword rail. Pattern filters catch accidents and lazy attacks only. For real protection limit what the model can *do* (see `../prompt-injection-dual-llm`).

**Use it** for hard rules: data that must not reach the model or the user, replies the business may not make. **Do not** rely on it as the only security layer. False positives are the other cost: tune with real traffic.

**Cost:** code rails are free; a retry doubles the call. Classifier-model rails add a call each.

**Real products:** the [OpenAI Agents SDK guardrails](https://openai.github.io/openai-agents-python/guardrails/) have input and output "tripwires" that stop a run.
