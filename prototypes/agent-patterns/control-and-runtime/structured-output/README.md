# Structured output with repair

Code cannot use "Meera wants two kettles". It needs a typed value, and it must assume the model can get it wrong.

The default run uses a **scripted fake model** (replies written in advance); the validation and error messages are real.

```
go run ./agent-patterns/control-and-runtime/structured-output
```

```
 email -> model -> reply -> strip fence -> schema check -> business rules -> Order
            ^                                  |                |
            +------- reply + exact error ------+----------------+   (max N attempts)
                                                        else -> give up, send to a person
```

Failure cases: prose instead of JSON, value outside an enum, schema-valid but wrong total, endless failure, truncated reply.

**Use it** whenever a program consumes the reply. Where the API offers constrained output ([Claude structured outputs](https://platform.claude.com/docs/en/build-with-claude/structured-outputs): `output_config.format`), use that for shape, and still keep the business-rule layer: a schema cannot say that the total equals the sum of the lines, and the docs note that a refusal or token limit can end a response early. agentkit does not expose that API field, so this prototype validates in code.

**Do not use** for free-form text meant for people.

**Cost:** 1 call when it works; each repair adds a call that resends the history, so it grows with every attempt. Cap it.
