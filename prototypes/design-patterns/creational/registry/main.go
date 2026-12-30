// Command registry selects a storage driver by name. Drivers plug themselves
// in; the core never lists them.
package main

import (
	"fmt"
	"os"

	"prototypes/design-patterns/creational/registry/internal/storage"

	// Blank imports run each package's init(), which calls Register. Removing
	// a line removes the driver from the binary.
	_ "prototypes/design-patterns/creational/registry/internal/drivers/file"
	_ "prototypes/design-patterns/creational/registry/internal/drivers/memory"
)

// openWithout is the alternative: the core must import and name every driver,
// and a third party cannot add one without editing this function.
func openWithout(name string) (string, error) {
	switch name {
	case "memory", "file":
		return "built " + name, nil
	}
	return "", fmt.Errorf("unsupported driver %q: edit the core switch and release it", name)
}

func main() {
	fmt.Println("WITHOUT a registry (central switch):")
	_, err := openWithout("redis")
	fmt.Println(" ", err)

	fmt.Println("WITH a registry:")
	fmt.Println("  registered drivers:", storage.Drivers())
	dir, err := os.MkdirTemp("", "registry-demo")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	for _, name := range storage.Drivers() {
		s, err := storage.Open(name, dir)
		if err == nil {
			err = s.Put("../session:42", "asha")
		}
		if err != nil {
			fmt.Println(" ", name, err)
			continue
		}
		v, err := s.Get("../session:42")
		fmt.Printf("  %-6s get -> %q err=%v\n", name, v, err)
	}
	_, err = storage.Open("redis", "")
	fmt.Println(" ", err)

	defer func() { fmt.Println("  duplicate registration panics:", recover()) }()
	storage.Register("memory", func(string) (storage.Store, error) { return nil, nil })
}
