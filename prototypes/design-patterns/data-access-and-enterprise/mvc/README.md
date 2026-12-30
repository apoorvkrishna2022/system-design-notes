# MVC (Model View Controller)

**Problem.** Handlers that parse input, apply rules and build output in one function cannot change one without breaking the others.

    request -> controller --calls--> model (domain + repository)
                   |                    |
                   +--picks--> view <---+ data

Run: `go run ./design-patterns/data-access-and-enterprise/mvc`

## When to use
Server-rendered apps and APIs offering several representations.

## When NOT to use / criticism
Controllers grow fat and models turn into bare records (add a service layer). "MVC" means different things: in classic Smalltalk/GUI MVC the view observes the model; in web MVC the controller picks a view per request (this demo). MVP and MVVM are GUI variants.

## Idiomatic Go
`net/http` handlers as controllers, `html/template` for views, plain structs and a store as the model. No framework needed.

## Seen in real systems
Ruby on Rails and Spring MVC; Django calls its variant Model-Template-View.
Source: [Fowler, Model View Controller](https://martinfowler.com/eaaCatalog/modelViewController.html)
