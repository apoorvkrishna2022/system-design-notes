package demo

import (
	"context"
	"testing"

	"prototypes/agent-patterns/reasoning/react/internal/repository"
	"prototypes/agent-patterns/reasoning/react/internal/service"
)

func TestHappyAnswerComesFromTools(t *testing.T) {
	run, err := service.New(Happy(), service.Tools(repository.Default()), nil).Ask(context.Background(), Question)
	if err != nil || !Grounded(run) || run.Observations[len(run.Observations)-1] != "4" {
		t.Fatalf("%+v %v", run, err)
	}
}
