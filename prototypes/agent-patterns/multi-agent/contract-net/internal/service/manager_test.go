package service

import (
	"context"
	"errors"
	"testing"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/contract-net/internal/domain"
	"prototypes/agent-patterns/multi-agent/contract-net/internal/repository"
)

func TestReAwardReputationAndBadBids(t *testing.T) {
	f := kit.NewFake().
		On("cheap", kit.Say(`{"accept":true,"cost":1,"confidence":1}`), kit.Say("wrong")).
		On("good", kit.Say(`{"accept":true,"cost":10,"confidence":0.9}`), kit.Say("right")).
		On("cheat", kit.Say(`{"accept":true,"cost":-5,"confidence":9}`))
	dir := repository.NewMemory(domain.Contractor{Name: "cheap"}, domain.Contractor{Name: "good"}, domain.Contractor{Name: "cheat"})
	task := domain.Task{ID: "t", Check: func(s string) error {
		if s != "right" {
			return errors.New("no")
		}
		return nil
	}}
	_, who, err := Manager{Model: f, Directory: dir}.Award(context.Background(), task)
	if err != nil || who != "good" {
		t.Fatal(who, err)
	}
	all := dir.All()
	if all[0].Reliability() >= all[1].Reliability() || all[2].Won != 0 {
		t.Fatalf("%+v", all)
	}
}
