# Reflexion (episodic memory)

The agent acts, an external evaluator reports success or failure, the model writes a short lesson, and the lesson is stored. The next trial reads it. No weights change.

**The model replies are scripted.** By default a fake model returns text written in advance, so the demo shows the control flow, not model intelligence. Parsing, checks, tool results and counts are computed by the code.

```
go run ./agent-patterns/reflection/reflexion          # from prototypes/, offline and free
go test -race ./agent-patterns/reflection/reflexion/...
```

`-live` uses the real API and needs `ANTHROPIC_API_KEY`; it costs money, has not been run for this prototype, and the narration (written for the script) may not match what a real model does.

## Control flow

```
+------------------ episodic memory (last 3 lessons, JSON file)
        |                              ^
        v                              | lesson
task --> actor --> plan --> environment (code) --fail--> reflector
                                  |
                                 ok --> done          (max T trials)
```

## When to use it, and when not

- Use: tasks you can retry, with a real success signal: tests, a simulator, a validator.
- Avoid: one-shot or irreversible actions (a real card charge cannot be retried), or no reliable signal.

## Cost in model calls

Success on trial `k` costs `2k-1` calls; giving up after `T` trials costs `2T-1`.

## Failure cases in the demo

- Vague lessons ("Try harder.") change nothing; the trial limit stops the loop.
- Invalid plans and unknown actions are feedback, not crashes.
- Lessons are model output: capped in length, windowed, and only ever placed in the prompt as notes.

The scripted actor applies a fix only when the matching lesson is in its prompt. That demonstrates the data path, not learning ability.

## Code layout

```
reflexion/
  main.go
  internal/env/         the order pipeline and its hidden rules (the evaluator)
  internal/repository/  Episodes interface, file-backed implementation (temp file)
  internal/service/     the trial loop
  internal/demo/        scenarios and the scripted policy
```

Dependencies point one way: `main -> demo -> service -> everything else`. Model access and the tool registry come from `../../internal/agentkit`.

## Try or break

1. Set the memory window to 1 and see whether the order still ships.
2. Add a rule to `env` (fraud check before charge) and extend the script.
3. Hand-edit the memory file between runs with a misleading lesson.

## Sources

- [Shinn et al., Reflexion: Language Agents with Verbal Reinforcement Learning](https://arxiv.org/abs/2303.11366): the method, evaluated on decision-making, programming and reasoning tasks.

I found no product documentation that says it uses this exact loop.
