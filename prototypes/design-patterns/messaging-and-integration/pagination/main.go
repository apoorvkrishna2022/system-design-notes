// Pagination styles: reading a live social feed page by page.
package main

import "fmt"

func seed(n int) *MemoryRepository {
	r := NewMemoryRepository([]byte("demo-cursor-key"))
	for i := int64(1); i <= int64(n); i++ {
		r.Insert(Post{ID: i, CreatedAt: i})
	}
	return r
}

func ids(p Page) (out []int64) {
	for _, x := range p.Posts {
		out = append(out, x.ID)
	}
	return out
}

func main() {
	fmt.Println("WITH OFFSET: a post is published between page 1 and page 2")
	r := seed(9)
	fmt.Println("  page 1:", ids(r.ByOffset(0, 3)))
	r.Insert(Post{ID: 10, CreatedAt: 10})
	fmt.Println("  page 2:", ids(r.ByOffset(3, 3)), "<- 7 shown twice")
	r.Delete(10)
	r.Delete(9)
	fmt.Println("  after deleting 10 and 9, page 3:", ids(r.ByOffset(6, 3)), "<- 3 and 2 were never shown")

	fmt.Println("\nWITH CURSOR: same changes")
	r = seed(9)
	p1, _ := r.ByCursor("", 3)
	fmt.Println("  page 1:", ids(p1), "next =", p1.Next)
	r.Insert(Post{ID: 10, CreatedAt: 10})
	p2, _ := r.ByCursor(p1.Next, 3)
	fmt.Println("  page 2:", ids(p2))
	r.Delete(10)
	r.Delete(9)
	p3, _ := r.ByCursor(p2.Next, 3)
	fmt.Println("  page 3:", ids(p3))
	_, err := r.ByCursor(p1.Next[:10]+"z"+p1.Next[11:], 3) // edit one character
	fmt.Println("  forged cursor:", err)

	fmt.Println("\nCost of a deep page (100,000 rows, limit 20)")
	r = seed(100_000)
	off := r.ByOffset(90_000, 20)
	cur, _ := r.ByCursor(r.encode(off.Posts[0]), 20)
	fmt.Printf("  offset scanned %d rows, cursor scanned %d (after a binary search)\n", off.Scanned, cur.Scanned)
}
