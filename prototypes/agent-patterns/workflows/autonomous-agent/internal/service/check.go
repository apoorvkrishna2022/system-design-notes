package service

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"prototypes/agent-patterns/workflows/autonomous-agent/internal/repository"
)

// ConfigCheck is the "test suite": app.conf must have a port from 1024 to 65535
// and a positive worker count.
func ConfigCheck(w repository.Workspace) error {
	content, err := w.Read("app.conf")
	if err != nil {
		return errors.New("app.conf cannot be read")
	}
	values := map[string]int{}
	for _, line := range strings.Split(content, "\n") {
		k, v, ok := strings.Cut(line, "=")
		if n, err := strconv.Atoi(v); ok && err == nil {
			values[k] = n
		}
	}
	if p := values["port"]; p < 1024 || p > 65535 {
		return fmt.Errorf("port must be 1024-65535, got %d", p)
	}
	if values["workers"] < 1 {
		return errors.New("workers must be a positive number")
	}
	return nil
}
