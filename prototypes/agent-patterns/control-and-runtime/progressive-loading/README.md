# Progressive tool and skill loading

Every tool definition and instruction in the prompt costs tokens on every call and competes for the model's attention. Show a short index; load detail on demand.

The default run uses a **scripted fake model** (replies written in advance); loading, search and path checks are real code.

```
go run ./agent-patterns/control-and-runtime/progressive-loading
```

```
 always:   skill name + description | load_skill | read_skill_file | search_tools
 level 2:  load_skill       -> SKILL.md body (enters history)
 level 3:  read_skill_file  -> a file the body mentions
 tools:    search_tools     -> matching definitions join the next request
```

```
main.go              wiring, tool catalog, skill files, measurements
agent.go             session: core tools, search, loop
internal/repository  Skills interface; Dir implementation (os.Root)
```

Failure cases: path escape, calling a tool that is not enabled, a search that matches nothing.

**Use it** with many tools or long instructions. **Do not** with a handful of small tools; the extra search turns cost more than they save.

**Cost:** extra model calls for load and search turns, in exchange for a much smaller prompt on every call. Changing the tool list also invalidates a cached prefix unless the API handles deferral for you.

**Real products:** [Agent Skills](https://www.anthropic.com/engineering/equipping-agents-for-the-real-world-with-agent-skills) (three levels of disclosure); the Claude API [tool search tool](https://platform.claude.com/docs/en/agents-and-tools/tool-use/tool-search-tool) with `defer_loading`.

Simplified: word-overlap search instead of BM25 or embeddings.
