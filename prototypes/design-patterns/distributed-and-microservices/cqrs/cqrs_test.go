package main

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestCQRS(t *testing.T) {
	w, r := NewWriteModel(), NewReadModel()
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			w.PlaceOrder(OrderPlaced{fmt.Sprint(i), "a", 2})
			r.Sync(w)
		})
	}
	wg.Wait()
	r.Sync(w)
	if got := r.TopCustomers(5); len(got) != 1 || got[0].Orders != 100 || got[0].Paise != 200 {
		t.Fatal(got)
	}
	if err := w.PlaceOrder(OrderPlaced{"0", "a", 2}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
}
