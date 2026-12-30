# Structural patterns

How to compose objects. Run any of them from `prototypes/` with `go run ./design-patterns/structural/<folder>`.

| Folder | Scenario | How to tell it apart |
|---|---|---|
| [adapter](adapter/) | two payment SDKs behind one interface | **changes** the interface of one object so it fits |
| [bridge](bridge/) | notification kinds x channels | splits two dimensions **up front** so each grows alone |
| [composite](composite/) | readiness check tree | one item and a group share an interface (**tree**) |
| [decorator](decorator/) | retry, cache, metrics on a price client | same interface, **adds behaviour**, freely stacked |
| [facade](facade/) | place-order over inventory, payment, shipping | **new, simpler** interface over many objects |
| [flyweight](flyweight/) | interning log metadata | **shares** immutable state to save memory |
| [proxy](proxy/) | lazy, protected, remote report store | same interface, **controls access** to the subject |
| [middleware-chain](middleware-chain/) | orders API gateway | stacked HTTP decorators where any link may **stop** |

The first seven are the classic Gang of Four structural patterns ([catalogue](https://refactoring.guru/design-patterns/structural-patterns)); middleware chain is a backend addition.

Related ideas not built here: [Anti-Corruption Layer](https://learn.microsoft.com/azure/architecture/patterns/anti-corruption-layer) (adapter/facade between whole subsystems); sidecar and ambassador (a proxy deployed as a separate process); Private Class Data (in Go, unexported fields).

Suggested order: adapter, decorator, proxy, middleware-chain, facade, composite, bridge, flyweight.
