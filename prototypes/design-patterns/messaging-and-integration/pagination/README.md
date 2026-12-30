# Pagination: Offset vs Cursor

Run from `prototypes/`: `go run ./design-patterns/messaging-and-integration/pagination`

**Problem.** "Page 2 = skip 3" counts positions, and positions move when rows are inserted or deleted.

```
offset:  [10 9 8][7 6 5]     skip 3 rows, whatever they are now
cursor:  [9 8 7] | resume strictly after (created_at=7, id=7)
```

Files: `repository.go` (one `PostRepository` interface, both styles, signed opaque cursor), `main.go`. The sorted slice stands for a database index; inserting into it is O(n), unlike a B-tree.

| | offset | cursor (keyset) |
|---|---|---|
| jump to page N, show total pages | yes | no |
| stable while data changes | no | yes, for a fixed sort key |
| deep-page cost | grows with N | index seek + limit |

**Use offset** for small, mostly static admin tables. **Use cursors** for feeds, logs and public APIs.

**Criticism of cursors.** No random access, the sort key must be unique and should not change after creation (an edited "updated_at" moves rows), and each sort order needs its own index and cursor. New rows above page 1 are only seen on reload.

**Real systems.** Slack moved from offset to cursor pagination ([engineering post](https://slack.engineering/evolving-api-pagination-at-slack/), [current docs](https://docs.slack.dev/apis/web-api/pagination)). In the stdlib, `sql.Rows` is a cursor in the database sense, a different thing held open on a connection.

**Try breaking it.** Encode only `CreatedAt` in the cursor and run the test: rows with equal timestamps disappear.
