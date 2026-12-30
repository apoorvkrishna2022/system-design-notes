package service

import (
	"fmt"
	"strings"
)

// SMSRules are the requirements that code can check exactly.
func SMSRules(order string, limit int) func(string) error {
	return func(d string) error {
		if n := len([]rune(d)); n > limit {
			return fmt.Errorf("%d characters, limit %d", n, limit)
		}
		if !strings.Contains(d, order) {
			return fmt.Errorf("must mention order %s", order)
		}
		return nil
	}
}
