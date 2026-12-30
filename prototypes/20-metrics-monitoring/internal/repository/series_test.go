package repository

import (
	"errors"
	"math"
	"os"
	"strconv"
	"testing"

	"prototypes/20-metrics-monitoring/internal/domain"
)

var (
	_ SeriesRepository = (*NaiveStore)(nil)
	_ SeriesRepository = (*CompressedStore)(nil)
	_ SeriesRepository = (*DurableStore)(nil)
	_ OutboxRepository = FileOutbox{}
	_ TargetRepository = (*MemoryTargets)(nil)
)

func name(m string) domain.Matcher { return domain.Matcher{Name: domain.NameLabel, Value: m} }

func TestStoresAgree(t *testing.T) {
	naive, compressed := &NaiveStore{}, NewCompressedStore(1000)
	for i := range 2000 {
		l := domain.Labels{domain.NameLabel: "m", "a": strconv.Itoa(i % 4), "b": strconv.Itoa(i % 3)}
		s := domain.Sample{T: int64(i), V: float64(i)}
		naive.Append(l, s)
		compressed.Append(l, s)
	}
	ms := []domain.Matcher{name("m"), {Name: "a", Value: "1"}, {Name: "b", Value: "2", Negate: true}}
	total := func(r SeriesRepository) (sum float64, series int) {
		data, err := r.Select(ms, 100, 1500)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range data {
			for _, p := range d.Points {
				sum += p.Sum
			}
		}
		return sum, len(data)
	}
	s1, n1 := total(naive)
	s2, n2 := total(compressed)
	if s1 != s2 || n1 != n2 || s1 == 0 {
		t.Fatal(s1, s2, n1, n2)
	}
	if a, b := naive.Stats().RawBytes, compressed.Stats().RawBytes; b*5 > a {
		t.Fatalf("compression too weak: %d vs %d", b, a)
	}
}

func TestDownsampleKeepsAggregates(t *testing.T) {
	db := NewCompressedStore(10)
	var sum, peak float64
	const n = 40 * 24 * 120
	for i := range n {
		v := float64(i % 977)
		sum, peak = sum+v, max(peak, v)
		db.Append(domain.Labels{domain.NameLabel: "g"}, domain.Sample{T: int64(i+1) * 30 * domain.Second, V: v})
	}
	now := int64(n) * 30 * domain.Second
	before := db.Stats().Raw
	if err := db.Compact(now); err != nil {
		t.Fatal(err)
	}
	st := db.Stats()
	if st.Raw >= before/4 || st.Minutes == 0 || st.Hours == 0 {
		t.Fatalf("not downsampled: %+v", st)
	}
	data, _ := db.Select([]domain.Matcher{name("g")}, -domain.Day, now)
	total := data[0].Points[0]
	for _, p := range data[0].Points[1:] {
		total.Merge(p)
	}
	if total.Count != n || math.Abs(total.Sum-sum) > 1e-6 || total.Max != peak {
		t.Fatalf("aggregates changed: %+v", total)
	}
}

func TestCardinalityLimitAndOrdering(t *testing.T) {
	db := NewCompressedStore(2)
	add := func(u string, ts int64) error {
		return db.Append(domain.Labels{domain.NameLabel: "m", "u": u}, domain.Sample{T: ts})
	}
	add("1", 5)
	add("2", 5)
	if err := add("3", 5); !errors.Is(err, domain.ErrCardinality) {
		t.Fatal(err)
	}
	if err := add("1", 5); !errors.Is(err, domain.ErrOld) {
		t.Fatal(err)
	}
}

func TestWALRecovery(t *testing.T) {
	dir := t.TempDir()
	open := func() *DurableStore {
		db, err := OpenDurableStore(dir, 100)
		if err != nil {
			t.Fatal(err)
		}
		return db
	}
	db := open()
	for i := range 500 {
		if err := db.Append(domain.Labels{domain.NameLabel: "m", "h": strconv.Itoa(i % 3)}, domain.Sample{T: int64(i)}); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()
	b, _ := os.ReadFile(WALPath(dir))
	os.WriteFile(WALPath(dir), b[:len(b)-3], 0o644) // torn write
	db = open()
	if s := db.Stats(); s.Raw != 499 || s.Series != 3 {
		t.Fatalf("%+v", s)
	}
	db.Append(domain.Labels{domain.NameLabel: "m", "h": "0"}, domain.Sample{T: 1000})
	db.Close()
	db = open()
	defer db.Close()
	if s := db.Stats(); s.Raw != 500 {
		t.Fatalf("append after recovery lost: %+v", s)
	}
}
