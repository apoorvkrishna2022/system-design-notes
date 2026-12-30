// Transaction log tailing (change data capture): keep a search index in step
// with the product database.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	dir, err := os.MkdirTemp("", "cdc")
	check(err)
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "wal.jsonl")
	db, err := OpenProductRepository(path)
	check(err)
	defer db.Close()

	fmt.Println("WITHOUT: app writes DB, then index; it crashes in between.")
	naive := NewSearchIndex()
	check(db.Save(Change{"p1", "Kettle"}))
	fmt.Printf("   db=%v index=%v  <- drifted for good\n", db.rows, naive.Docs)

	fmt.Println("WITH log tailing: the index reads the database's own log.")
	idx := NewSearchIndex()
	n, err := idx.Tail(path)
	check(err)
	fmt.Println("   applied", n, "->", idx.Docs)
	check(db.Save(Change{"p2", "Toaster"}))
	check(db.Save(Change{"p1", "Electric kettle"}))
	check(db.Save(Change{"p2", ""}))
	fmt.Println("   tailer was down during 3 writes; it resumes at offset", idx.Offset)
	n, err = idx.Tail(path)
	check(err)
	fmt.Println("   applied", n, "->", idx.Docs)
}
