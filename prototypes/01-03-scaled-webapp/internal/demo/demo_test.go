package demo

import (
	"sync"
	"testing"

	"prototypes/01-03-scaled-webapp/internal/machine"
	"prototypes/01-03-scaled-webapp/internal/repository"
	"prototypes/01-03-scaled-webapp/internal/transport"
)

func TestLBSkipsDeadServerAndStatelessSessionSurvives(t *testing.T) {
	db, err := repository.NewDB("d", machine.New(4), "")
	if err != nil {
		t.Fatal(err)
	}
	s := NewStack(Options{Posts: db, Webs: 2, Stateless: true})
	s.Nodes[0].Kill()
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := s.Do(transport.Request{Op: "post", Token: s.Tokens[i], Text: "x"})
			if err != nil || res.Status != 200 || res.Server != "web2" {
				t.Errorf("%+v %v", res, err)
			}
		}()
	}
	wg.Wait()
}
