# Generator-verifier

Several generators propose candidates, deterministic code verifies them, and rejections feed the next round. Only a verified candidate is ever returned.

**The model replies are scripted.** By default a fake model returns text written in advance, so the demo shows the control flow, not model intelligence. Parsing, checks, tool results and counts are computed by the code.

```
go run ./agent-patterns/reflection/generator-verifier          # from prototypes/, offline and free
go test -race ./agent-patterns/reflection/generator-verifier/...
```

`-live` uses the real API and needs `ANTHROPIC_API_KEY`; it costs money, has not been run for this prototype, and the narration (written for the script) may not match what a real model does.

## Control flow

```
problem --> gen-1  gen-2  gen-3 (concurrent) --> verifier (code): public + hidden tests
              ^                                      |-- any pass --> return it
              +---- reasons (never hidden values) ---+-- none ------> next round, then fail
```

## When to use it, and when not

- Use: checking is much cheaper and more reliable than producing: code, SQL against fixtures, plans with constraints.
- Avoid: the verifier is weak (it will be satisfied by overfitting) or is just another opinion.

## Cost in model calls

At most `width x rounds` calls (6 in the demo). Generators run concurrently, so trace order varies between runs; verdicts do not.

## Failure cases in the demo

- `2*n-1` passes every public test and fails the hidden ones.
- `os.Remove("x")` is just an invalid expression: candidates are interpreted by a tiny calculator, never executed.
- When nothing passes, no answer is returned.

"fails a hidden test" is still a signal: with enough rounds a generator could probe it, so keep the round limit low.

## Code layout

```
generator-verifier/
  main.go
  internal/domain/      Problem with public and hidden cases
  internal/repository/  Problems interface (stands for a test store)
  internal/service/     verifier and search
  internal/demo/
  ../internal/expr/     hand-written integer interpreter
```

Dependencies point one way: `main -> demo -> service -> everything else`. Model access and the tool registry come from `../../internal/agentkit`.

## Try or break

1. Delete the hidden cases and see what gets accepted.
2. Set `Width` to 1 and `Rounds` to 6 and compare.
3. Put the hidden values into the feedback and write a candidate that exploits them.

## Sources

- [Cobbe et al., Training Verifiers to Solve Math Word Problems](https://arxiv.org/abs/2110.14168): sample many solutions and pick the one a trained verifier ranks highest. (Their verifier is a model; this one is code.)
- [Google DeepMind, FunSearch](https://deepmind.google/blog/funsearch-making-new-discoveries-in-mathematical-sciences-using-large-language-models/): an LLM proposes programs and an automatic evaluator scores them in a loop.
