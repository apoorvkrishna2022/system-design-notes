// Package demo runs the narrated scenarios.
package demo

import (
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"prototypes/22-hotel-reservation/internal/domain"
	"prototypes/22-hotel-reservation/internal/lru"
	"prototypes/22-hotel-reservation/internal/repository"
	"prototypes/22-hotel-reservation/internal/service"
	"prototypes/22-hotel-reservation/internal/txdb"
)

func section(title string) { fmt.Printf("\n=== %s ===\n", title) }

var week = []string{"2027-01-04", "2027-01-05", "2027-01-06", "2027-01-07", "2027-01-08"}

type world struct {
	db  *txdb.DB
	svc *service.Reservations
}

func newWorld(db *txdb.DB, s service.Strategy, rooms int) (world, error) {
	db.AddCheck(repository.RoomCountCheck)
	svc := service.NewReservations(repository.TxStore{DB: db}, service.NewPayments(repository.NewMemoryPayments()), s)
	return world{db, svc}, svc.Prepopulate("245", "king", rooms, 10, week)
}

// held returns rooms reserved on the first night.
func (w world) held() int {
	var i domain.Inventory
	tx := w.db.Begin()
	defer tx.Rollback()
	tx.Get(domain.InventoryKey("245", "king", week[0]), &i)
	return i.Reserved
}

func request(id, guest string, count int) domain.Request {
	return domain.Request{ID: id, Guest: guest, Hotel: "245", RoomType: "king", Start: "2027-01-04", End: "2027-01-06", Count: count}
}

// Run executes every scenario; dir holds the write-ahead log.
func Run(dir string) error {
	for _, step := range []func() error{races, deadlock, idempotency, saga, twoPhase, cdcCache, lifecycle} {
		if err := step(); err != nil {
			return err
		}
	}
	if err := durability(filepath.Join(dir, "demo.wal")); err != nil {
		return err
	}
	return sharding()
}

func races() error {
	section("1. Many users, same rooms: 300 bookings, 100 rooms, 10% overbooking (limit 110)")
	fmt.Println("strategy      booked sold-out failed  reserved/limit  retries lock-waits     time")
	for _, roomTypes := range []int{1, 300} {
		if roomTypes > 1 {
			fmt.Printf("-- low contention: the same 300 users spread over %d room types --\n", roomTypes)
		}
		for _, s := range service.Strategies {
			db := txdb.New()
			if (s != service.Naive{}) { // the naive design has no database safety net
				db.AddCheck(repository.RoomCountCheck)
			}
			r, err := service.Race(repository.TxStore{DB: db}, s, 300, roomTypes, 100, 10)
			if err != nil {
				return err
			}
			note := ""
			if r.Reserved > r.Limit {
				note = fmt.Sprintf("  <- OVERSOLD by %d", r.Reserved-r.Limit)
			}
			waits, _ := db.Locks.Stats()
			fmt.Printf("%-13s %6d %8d %6d %9d/%-4d %9d %10d %8s%s\n", s.Name(), r.Booked, r.SoldOut,
				r.Failed, r.Reserved, r.Limit, r.Retries, waits, r.Elapsed.Round(time.Millisecond), note)
		}
	}
	return nil
}

func deadlock() error {
	section("2. Deadlock: two transactions lock two dates in opposite order")
	db := txdb.New()
	a, b := db.Begin(), db.Begin()
	var x int
	a.GetForUpdate("jan-04", &x)
	b.GetForUpdate("jan-05", &x)
	got := make(chan error, 1)
	go func() { _, err := a.GetForUpdate("jan-05", &x); got <- err }()
	time.Sleep(20 * time.Millisecond)
	_, errB := b.GetForUpdate("jan-04", &x)
	fmt.Println("tx B asking for jan-04:", errB)
	b.Rollback()
	fmt.Println("tx A after B rolled back, error:", <-got)
	a.Rollback()
	fmt.Println("(booking code avoids this by always locking dates in ascending order)")
	return nil
}

func idempotency() error {
	section("3. One user, many clicks: idempotency key = reservationID")
	for _, sameID := range []bool{false, true} {
		w, err := newWorld(txdb.New(), service.Pessimistic{}, 100)
		if err != nil {
			return err
		}
		var wg sync.WaitGroup
		var mu sync.Mutex
		created, replayed := 0, 0
		for i := range 5 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				id := "order-1"
				if !sameID {
					id = fmt.Sprintf("click-%d", i) // server makes a new ID per request
				}
				_, dup, err := w.svc.Book(request(id, "ann", 1))
				mu.Lock()
				defer mu.Unlock()
				if err == nil && dup {
					replayed++
				} else if err == nil {
					created++
				}
			}()
		}
		wg.Wait()
		label := "new ID per click (bad)  "
		if sameID {
			label = "one ID per order (good) "
		}
		fmt.Printf("%s 5 clicks -> reservations=%d replays=%d, rooms held: %d\n", label, created, replayed, w.held())
	}
	return nil
}

func saga() error {
	section("4. Saga across reservation and payment services (card declined)")
	for _, compensate := range []bool{false, true} {
		w, err := newWorld(txdb.New(), service.Optimistic{}, 10)
		if err != nil {
			return err
		}
		w.svc.Compensate = compensate
		r := request("o1", "bob", 3)
		r.Card = "declined"
		_, _, err = w.svc.Book(r)
		cur, _ := w.svc.Get("o1")
		fmt.Printf("compensate=%-5v  %v -> status=%s, rooms still held=%d\n", compensate, err, cur.Status, w.held())
	}
	w, err := newWorld(txdb.New(), service.Optimistic{}, 10)
	if err != nil {
		return err
	}
	w.svc.CrashAfterHold = true
	_, _, err = w.svc.Book(request("o2", "cat", 2))
	fmt.Printf("orchestrator crash between steps: %v; rooms held=%d\n", err, w.held())
	fwd, undone, err := w.svc.Recover()
	if err != nil {
		return err
	}
	fmt.Printf("recovery job: rolled forward=%d, compensated=%d; rooms held=%d\n", fwd, undone, w.held())
	return nil
}

