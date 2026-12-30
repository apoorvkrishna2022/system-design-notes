# Self-Refine

One model generates, scores the draft on several criteria, and refines it with the whole score history in the prompt. Code adds the scores, keeps every draft and returns the best one.

**The model replies are scripted.** By default a fake model returns text written in advance, so the demo shows the control flow, not model intelligence. Parsing, checks, tool results and counts are computed by the code.

```
go run ./agent-patterns/reflection/self-refine          # from prototypes/, offline and free
go test -race ./agent-patterns/reflection/self-refine/...
```

`-live` uses the real API and needs `ANTHROPIC_API_KEY`; it costs money, has not been run for this prototype, and the narration (written for the script) may not match what a real model does.

## Control flow

```
generate --> draft --> feedback {clarity, specificity, brevity, advice}
               ^            |
               |       store (draft, total)
               |            |-- target reached / no new best for P drafts / limit --> best draft
               +-- refine (sees all earlier drafts and scores)
```

## When to use it, and when not

- Use: quality has several dimensions you can name (writing, explanations, prompts) and iterations trade them off.
- Avoid: one objective check exists (use it), or latency matters more than polish.

## Cost in model calls

At most `2N` calls for `N` drafts: 1 generate, `N` feedback, `N-1` refine.

## Failure cases in the demo

- Refinement makes the draft worse: the best draft is returned, not the last.
- Feedback with out-of-range scores (9/5) is discarded, so it cannot win.
- If no draft ever gets usable feedback the run returns an error.

How it differs from reflection: numeric feedback per criterion, the full history in the prompt, and best-so-far selection.

## Code layout

```
self-refine/
  main.go
  internal/repository/  Drafts interface, in-memory implementation, Best()
  internal/service/     the loop and score validation
  internal/demo/
```

Dependencies point one way: `main -> demo -> service -> everything else`. Model access and the tool registry come from `../../internal/agentkit`.

## Try or break

1. Set `Patience` to 5 and watch the script run out.
2. Weight one criterion twice as much in `score`.
3. Return the last draft instead of `Best()` and compare.

## Sources

- [Madaan et al., Self-Refine: Iterative Refinement with Self-Feedback](https://arxiv.org/abs/2303.17651): one model as generator, feedback provider and refiner, with no extra training.

I found no product documentation that says it uses this exact loop.
