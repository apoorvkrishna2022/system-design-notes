# Model fallback and cost-based routing

Send easy work to a cheap model, hard work to a strong one, and keep working when a model is down.

The default run uses **scripted fake models**: the "cheap" one is written to make particular mistakes, so the scores show how each *policy* behaves, not how good any real model is. Prices are illustrative.

```
go run ./agent-patterns/control-and-runtime/fallback-routing
```

```
 route (before): looks hard? ------------------------------> strong
 cascade (after): cheap -> verifier --pass--> done
                              \--fail / error / refusal---> strong
 breaker: 2 failures -> skip that model -> after cooldown try one probe
```

Files: `router.go` (tiers, verifier, cascade, router, breaker), `main.go` (data, fakes, comparison).

What to notice: a verifier that only checks the format accepts wrong answers; the arithmetic-and-grounding verifier still accepts one internally consistent wrong answer (invoice D); routing that document straight to the strong model fixes it. The routing rule here was written knowing the failure; real routers are learned or tuned on data.

**Use it** at volume, with a checkable output. **Do not** when you cannot tell a good answer from a bad one: you will save money and ship errors.

**Cost:** a rejected cheap answer pays for both calls; the cascade saves only if most are accepted.

**Sources:** [FrugalGPT](https://arxiv.org/abs/2305.05176) (cascades); [RouteLLM](https://arxiv.org/abs/2406.18665v4) (learned routing). With `-live` the tiers use two models and cost money.
