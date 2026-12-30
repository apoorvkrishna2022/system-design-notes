package repository

import "prototypes/agent-patterns/evals/sandboxed-code-benchmark/internal/domain"

func c(fn string, want int64, args ...int64) domain.Case {
	return domain.Case{Func: fn, Args: args, Want: want}
}

// StaticTasks is an in-memory task set. Real benchmarks mine these from
// repository history and freeze an environment image per task.
type StaticTasks struct{}

// All implements Tasks.
func (StaticTasks) All() []domain.Task {
	return []domain.Task{
		{
			ID:     "clamp",
			Prompt: "clamp(x, lo, hi) must limit x to the range lo..hi.",
			Buggy: `func clamp(x, lo, hi) {
  if x < lo { return lo }
  return x
}`,
			Visible:    []domain.Case{c("clamp", 10, 15, 0, 10)},
			FailToPass: []domain.Case{c("clamp", 10, 15, 0, 10), c("clamp", 7, 99, 1, 7)},
			PassToPass: []domain.Case{c("clamp", 0, -5, 0, 10), c("clamp", 5, 5, 0, 10)},
		},
		{
			ID:     "sumto",
			Prompt: "sumto(n) must return 1+2+...+n.",
			Buggy: `func sumto(n) {
  s = 0
  i = 1
  while i < n { s = s + i; i = i + 1 }
  return s
}`,
			Visible:    []domain.Case{c("sumto", 10, 4)},
			FailToPass: []domain.Case{c("sumto", 55, 10), c("sumto", 1, 1)},
			PassToPass: []domain.Case{c("sumto", 0, 0)},
		},
		{
			ID:     "gcd",
			Prompt: "gcd(a, b) must return the greatest common divisor of two non-negative numbers.",
			Buggy: `func gcd(a, b) {
  while b != 0 { a = b; b = a % b }
  return a
}`,
			Visible:    []domain.Case{c("gcd", 6, 48, 18)},
			FailToPass: []domain.Case{c("gcd", 6, 48, 18), c("gcd", 1, 17, 5)},
			PassToPass: []domain.Case{c("gcd", 9, 9, 0)},
		},
		{
			ID:     "max3",
			Prompt: "max3(a, b, c) must return the largest of three numbers.",
			Buggy: `func max3(a, b, c) {
  if a > b { return a }
  if b > c { return b }
  return c
}`,
			Visible:    []domain.Case{c("max3", 9, 5, 1, 9)},
			FailToPass: []domain.Case{c("max3", 9, 5, 1, 9), c("max3", 8, 3, 2, 8)},
			PassToPass: []domain.Case{c("max3", 7, 7, 1, 2), c("max3", 6, 1, 6, 2)},
		},
	}
}
