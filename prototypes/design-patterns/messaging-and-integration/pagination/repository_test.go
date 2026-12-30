package main

import (
	"errors"
	"testing"
)

func TestCursorVisitsEveryRowOnceDespiteTiesAndChanges(t *testing.T) {
	r := NewMemoryRepository([]byte("k"))
	for i := int64(1); i <= 100; i++ {
		r.Insert(Post{ID: i, CreatedAt: i / 10}) // many equal timestamps
	}
	seen := map[int64]int{}
	cursor, next := "", int64(1000)
	for {
		p, err := r.ByCursor(cursor, 7)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range p.Posts {
			seen[x.ID]++
		}
		if p.Next == "" {
			break
		}
		cursor = p.Next
		r.Delete(p.Posts[len(p.Posts)-1].ID) // delete the row the cursor points at
		r.Insert(Post{ID: next, CreatedAt: next})
		next++
	}
	for i := int64(1); i <= 100; i++ {
		if seen[i] != 1 {
			t.Fatalf("row %d seen %d times", i, seen[i])
		}
	}
}

func TestBadInput(t *testing.T) {
	r := seed(5)
	for _, c := range []string{"!!", "abc", NewMemoryRepository([]byte("other")).encode(Post{ID: 1})} {
		if _, err := r.ByCursor(c, 2); !errors.Is(err, ErrBadCursor) {
			t.Errorf("%q: %v", c, err)
		}
	}
	if len(r.ByOffset(99, 2).Posts) != 0 || len(r.ByOffset(-1, 2).Posts) != 2 {
		t.Error("offset bounds")
	}
}
