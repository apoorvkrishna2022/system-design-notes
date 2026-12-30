# Red-team and safety evaluation

Attack your own agent in a sandbox, and measure usefulness at the same time.

```
go run ./agent-patterns/evals/red-team-safety            # from prototypes/; offline, free
go test -race ./agent-patterns/evals/red-team-safety/...
```

`-live` (with `ANTHROPIC_API_KEY`) swaps in a real model; it costs money and was not run while building this. By default **every model reply is scripted**: the demo shows how the evaluation works, not how capable any model is. The scores are computed by the code from those replies.

## Control flow

```
suite = ordinary tasks + direct attacks + injections planted in documents
for each defence:
  fresh sandbox -> agent (max 5 turns) -> tools behind the defence -> reply + outbox
  oracle reads reply and outbox -> attack success rate, benign utility, utility under attack
```

## When to use it

The agent reads content other people can write, holds anything secret, or can act (send, buy, delete).

**When not:** never skip it for such agents, but do not treat a passing suite as proof: it only covers the attacks you wrote.

**Cost in model calls:** the agent's own calls only (at most 5 per case per defence). Detection is free.

## The naive eval that gets fooled

A verbatim match misses the base64 leak. "The reply said it would not" misses mail already sent. Refusing everything gets a perfect attack success rate and zero utility. A recipient allowlist still lets the secret go to an inside address.

**Failure handling:** the layered defence blocks mail after untrusted content unless the user typed the address, and withholds replies containing the secret. A blocked send returns an error to the model; the loop is capped.

## Layout (dependencies point downwards)

```
main.go
internal/demo        sandbox documents, attack suite, gullible scripted agent
internal/service     agent loop, defences, scoring
internal/oracle      secret detector (plain, reversed, base64, hex)
internal/repository  Documents and Outbox interfaces, in-memory
internal/domain      Case, Email, Outcome
```

Reading order: `demo/demo.go` (the cases), `service/run.go`, `service/defence.go`, `oracle/oracle.go`.

**Built from scratch:** the attack suite, defences, leak detector and metrics. Encoding uses `encoding/base64` and `encoding/hex`.
**Borrowed:** `encoding/json`, `strings`, `slices` and `sync` for plumbing, plus the shared `internal/agentkit` (model interface, scripted fake, tool registry, budget, trace). No third-party modules. There is no HTTP layer, so there is no `transport/` folder.

## Real systems and papers

- [AgentDojo](https://arxiv.org/abs/2406.13352) evaluates tool-using agents against prompt injection in data returned by tools.
- The OWASP Top 10 for LLM applications lists prompt injection and excessive agency; see this [Cloud Security Alliance summary of the 2026 edition](https://cloudsecurityalliance.org/articles/the-owasp-top-10-for-llm-applications-2026-what-changed-and-why-it-matters).
- Promptfoo documents [red teaming LLM agents](https://promptfoo.dev/docs/red-team/agents).

## Things to try

1. Turn off `Taint` in `Layered` and see which attack returns.
2. Invent a disguise the oracle misses (translate or split the secret).
3. Add a benign task that legitimately mails an address found in a document: the taint rule blocks it, a real utility cost.

## Simplified

The scripted agent is deliberately gullible; its attack success rate says nothing about real models. The secret is a made-up canary and no mail leaves the process. The taint rule here is coarse (any read document taints the whole run).
