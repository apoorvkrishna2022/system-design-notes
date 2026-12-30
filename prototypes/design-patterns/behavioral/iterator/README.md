# Iterator

**Problem.** A report job must walk every transaction through a paginated API. Offset handling leaks into the caller and duplicates rows when new payments arrive.

```
for t := range All(api) --> [Cursor: buffer, last id] --page(after=last)--> API
```

Run: `go run ./design-patterns/behavioral/iterator`

**Use when** you want to traverse something (pages, rows, a tree, a stream) without exposing how it is stored or fetched.

**Do not use when** you already have a small slice: `for range` is the iterator. Criticism: lazy iteration hides network calls inside an innocent loop, and errors are easy to forget to check.

**Idiomatic Go.** `iter.Seq`/`iter.Seq2` ([package iter](https://pkg.go.dev/iter)). The Next/Err shape is what `bufio.Scanner` and `sql.Rows` use.

**Real systems.** Stripe list endpoints use cursor pagination (`starting_after`) and its client libraries offer auto-pagination ([pagination](https://docs.stripe.com/api/pagination), [auto-pagination](https://docs.stripe.com/api/pagination/auto)).
