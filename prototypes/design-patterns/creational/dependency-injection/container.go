package main

import (
	"errors"
	"fmt"
	"reflect"
)

// Container is a tiny runtime DI container, roughly the idea behind
// reflection-based libraries: register constructors, ask for a type, and it
// builds the graph depth-first. Every value is built once per container.
// Not safe for concurrent use: resolve everything during startup.
type Container struct {
	providers map[reflect.Type]reflect.Value
	built     map[reflect.Type]reflect.Value
	building  map[reflect.Type]bool // the current path, to detect cycles
}

var (
	ErrMissing = errors.New("no provider")
	ErrCycle   = errors.New("dependency cycle")
)

func NewContainer() *Container {
	return &Container{map[reflect.Type]reflect.Value{}, map[reflect.Type]reflect.Value{}, map[reflect.Type]bool{}}
}

// Provide registers a constructor of the form func(deps...) T.
func (c *Container) Provide(ctor any) {
	v := reflect.ValueOf(ctor)
	if v.Kind() != reflect.Func || v.Type().NumOut() != 1 {
		panic("Provide wants func(...) T")
	}
	c.providers[v.Type().Out(0)] = v
}

// Resolve fills *target with a fully wired value.
func (c *Container) Resolve(target any) error {
	out := reflect.ValueOf(target).Elem()
	v, err := c.build(out.Type())
	if err != nil {
		return err
	}
	out.Set(v)
	return nil
}

func (c *Container) build(t reflect.Type) (reflect.Value, error) {
	if v, ok := c.built[t]; ok {
		return v, nil
	}
	ctor, ok := c.providers[t]
	if !ok {
		return reflect.Value{}, fmt.Errorf("%w for %v", ErrMissing, t)
	}
	if c.building[t] {
		return reflect.Value{}, fmt.Errorf("%w at %v", ErrCycle, t)
	}
	c.building[t] = true
	defer delete(c.building, t)
	args := make([]reflect.Value, ctor.Type().NumIn())
	for i := range args {
		a, err := c.build(ctor.Type().In(i))
		if err != nil {
			return reflect.Value{}, fmt.Errorf("needed by %v: %w", t, err)
		}
		args[i] = a
	}
	v := ctor.Call(args)[0]
	c.built[t] = v
	return v, nil
}
