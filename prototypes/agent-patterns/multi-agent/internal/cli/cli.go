// Package cli is the command-line wiring shared by the multi-agent demos.
package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// Pick turns a scripted fake into the model to use: the fake itself, or the real
// API when -live was given (kit.Options.Select has this signature).
type Pick func(fake kit.Model) (kit.Model, error)

// Offline always keeps the fake. Tests use it.
func Offline(fake kit.Model) (kit.Model, error) { return fake, nil }

// Main parses flags, prints the banner and runs a demo.
func Main(run func(ctx context.Context, w io.Writer, pick Pick) error) {
	opts := kit.AddFlags(flag.CommandLine)
	flag.Parse()
	fmt.Println(opts.Banner())
	if err := run(context.Background(), os.Stdout, opts.Select); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
