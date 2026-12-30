// Package domain is the Game of 24: combine numbers until only 24 is left.
package domain

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Goal is the number to reach.
const Goal = 24

// Node is one partial solution: a thought and the numbers left after it.
type Node struct {
	ID, Parent int // Parent 0 means none
	Numbers    []int
	Op         string  // the step that produced Numbers
	Value      float64 // how promising it looks, 0..1
}

// Key identifies a state regardless of how it was reached.
func Key(numbers []int) string {
	parts := make([]string, len(numbers))
	for i, n := range numbers {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, " ")
}

var opRe = regexp.MustCompile(`^(\d{1,6})\s*([+\-*/])\s*(\d{1,6})$`)

// Apply validates a proposed step against the state and computes the result
// itself. The model proposes; it never gets to say what the result is.
func Apply(numbers []int, step string) (next []int, op string, err error) {
	m := opRe.FindStringSubmatch(strings.TrimSpace(step))
	if m == nil {
		return nil, "", errors.New("not of the form a op b")
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[3])
	next = slices.Clone(numbers)
	for _, x := range []int{a, b} { // each operand uses up one number
		i := slices.Index(next, x)
		if i < 0 {
			return nil, "", fmt.Errorf("%d is not available", x)
		}
		next = slices.Delete(next, i, i+1)
	}
	var r int
	switch m[2] {
	case "+":
		r = a + b
	case "-":
		r = a - b
	case "*":
		r = a * b
	case "/":
		if b == 0 || a%b != 0 {
			return nil, "", errors.New("division is not exact (this prototype uses whole numbers)")
		}
		r = a / b
	}
	next = append(next, r)
	slices.Sort(next)
	return next, fmt.Sprintf("%d %s %d = %d", a, m[2], b, r), nil
}
