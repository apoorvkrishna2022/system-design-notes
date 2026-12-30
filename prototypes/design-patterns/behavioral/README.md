# Behavioral patterns

How objects share work and communicate. Each folder has a demo (without the pattern, then with it), tests and a README.

From `prototypes/`: `go run ./design-patterns/behavioral/<name>` and `go test -race ./design-patterns/behavioral/...`

| Pattern | Scenario | How to tell it apart |
|---|---|---|
| [chain-of-responsibility](chain-of-responsibility/) | API gatekeeping | Each step can stop the request; a *Decorator* normally always passes through |
| [command](command/) | Wallet transfers | An *action* as a value (queue, log, undo); *Strategy* is a way of doing, not a thing to do |
| [interpreter](interpreter/) | Fraud rule language | Starts from *text*; [*Specification*](../data-access-and-enterprise/specification/) composes rules in code |
| [iterator](iterator/) | Paginated API | Hands out elements; *Visitor* dispatches on their types |
| [mediator](mediator/) | Order checkout | The hub *knows* the parties and decides; *Observer* just announces |
| [memento](memento/) | Config rollback | Restores saved *state*; *Command* undo reverses an operation |
| [observer](observer/) | Order events | One-to-many; the publisher does not know the listeners |
| [state](state/) | Payment lifecycle | The object swaps its own behaviour over time; *Strategy* is chosen from outside |
| [strategy](strategy/) | Load balancing | Replaces the whole algorithm |
| [template-method](template-method/) | Statement import | Keeps the skeleton, replaces steps |
| [visitor](visitor/) | Invoice operations | New operations without changing types |
| [null-object](null-object/) | Optional cache and metrics | A do-nothing implementation instead of nil (not GoF) |

The first eleven are the Gang of Four behavioral patterns.

Suggested order: strategy, state, template-method, observer, mediator, command, memento, chain-of-responsibility, iterator, visitor, interpreter, null-object.
