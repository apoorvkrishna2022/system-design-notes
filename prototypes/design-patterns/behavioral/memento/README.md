# Memento

**Problem.** A bad config push must be rolled back exactly. A naive copy shares maps and slices with the live object, so the "backup" changes too.

```
Config (originator) --Save()--> Snapshot (opaque) --> History (caretaker)
       <------------Restore(snapshot)----------------------'
```

Run: `go run ./design-patterns/behavioral/memento`

**Use when** you need undo, rollback or checkpoints without letting other code depend on the object's internals.

**Do not use when** state is huge or changes often: full copies cost memory. Store diffs, use an append-only log, or use immutable structures instead.

**Memento vs Command undo.** Memento restores a saved *state*. Command reverses an *operation*.

**Idiomatic Go.** If a struct holds only values, `backup := *c` is already a memento. The pain appears with maps, slices and pointers.

**Real systems.** Database savepoints (`SAVEPOINT` / `ROLLBACK TO`) and versioned configuration or deployment rollbacks follow the same idea, usually storing logs or diffs instead of full copies.
