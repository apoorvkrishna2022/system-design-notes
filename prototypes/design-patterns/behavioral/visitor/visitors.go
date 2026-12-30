package main

import (
	"fmt"
	"strings"
)

// Total sums the invoice.
type Total struct{ Cents int }

func (t *Total) Compute(c Compute) { t.Cents += c.Hours * c.CentsHour }
func (t *Total) Storage(s Storage) { t.Cents += s.GB * s.CentsGB }
func (t *Total) Support(s Support) { t.Cents += s.FlatCents }
func (t *Total) Bundle(b Bundle) {
	for _, i := range b.Items {
		i.Accept(t)
	}
}

// Tax is a second operation: no item type had to change to add it. Here
// support is a service and taxed at another (made-up) rate.
type Tax struct{ Cents int }

func (t *Tax) Compute(c Compute) { t.Cents += c.Hours * c.CentsHour * 10 / 100 }
func (t *Tax) Storage(s Storage) { t.Cents += s.GB * s.CentsGB * 10 / 100 }
func (t *Tax) Support(s Support) { t.Cents += s.FlatCents * 20 / 100 }
func (t *Tax) Bundle(b Bundle) {
	for _, i := range b.Items {
		i.Accept(t)
	}
}

// Printer renders an indented statement.
type Printer struct {
	Out   strings.Builder
	depth int
}

func (p *Printer) line(format string, args ...any) {
	fmt.Fprintf(&p.Out, "%s"+format+"\n", append([]any{strings.Repeat("  ", p.depth)}, args...)...)
}
func (p *Printer) Compute(c Compute) { p.line("compute %dh @ %dc", c.Hours, c.CentsHour) }
func (p *Printer) Storage(s Storage) { p.line("storage %dGB @ %dc", s.GB, s.CentsGB) }
func (p *Printer) Support(s Support) { p.line("support %dc", s.FlatCents) }
func (p *Printer) Bundle(b Bundle) {
	p.line("bundle %s", b.Name)
	p.depth++
	for _, i := range b.Items {
		i.Accept(p)
	}
	p.depth--
}
