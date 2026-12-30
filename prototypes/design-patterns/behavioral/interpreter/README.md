# Interpreter

**Problem.** Fraud analysts change screening rules often. Rules written in Go need a redeploy each time.

```
"amount > 1000 and age < 30" --lexer--> tokens --parser--> And            Eval(ctx)
                                                          /    \         ---------> true/false
                                              amount > 1000   age < 30
```

Run: `go run ./design-patterns/behavioral/interpreter`  Read: `ast.go` (the pattern), then `lexer.go`, `parser.go`.

GoF Interpreter covers the tree and `Eval`. The lexer and parser are the extra work needed to build that tree from text.

**Use when** you have a small, stable language: filters, feature-flag targeting, alert conditions.

**Do not use when** the grammar keeps growing. You will reinvent a programming language badly; embed an existing expression language instead. Criticism: one type per grammar rule, and tree walking is slow compared to compiled code. User-supplied rules need limits (see `maxDepth`).

**Idiomatic Go.** A recursive type switch over plain node structs is equally common when there are many operations.

**Real systems.** `text/template` and `regexp` in the standard library parse a small language once and execute it many times. The `text/template` lexer uses state functions ([Pike's talk](https://go.googlesource.com/talks/+/master%5E/content/2011/lex.slide)).
