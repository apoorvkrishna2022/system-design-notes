# Reflection, verification and self-improvement patterns

Eight ways to get a better answer than the first one. All run offline with a **scripted fake model**: they show control flow, not model intelligence. Run from `prototypes/`:

```
go run ./agent-patterns/reflection/<pattern>
go test -race ./agent-patterns/reflection/...
```

| Pattern | Who judges | What persists | Model calls | Main risk |
|---|---|---|---|---|
| [reflection](reflection/) | the same model, in words | nothing | up to `2R` | approves its own mistakes |
| [self-refine](self-refine/) | the same model, scores per criterion | drafts within one run | up to `2N` | scores drift; keep the best |
| [reflexion](reflexion/) | external signal (code) | lessons across trials | `2k-1` | vague lessons |
| [critic](critic/) | the model, with tool evidence | nothing | `1 + turns` | checks the wrong thing |
| [chain-of-verification](chain-of-verification/) | the same model, in fresh contexts | nothing | `N + 3` | shared wrong knowledge |
| [constitutional-critique](constitutional-critique/) | the model against written principles, plus a code guard | the principles | `1 + P x passes + revisions` | critic misses a violation |
| [generator-verifier](generator-verifier/) | code | nothing | up to `width x rounds` | weak tests, overfitting |
| [skill-library](skill-library/) | code tests | verified skills | 1 per attempt | too few examples |

## Choosing

1. Can code check the answer? Use **generator-verifier**. If the checked result is reusable, add a **skill library**.
2. Can a tool check parts of it? Use **CRITIC**.
3. Can you retry the task and observe success or failure? Use **Reflexion**.
4. Only the model can judge? For listed facts use **chain-of-verification**, for policy rules **constitutional critique**, for quality on several axes **self-refine**, otherwise plain **reflection**.

Rows 1 to 3 bring in information the model did not have. The rest only re-examine what it already knows, which is the limitation reported in [Huang et al.](https://arxiv.org/abs/2310.01798)

## Shared code

- `internal/shared/`: demo setup (budget, trace) and strict parsing of JSON replies.
- `internal/expr/`: the hand-written integer interpreter used by CRITIC and generator-verifier.

## Scope

Neighbouring ideas not built in this group include multi-agent debate, self-consistency voting and tree search with reflection. The session's web search budget ran out before this list could be checked further, so it may not be complete.
