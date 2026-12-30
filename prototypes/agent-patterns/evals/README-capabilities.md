# Capability evals

Six patterns that test a specific agent capability, each with a case where the obvious check is fooled. All run offline with scripted replies, so they show how to measure, not how any model performs.

| Pattern | Question | Ground truth | Naive eval that is fooled | Eval cost in model calls |
|---|---|---|---|---|
| [planning-quality](planning-quality/) | Is the plan executable, safe and short? | simulator and search | action overlap, exact match | none |
| [memory-recall-update](memory-recall-update/) | Does memory recall, update, forget and abstain? | gold facts per question | recall of unchanged facts | 1 per session + 1 per question |
| [multi-agent-coordination](multi-agent-coordination/) | Did the team pass on what mattered? | fact list and event log | final answer only | none |
| [self-correction](self-correction/) | Does revising help or harm? | computed answers, paired arms | oracle-gated revision | 1 to 3 per problem per arm |
| [step-trace-thread](step-trace-thread/) | At which level does it fail? | end state of the order database | step or turn checks alone | none |
| [sandboxed-code-benchmark](sandboxed-code-benchmark/) | Does the code change really fix the bug? | hidden tests in a clean sandbox | tests in the agent's workspace | up to 8 per trial |

## Choosing

- Effects of actions can be written down: simulate (planning).
- The agent changes state: check the end state, then use step and turn checks to locate the fault.
- Something persists across sessions: test update, delete and abstain, not just recall.
- Several agents: keep the log and trace information flow; outcome alone hides luck.
- Adding a reflection step: run paired arms first, without gold labels in the loop.
- Output is executable: hidden tests, fresh sandbox, grade only the artifact.

## Where the list comes from

The starting point was the Survey on Evaluation of LLM-based Agents (https://arxiv.org/abs/2503.16416), which covers planning, tool use, self-reflection and memory as capabilities, software-engineering benchmarks, and stepwise and trajectory assessment in frameworks. It says a standard self-reflection benchmark is still missing. As far as the part I read shows (its first 100,000 characters and a section summary), it has no dedicated multi-agent section, so that pattern follows MAST (https://arxiv.org/abs/2503.13657) and MultiAgentBench (https://arxiv.org/abs/2503.01935).

Tool-call and trajectory scoring, judges, repeated trials, RAG, red-team and production monitoring are separate folders in this directory, outside this index.
