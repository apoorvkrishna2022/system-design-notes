package agentkit

import (
	"errors"
	"flag"
	"os"
)

// Options holds the command line choice between the fake and a real model.
type Options struct {
	Live  bool
	Model string
	// getenv is replaced in tests.
	getenv func(string) string
}

// AddFlags registers -live and -model. Call before fs.Parse; pass
// flag.CommandLine in a main program.
func AddFlags(fs *flag.FlagSet) *Options {
	o := &Options{getenv: os.Getenv}
	fs.BoolVar(&o.Live, "live", false, "call the real API (needs ANTHROPIC_API_KEY, costs money)")
	fs.StringVar(&o.Model, "model", "", "model for -live (default $AGENT_MODEL, else "+DefaultModel+")")
	return o
}

func (o *Options) env(k string) string {
	if o.getenv == nil { // Options built by hand, not by AddFlags
		return os.Getenv(k)
	}
	return o.getenv(k)
}

func (o *Options) modelName() string {
	if o.Model != "" {
		return o.Model
	}
	if m := o.env("AGENT_MODEL"); m != "" {
		return m
	}
	return DefaultModel
}

// Select returns fake unless -live was given. A key in the environment alone
// never causes a paid call.
func (o *Options) Select(fake Model) (Model, error) {
	if !o.Live {
		return fake, nil
	}
	key := o.env("ANTHROPIC_API_KEY")
	if key == "" {
		return nil, errors.New("-live needs ANTHROPIC_API_KEY to be set")
	}
	return NewClient(Config{APIKey: key, Model: o.modelName()}), nil
}

// Banner is the line a demo prints first, so nobody mistakes a script for a model.
func (o *Options) Banner() string {
	if o.Live {
		return "model: " + o.modelName() + " (live API, replies vary and cost money)"
	}
	return "model: scripted fake (replies are written in advance; this shows control flow, not intelligence)"
}
