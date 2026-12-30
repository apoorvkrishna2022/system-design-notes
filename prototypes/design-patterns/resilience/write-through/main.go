// Command write-through stores user settings that are read back at once.
package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type memDB struct {
	mu    sync.Mutex
	rows  map[string]string
	fail  bool
	reads int
}

func (d *memDB) Save(k, v string) error {
	time.Sleep(2 * time.Millisecond) // disk
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.fail {
		return errors.New("disk full")
	}
	d.rows[k] = v
	return nil
}

func (d *memDB) Load(k string) (string, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.reads++
	v, ok := d.rows[k]
	return v, ok
}

func main() {
	fmt.Println("== WITHOUT write-through: database written, cached copy left alone ==")
	db := &memDB{rows: map[string]string{}}
	_ = db.Save("theme", "light")
	cache := map[string]string{"theme": "light"}
	_ = db.Save("theme", "dark")
	fmt.Println("  user picked dark, page shows:", cache["theme"])

	fmt.Println("\n== WITH write-through ==")
	w := New(db)
	start := time.Now()
	_ = w.Put("theme", "dark")
	took := time.Since(start)
	v, _ := w.Get("theme")
	fmt.Printf("  page shows %s, database reads=%d; the write cost %v (waits for disk)\n", v, db.reads, took.Round(time.Millisecond))

	db.fail = true
	err := w.Put("theme", "blue")
	v, _ = w.Get("theme")
	fmt.Printf("  failed write: err=%v, page still shows %s\n", err, v)
}
