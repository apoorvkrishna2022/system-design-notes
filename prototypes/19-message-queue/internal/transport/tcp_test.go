package transport

import (
	"net"
	"sync"
	"testing"

	"prototypes/19-message-queue/internal/domain"
	"prototypes/19-message-queue/internal/repository"
	"prototypes/19-message-queue/internal/service"
)

func TestTCPProtocol(t *testing.T) {
	logs := func(int, string, int) (repository.PartitionLog, error) { return &repository.MemoryLog{}, nil }
	c := service.NewCluster(logs, service.Config{Brokers: 3})
	if err := c.CreateTopic("t", 1, 3); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go ServeTCP(ln, c)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			cl, err := Dial(ln.Addr().String())
			if err != nil {
				t.Error(err)
				return
			}
			defer cl.Close()
			for range 25 {
				if _, err := cl.Produce("t", 0, []domain.Msg{{Value: []byte("v")}}, domain.AcksAll); err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	wg.Wait()
	cl, err := Dial(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer cl.Close()
	recs, next, err := cl.Fetch("t", 0, 0, 1000)
	if err != nil || len(recs) != 100 || next != 100 {
		t.Fatalf("%d %d %v", len(recs), next, err)
	}
	if _, _, err := cl.Fetch("nope", 0, 0, 1); err == nil {
		t.Fatal("expected error for unknown topic")
	}
}
