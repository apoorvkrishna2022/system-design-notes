# DTO (Data Transfer Object)

**Problem.** Serialising internal entities leaks secrets, lets clients set fields they should not, and turns every schema change into an API change.

    JSON -> CreateUserRequest -> User (internal) -> UserResponse -> JSON

Run: `go run ./design-patterns/data-access-and-enterprise/dto`

## When to use
At process boundaries: public APIs, queues, RPC, versioned contracts.

## When NOT to use / criticism
Between layers of one small program, identical structs plus mapping code are pure overhead. Fowler's original motive was reducing the number of remote calls by sending one bigger object.

## Idiomatic Go
Plain structs with JSON tags beside the handler. `json:"-"` hides a field but is opt-out; a separate response struct is opt-in. `DisallowUnknownFields` is strict and can break forward compatibility; choose per API.

## Seen in real systems
`encoding/json` struct tags; Protocol Buffers messages are generated DTOs.
Source: [Fowler, Data Transfer Object](https://martinfowler.com/eaaCatalog/dataTransferObject.html)
