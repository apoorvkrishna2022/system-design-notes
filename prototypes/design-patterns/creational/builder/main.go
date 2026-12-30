// Command builder assembles a parameterised SQL query step by step and
// validates it once, at Build time.
package main

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Query is the finished, immutable-by-convention product.
type Query struct {
	SQL  string
	Args []any
}

type cond struct {
	col, op string
	val     any
}

// Builder has value receivers: every step returns a NEW builder, so a shared
// base query can be extended in several directions safely.
type Builder struct {
	table, order string
	cols         []string
	conds        []cond
	limit        int
}

func From(table string) Builder { return Builder{table: table} }

func (b Builder) Select(c ...string) Builder { b.cols = slices.Clone(c); return b }
func (b Builder) OrderBy(c string) Builder   { b.order = c; return b }
func (b Builder) Limit(n int) Builder        { b.limit = n; return b }
func (b Builder) Where(col, op string, v any) Builder {
	// Clip forces append to copy, otherwise two children could share memory.
	b.conds = append(slices.Clip(b.conds), cond{col, op, v})
	return b
}

var ErrInvalid = errors.New("invalid query")

// ident allows only plain identifiers: names cannot be sent as bind values.
func ident(s string) bool {
	for i, r := range s {
		if !(r == '_' || r >= 'a' && r <= 'z' || i > 0 && r >= '0' && r <= '9') {
			return false
		}
	}
	return s != ""
}

// Build checks every rule in one place and reports all problems together.
func (b Builder) Build() (Query, error) {
	var errs []error
	check := func(names ...string) {
		for _, n := range names {
			if !ident(n) {
				errs = append(errs, fmt.Errorf("%w: bad identifier %q", ErrInvalid, n))
			}
		}
	}
	check(b.table)
	check(b.cols...)
	if b.order != "" {
		check(b.order)
	}
	if b.limit < 1 || b.limit > 1000 {
		errs = append(errs, fmt.Errorf("%w: limit must be 1..1000, got %d", ErrInvalid, b.limit))
	}
	var q Query
	cols := "*"
	if len(b.cols) > 0 {
		cols = strings.Join(b.cols, ", ")
	}
	sql := "SELECT " + cols + " FROM " + b.table
	for i, c := range b.conds {
		check(c.col)
		if !slices.Contains([]string{"=", "<", ">", "<=", ">="}, c.op) {
			errs = append(errs, fmt.Errorf("%w: bad operator %q", ErrInvalid, c.op))
		}
		word := " WHERE "
		if i > 0 {
			word = " AND "
		}
		q.Args = append(q.Args, c.val)
		sql += word + c.col + " " + c.op + " $" + strconv.Itoa(len(q.Args))
	}
	if b.order != "" {
		sql += " ORDER BY " + b.order
	}
	q.SQL = sql + " LIMIT " + strconv.Itoa(b.limit)
	if err := errors.Join(errs...); err != nil {
		return Query{}, err
	}
	return q, nil
}

// searchWithout concatenates user input straight into the statement.
func searchWithout(tenant, status string) string {
	return "SELECT * FROM orders WHERE tenant = '" + tenant + "' AND status = '" + status + "'"
}

func main() {
	evil := "paid' OR '1'='1"
	fmt.Println("WITHOUT builder (string concatenation):")
	fmt.Println("  " + searchWithout("acme", evil))
	fmt.Println("  -> the OR clause escapes the tenant filter, and there is no LIMIT")

	fmt.Println("WITH builder:")
	base := From("orders").Select("id", "total").Where("tenant", "=", "acme").Limit(50)
	for _, b := range []Builder{
		base.Where("status", "=", evil),
		base.Where("total", ">", 1000).OrderBy("total"),
		base,
	} {
		q, err := b.Build()
		fmt.Printf("  %s\n    err=%v", q.SQL, err)
		for i, a := range q.Args {
			fmt.Printf("  $%d=%#v", i+1, a)
		}
		fmt.Println()
	}
	_, err := From("orders; DROP TABLE x").Where("a", "LIKE", 1).Build()
	fmt.Println("  rejected:\n   ", strings.ReplaceAll(err.Error(), "\n", "\n    "))
}
