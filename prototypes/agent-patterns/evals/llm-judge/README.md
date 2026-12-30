# LLM-as-judge with a rubric

A second model grades each output against a written rubric and a reference, for qualities that code cannot check.

```
cd prototypes
go run ./agent-patterns/evals/llm-judge
go test -race ./agent-patterns/evals/llm-judge/...
```

**The judge is scripted.** By default no model is called: the judge's replies are written in advance or produced by a small rule, so the demo shows control flow and arithmetic, not model intelligence. The `-live` flag (with `ANTHROPIC_API_KEY`) calls a real model and costs money. It has not been run for this prototype, and live results will differ from the text below.

## Control flow

```
case (question, reference, answer)
   |  one call per criterion, answer escaped inside <answer>
   v
judge -> {"critique", "verdict": pass|fail|unknown}
   |  unreadable? retry once, then "unknown" (never "pass")
   v
gate: required criterion fails -> FAIL; required unknown -> UNKNOWN
```

## Where the naive eval is fooled

- A "length and friendly words" score ranks the confidently wrong reply far above the correct short one.
- Averaging the criteria passes the wrong reply, because good manners outweigh the wrong fact. A required-criterion gate does not.
- A verdict parser that searches for "pass" reads a quoted injection as a pass. The strict JSON parser rejects it.

Escaping and strict parsing stop an answer from breaking the prompt structure or the parser. They do not make a real model immune to persuasion inside the answer; test that separately.

## When to use / not

Use when correctness needs reading comprehension and you have a reference. Do not use it where an exact match, schema or state check works: those are free and repeatable. Calibrate it before trusting its numbers (`../judge-calibration`).

## Cost in model calls

Cases x criteria, plus one per repaired reply. The demo makes 10: 3 cases x 3 criteria and 1 retry. The reference is resent on every call.

## Layout

```
llm-judge/
  main.go              flags, then demo.Run
  internal/domain/     types (imports no other layer)
  internal/repository/ the cases to grade
  internal/service/    the mechanism; takes kit.Model
  internal/demo/       fixtures, the scripted judge, the narrated scenarios
```
Dependencies point inward, towards domain. There is no transport layer because this is a command-line demo. The shared `agentkit` (model interface, fake, budget, trace) is in `../../internal/`.

Suggested reading order: `internal/service/judge.go`, then `internal/demo/demo.go`.

## Built from scratch vs standard library

Hand-written: rubric prompt, output validation, bounded repair loop, gating. Standard library: `encoding/json`.

## Real products and papers

- Anthropic, [Demystifying evals for AI agents](https://anthropic.com/engineering/demystifying-evals-for-ai-agents): structured rubrics, an isolated judge per dimension, an "Unknown" way out, calibration against human experts.
- Liu et al., [G-Eval](https://arxiv.org/abs/2303.16634): an LLM judge that reasons step by step and fills in a form.
- Hamel Husain, [Using LLM-as-a-Judge](https://hamel.dev/blog/posts/llm-judge/): binary pass/fail with a written critique.

## Try and break

- Make `tone` required and see which outcomes change.
- Make the judge answer `unknown` for `grounded`.
- Delete the `escape` call and run the tests.
