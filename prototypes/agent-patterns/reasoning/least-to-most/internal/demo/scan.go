package demo

import (
	"slices"
	"strings"
)

// Interpret is the ground truth for the command language, a toy modelled on
// the SCAN benchmark. The service never sees it: it only grades.
func Interpret(cmd string) string {
	for _, op := range []string{" after ", " and "} {
		if a, b, ok := strings.Cut(cmd, op); ok {
			if op == " after " {
				a, b = b, a
			}
			return Interpret(a) + " " + Interpret(b)
		}
	}
	words := strings.Fields(cmd)
	if len(words) == 0 {
		return ""
	}
	times := map[string]int{"twice": 2, "thrice": 3}[words[len(words)-1]]
	if times > 0 {
		one := Interpret(strings.Join(words[:len(words)-1], " "))
		return strings.Join(slices.Repeat([]string{one}, times), " ")
	}
	if len(words) == 2 && words[1] == "left" {
		return "LTURN " + strings.ToUpper(words[0])
	}
	return strings.ToUpper(cmd)
}