func twoPhase() error {
	section("5. Two-phase commit: coordinator dies after prepare")
	invDB, payDB := txdb.New(), txdb.New()
	invDB.Locks.Timeout = 100 * time.Millisecond
	write := func(db *txdb.DB, key string) service.Participant {
		return func() (service.Prepared, error) {
			tx := db.Begin()
			return tx, tx.Put(key, 1)
		}
	}
	prepared, err := service.TwoPhaseCommit([]service.Participant{write(invDB, "room"), write(payDB, "charge")}, true)
	fmt.Printf("%v; %d participants left prepared\n", err, len(prepared))
	other := invDB.Begin()
	began := time.Now()
	err = other.Put("room", 2)
	fmt.Printf("another guest touching that room waited %s -> %v\n", time.Since(began).Round(time.Millisecond), err)
	other.Rollback()
	for _, p := range prepared {
		p.Rollback()
	}
	return nil
}

func cdcCache() error {
	section("6. Cache fed by change data capture (CDC lag 100ms)")
	db := txdb.New()
	cache := lru.New(100, time.Minute)
	syncer := repository.StartCacheSyncer(db.Log, cache, 100*time.Millisecond)
	defer syncer.Stop()
	w, err := newWorld(db, service.Pessimistic{}, 2)
	if err != nil {
		return err
	}
	syncer.CatchUp()
	key := domain.InventoryKey("245", "king", week[0])
	v, _ := cache.Get(key)
	fmt.Println("cache says available:", v)
	if _, _, err := w.svc.Book(request("c1", "dee", 2)); err != nil {
		return err
	}
	v, _ = cache.Get(key)
	fmt.Println("right after a 2-room booking the cache still says:", v, "(stale)")
	_, _, err = w.svc.Book(request("c2", "eve", 1))
	fmt.Println("a user who trusts it and books gets:", err, "(the database is the authority)")
	syncer.CatchUp()
	v, _ = cache.Get(key)
	hits, misses := cache.Stats()
	fmt.Printf("after CDC catches up the cache says: %d   (hits=%d misses=%d)\n", v, hits, misses)
	return nil
}

func lifecycle() error {
	section("7. Cancel, state machine, per-date prices")
	w, err := newWorld(txdb.New(), service.Optimistic{}, 10)
	if err != nil {
		return err
	}
	req := request("p1", "fay", 4)
	req.Start, req.End = "2027-01-07", "2027-01-09"
	r, _, err := w.svc.Book(req)
	if err != nil {
		return err
	}
	fmt.Printf("booked 4 rooms Thu+Fri: status=%s total=%d\n", r.Status, r.Total)
	days, err := w.svc.Quote("245", "king", week[3:])
	if err != nil {
		return err
	}
	fmt.Printf("next quote (demand raised it): %+v\n", days)
	for range 2 {
		if r, err = w.svc.Cancel("p1"); err != nil {
			return err
		}
		fmt.Println("cancel ->", r.Status)
	}
	_, err = w.svc.Transition("p1", domain.Paid)
	fmt.Println("illegal transition:", err)
	return nil
}

func durability(path string) error {
	section("8. Durability: WAL replay after a crash")
	db1, _, err := txdb.Open(path, true)
	if err != nil {
		return err
	}
	w1, err := newWorld(db1, service.Pessimistic{}, 10)
	if err != nil {
		return err
	}
	if _, _, err := w1.svc.Book(request("w1", "gil", 3)); err != nil {
		return err
	}
	if err := db1.CrashMidAppend(); err != nil {
		return err
	}
	db2, n, err := txdb.Open(path, true)
	if err != nil {
		return err
	}
	defer db2.Close()
	w2 := world{db2, service.NewReservations(repository.TxStore{DB: db2}, nil, service.Pessimistic{})}
	r, err := w2.svc.Get("w1")
	if err != nil {
		return err
	}
	fmt.Printf("replayed %d commits, torn tail dropped; reservation w1 is %s, rooms held=%d\n", n, r.Status, w2.held())
	return nil
}

func sharding() error {
	section("9. Sharding by hash(hotel_id)")
	store := repository.ShardedStore{}
	for range 4 {
		db := txdb.New()
		db.AddCheck(repository.RoomCountCheck)
		store.Shards = append(store.Shards, repository.TxStore{DB: db})
	}
	svc := service.NewReservations(store, service.NewPayments(repository.NewMemoryPayments()), service.Optimistic{})
	for _, h := range []string{"245", "246", "247"} {
		if err := svc.Prepopulate(h, "king", 10, 10, week); err != nil {
			return err
		}
		req := request("s-"+h, "hal", 1)
		req.Hotel = h
		if _, _, err := svc.Book(req); err != nil {
			return err
		}
		fmt.Printf("hotel %s booked on shard %d\n", h, repository.ShardOf(h, 4))
	}
	history, err := svc.History("hal")
	if err != nil {
		return err
	}
	fmt.Println("hal's history (no hotel ID, so every shard is asked):", len(history), "reservations")
	lo, hi, moved := repository.ShardReport(5000, 16)
	fmt.Printf("5000 hotels on 16 shards: %d..%d per shard; adding a 17th shard moves %d hotels (%d%%)\n", lo, hi, moved, moved/50)
	return nil
}
