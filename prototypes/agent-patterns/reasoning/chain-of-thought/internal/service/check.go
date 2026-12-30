package service

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	stepRe   = regexp.MustCompile(`^Step:\s*(-?\d{1,9})\s*([+\-*/])\s*(-?\d{1,9})\s*=\s*(-?\d{1,18})$`)
	answerRe = regexp.MustCompile(`(?m)^Answer:\s*(-?\d{1,18})\s*$`)
)

// parseAnswer reads the last "Answer: N" line.
func parseAnswer(text string) (int, error) {
	all := answerRe.FindAllStringSubmatch(text, -1)
	if len(all) == 0 {
		return 0, errors.New(`no "Answer: N" line`)
	}
	return strconv.Atoi(all[len(all)-1][1])
}

// CheckChain re-does every "Step: a op b = c" line. Writing the reasoning out is
// what makes this possible: a bare answer gives the program nothing to inspect.
func CheckChain(text string) (answer int, err error) {
	last, steps := 0, 0
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "Step:") {
			continue
		}
		if steps++; steps > 20 {
			return 0, errors.New("more than 20 steps")
		}
		m := stepRe.FindStringSubmatch(line)
		if m == nil {
			return 0, fmt.Errorf("step %d is not of the form a op b = c", steps)
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[3])
		claimed, _ := strconv.Atoi(m[4])
		var got int
		switch m[2] {
		case "+":
			got = a + b
		case "-":
			got = a - b
		case "*":
			got = a * b
		case "/":
			if b == 0 || a%b != 0 {
				return 0, fmt.Errorf("step %d: %d / %d is not a whole number", steps, a, b)
			}
			got = a / b
		}
		if got != claimed {
			return 0, fmt.Errorf("step %d is wrong: %d %s %d is %d, not %d", steps, a, m[2], b, got, claimed)
		}
		last = got
	}
	if steps == 0 {
		return 0, errors.New("no reasoning steps")
	}
	answer, err = parseAnswer(text)
	if err != nil {
		return 0, err
	}
	if answer != last {
		return 0, fmt.Errorf("answer %d does not match the last step %d", answer, last)
	}
	return answer, nil
}
