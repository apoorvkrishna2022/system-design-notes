package service

import (
	"errors"
	"sync"
	"testing"

	"prototypes/22-hotel-reservation/internal/domain"
	"prototypes/22-hotel-reservation/internal/repository"
	"prototypes/22-hotel-reservation/internal/txdb"
)

var days = []string{"2027-01-04", "2027-01-05", "2027-01-06"}

func newStore() repository.TxStore {
	db := txdb.New()
	db.AddCheck(repository.RoomCountCheck)
	return repository.TxStore{DB: db}
}

func setup(t *testing.T, store repository.Store) (*Reservations, *Payments) {
	t.Helper()
	p := NewPayments(repository.NewMemoryPayments())
	s := NewReservations(store, p, Optimistic{})
	if err := s.Prepopulate("245", "king", 10, 10, days); err != nil {
		t.Fatal(err)
	}
	return s, p
}

func req(id, start, end string, n int) domain.Request {
	return domain.Request{ID: id, Guest: "g", Hotel: "245", RoomType: "king", Start: start, End: end, Count: n}
}

func held(s *Reservations, date string) int {
	d, err := s.Quote("245", "king", []string{date})
	if err != nil {
		return -1
	}
	return 11 - d[0].Available
}

func TestSafeStrategiesNeverOversell(t *testing.T) {
	for _, s := range []Strategy{Pessimistic{}, Optimistic{}, Constraint{}} {
		r, err := Race(newStore(), s, 60, 1, 20, 10)
		if err != nil {
			t.Fatal(err)
		}
		if r.Reserved != 22 || r.Booked != 22 || r.SoldOut != 38 || r.Failed != 0 {
			t.Errorf("%s: %+v", s.Name(), r)
		}
	}
}

func TestNaiveOversells(t *testing.T) {
	r, err := Race(repository.TxStore{DB: txdb.New()}, Naive{}, 100, 1, 10, 10)
	if err != nil {
		t.Fatal(err)
	}
	if r.Reserved <= r.Limit {
		t.Skipf("race did not manifest this run: %+v", r)
	}
}

func TestIdempotency(t *testing.T) {
	s, _ := setup(t, newStore())
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := s.Book(req("same", days[0], days[1], 1)); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if got := held(s, days[0]); got != 1 {
		t.Fatalf("held %d, want 1", got)
	}
	if _, _, err := s.Book(req("same", days[0], days[1], 5)); !errors.Is(err, domain.ErrKeyReused) {
		t.Fatalf("key reuse: %v", err)
	}
}

func TestMultiNightIsAtomic(t *testing.T) {
	s, _ := setup(t, newStore())
	if _, _, err := s.Book(req("a", days[0], days[1], 11)); err != nil {
		t.Fatal(err)
	}
	for _, st := range []Strategy{Pessimistic{}, Optimistic{}, Constraint{}} {
		s.Strategy = st
		// one empty night, one full night, listed empty-first via two nights
		if _, _, err := s.Book(req("b", days[0], days[2], 1)); !errors.Is(err, domain.ErrNoRooms) {
			t.Fatalf("%s: %v", st.Name(), err)
		}
		if held(s, days[1]) != 0 {
			t.Fatalf("%s leaked a night", st.Name())
		}
		if _, err := s.Get("b"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("%s left a reservation row behind", st.Name())
		}
	}
}

func TestSagaAndCancel(t *testing.T) {
	s, p := setup(t, newStore())
	r := req("d", days[0], days[1], 2)
	r.Card = "declined"
	if _, _, err := s.Book(r); !errors.Is(err, domain.ErrDeclined) || held(s, days[0]) != 0 {
		t.Fatalf("decline: %v held=%d", err, held(s, days[0]))
	}
	// crash after the charge went through: recovery rolls forward
	s.CrashAfterHold = true
	s.Book(req("p", days[0], days[1], 2))
	p.Charge("p", 1, "")
	fwd, undone, err := s.Recover()
	if err != nil || fwd != 1 || undone != 0 {
		t.Fatal(fwd, undone, err)
	}
	for range 3 {
		res, err := s.Cancel("p")
		if err != nil || res.Status != domain.Refunded {
			t.Fatal(res.Status, err)
		}
	}
	if held(s, days[0]) != 0 || p.Charged("p") {
		t.Fatal("cancel must release once and refund")
	}
}

func TestShardedStore(t *testing.T) {
	store := repository.ShardedStore{Shards: []repository.Store{newStore(), newStore(), newStore()}}
	s, _ := setup(t, store)
	if _, _, err := s.Book(req("x", days[0], days[1], 1)); err != nil {
		t.Fatal(err)
	}
	if r, err := s.Cancel("x"); err != nil || r.Status != domain.Refunded {
		t.Fatal(r, err)
	}
}

func TestTwoPhaseCommit(t *testing.T) {
	a, b := txdb.New(), txdb.New()
	put := func(db *txdb.DB) Participant {
		return func() (Prepared, error) {
			tx := db.Begin()
			return tx, tx.Put("k", 1)
		}
	}
	no := func() (Prepared, error) { return nil, domain.ErrDeclined }
	if _, err := TwoPhaseCommit([]Participant{put(a), no}, false); err == nil || len(a.Scan("")) != 0 {
		t.Fatal("want abort with no data")
	}
	if _, err := TwoPhaseCommit([]Participant{put(a), put(b)}, false); err != nil || len(a.Scan(""))+len(b.Scan("")) != 2 {
		t.Fatal("commit must reach both", err)
	}
}

// The orchestrator charged the card and crashed; the guest then cancels before
// the recovery job runs. The money must come back.
func TestCancelOfChargedPendingReservationRefunds(t *testing.T) {
	s, p := setup(t, newStore())
	s.CrashAfterHold = true
	s.Book(req("p", days[0], days[1], 2))
	p.Charge("p", 100, "")
	res, err := s.Cancel("p")
	if err != nil || res.Status != domain.Canceled || held(s, days[0]) != 0 {
		t.Fatal(res.Status, err)
	}
	if p.Charged("p") {
		t.Fatal("canceled reservation is still charged")
	}
}

// The CHECK constraint would hide a broken lock or version check, so these two
// strategies are also run without it.
func TestLockingStrategiesAreSafeOnTheirOwn(t *testing.T) {
	for _, s := range []Strategy{Pessimistic{}, Optimistic{}} {
		r, err := Race(repository.TxStore{DB: txdb.New()}, s, 60, 1, 20, 10)
		if err != nil || r.Reserved != 22 || r.Booked != 22 || r.Failed != 0 {
			t.Errorf("%s: %+v %v", s.Name(), r, err)
		}
	}
}
