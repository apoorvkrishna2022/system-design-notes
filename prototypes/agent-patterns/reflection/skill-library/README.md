# Skill library (Voyager-style)

The agent writes a small program for a task, code tests it on examples, and only a passing program is saved. Later tasks retrieve it and build on it. A skill here is a pipeline of string primitives and earlier skills.

**The model replies are scripted.** By default a fake model returns text written in advance, so the demo shows the control flow, not model intelligence. Parsing, checks, tool results and counts are computed by the code.

```
go run ./agent-patterns/reflection/skill-library          # from prototypes/, offline and free
go test -race ./agent-patterns/reflection/skill-library/...
```

`-live` uses the real API and needs `ANTHROPIC_API_KEY`; it costs money, has not been run for this prototype, and the narration (written for the script) may not match what a real model does.

## Control flow

```
task --> retrieve top 3 skills (word-count cosine) --> model proposes {name, description, steps}
                                                               |
             library (JSON file) <-- save -- pass -- verify on examples (depth + op limits)
                                                               |fail
                                                               +--> feedback, max N attempts
```

## When to use it, and when not

- Use: recurring tasks whose solutions can be tested and composed.
- Avoid: one-off tasks, or no way to test a skill (a bad skill poisons everything built on it).

## Cost in model calls

1 call per attempt, at most `N` per task. Using a saved skill costs no model call.

## Failure cases in the demo

- A wrong first proposal is rejected with the failing example.
- Self-reference, an unknown step and overwriting an existing skill are refused.
- A hand-edited recursive skill is stopped by the depth limit (see tests).

Passing the examples does not prove a skill is general. More examples mean stronger evidence.

## Code layout

```
skill-library/
  main.go
  internal/domain/      Skill, Task, Example
  internal/repository/  Skills interface, file-backed implementation
  internal/retrieval/   word-count cosine similarity, written by hand
  internal/service/     pipeline interpreter, verification, learning loop
  internal/demo/
```

Dependencies point one way: `main -> demo -> service -> everything else`. Model access and the tool registry come from `../../internal/agentkit`.

## Try or break

1. Describe a task with synonyms ("tidy a heading") and see retrieval find nothing.
2. Give a task a single weak example and save a wrong skill.
3. Add a primitive and learn a skill that needs it.

## Sources

- [Wang et al., Voyager: An Open-Ended Embodied Agent with Large Language Models](https://arxiv.org/abs/2305.16291): verified code skills stored and retrieved by description embedding, composed into bigger ones.
- [Agent Skills](https://platform.claude.com/docs/en/agents-and-tools/agent-skills/overview): a related product feature with a description used for discovery and contents loaded on demand. Its skills are written and uploaded packages, not learned by this verify-then-save loop.
