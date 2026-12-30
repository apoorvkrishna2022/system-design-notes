package main

import "iter"

// Cursor is an explicit (external) iterator, shaped like sql.Rows: call Next,
// read Txn, then check Err. It hides pages, cursors and fetching.
type Cursor struct {
	api    *API
	limit  int
	buf    []Txn
	cur    Txn
	last   int // cursor: ID of the last row fetched
	done   bool
	failed error
}

func NewCursor(api *API, limit int) *Cursor { return &Cursor{api: api, limit: limit} }

// Next fetches a page only when the buffer is empty (lazy).
func (c *Cursor) Next() bool {
	if len(c.buf) == 0 {
		if c.done || c.failed != nil {
			return false
		}
		page, more, err := c.api.ListAfter(c.last, c.limit)
		if err != nil {
			c.failed = err
			return false
		}
		c.buf, c.done = page, !more
		if len(page) == 0 {
			return false
		}
		c.last = page[len(page)-1].ID
	}
	c.cur, c.buf = c.buf[0], c.buf[1:]
	return true
}

func (c *Cursor) Txn() Txn   { return c.cur }
func (c *Cursor) Err() error { return c.failed }

// All is the modern Go form: a range-over-func iterator. Breaking out of the
// loop makes yield return false, so no further pages are requested.
func All(api *API, limit int) iter.Seq2[Txn, error] {
	return func(yield func(Txn, error) bool) {
		c := NewCursor(api, limit)
		for c.Next() {
			if !yield(c.Txn(), nil) {
				return
			}
		}
		if err := c.Err(); err != nil {
			yield(Txn{}, err)
		}
	}
}
