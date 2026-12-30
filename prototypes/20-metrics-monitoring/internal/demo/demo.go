// Package demo tells the story of chapter 20 with a running system.
package demo

import (
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"time"

	"prototypes/20-metrics-monitoring/internal/channel"
	"prototypes/20-metrics-monitoring/internal/domain"
	"prototypes/20-metrics-monitoring/internal/exposition"
	"prototypes/20-metrics-monitoring/internal/gorilla"
	"prototypes/20-metrics-monitoring/internal/hashring"
	"prototypes/20-metrics-monitoring/internal/queue"
	"prototypes/20-metrics-monitoring/internal/repository"
	"prototypes/20-metrics-monitoring/internal/service"
	"prototypes/20-metrics-monitoring/internal/transport"
)

var start = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC).UnixMilli()

type out struct{ w io.Writer }

func (o out) say(format string, args ...any) { fmt.Fprintf(o.w, "  "+format+"\n", args...) }
func (o out) title(s string)                 { fmt.Fprintf(o.w, "\n=== %s ===\n", s) }

func clock(t int64) string { return time.UnixMilli(t).UTC().Format("15:04:05") }

func sample(t int64, v float64) domain.Sample { return domain.Sample{T: t, V: v} }

func labels(name string, kv ...string) domain.Labels {
	l := domain.Labels{domain.NameLabel: name}
	for i := 0; i+1 < len(kv); i += 2 {
		l[kv[i]] = kv[i+1]
	}
	return l
}

// Run plays every scenario, using dir for files.
func Run(w io.Writer, dir string) error {
	o := out{w}
	for _, step := range []func(out, string) error{compression, collection, pipeline, downsample, query, alerting} {
		if err := step(o, dir); err != nil {
			return err
		}
	}
	return nil
}

func compression(o out, _ string) error {
	o.title("1. Time-series compression (delta-of-delta + XOR)")
	rng := rand.New(rand.NewPCG(1, 2))
	counter := 0.0
	for _, c := range []struct {
		name   string
		jitter int64
		value  func(i int) float64
	}{
		{"constant (up=1)", 0, func(int) float64 { return 1 }},
		{"request counter", 0, func(int) float64 { counter += float64(rng.IntN(20)); return counter }},
		{"integer gauge", 0, func(int) float64 { return float64(40 + rng.IntN(5)) }},
		{"noisy float + jitter", 50, func(i int) float64 { return 50 + 10*math.Sin(float64(i)/100) + rng.Float64() }},
	} {
		ch := &gorilla.Chunk{}
		const n = 8640 // one day at 10s
		for i := range n {
			t := start + int64(i)*10*domain.Second
			if c.jitter > 0 {
				t += rng.Int64N(c.jitter)
			}
			ch.Append(t, c.value(i))
		}
		per := float64(ch.Bytes()) / n
		o.say("%-22s %5.2f bytes/sample (uncompressed 16) = %4.1fx smaller", c.name, per, 16/per)
	}
	o.say("Regular timestamps and slowly changing values compress; random low bits do not.")

	// The same data in two SeriesRepository implementations.
	naive, compressed := &repository.NaiveStore{}, repository.NewCompressedStore(1000)
	for i := range 2000 {
		for h := range 50 {
			l := labels("cpu_load", "instance", "web-"+strconv.Itoa(h), "region", "us", "env", "prod")
			for _, r := range []repository.SeriesRepository{naive, compressed} {
				if err := r.Append(l, sample(start+int64(i)*10*domain.Second, 40+float64(i%3))); err != nil {
					return err
				}
			}
		}
	}
	match := []domain.Matcher{{Name: domain.NameLabel, Value: "cpu_load"}, {Name: "instance", Value: "web-7"}}
	for _, r := range []struct {
		name string
		repo repository.SeriesRepository
	}{{"NaiveStore (rows)", naive}, {"CompressedStore", compressed}} {
		began := time.Now()
		data, err := r.repo.Select(match, 0, math.MaxInt64)
		if err != nil || len(data) != 1 {
			return errors.Join(err, errors.New("expected one series"))
		}
		took := time.Since(began)
		st := r.repo.Stats()
		o.say("%-18s %d samples in %7d KiB; fetching one of 50 series took %v", r.name, st.Raw, st.RawBytes/1024, took.Round(10*time.Microsecond))
	}
	return nil
}

// fleet is a set of fake application servers, each with a real /metrics page.
type fleet struct {
	targets repository.MemoryTargets
	servers map[string]*http.Server
}

func startFleet(n int) (*fleet, error) {
	f := &fleet{servers: map[string]*http.Server{}}
	for i := range n {
		name := "web-" + strconv.Itoa(i+1)
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			f.close()
			return nil, err
		}
		load := 0.30 + 0.02*float64(i)
		srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, "# TYPE cpu_load gauge\n", exposition.Format(map[string]float64{"cpu_load": load}))
		})}
		go srv.Serve(ln)
		f.servers[name] = srv
		f.targets.Register(domain.Target{Instance: name, URL: "http://" + ln.Addr().String() + "/metrics",
			Labels: domain.Labels{"job": "web", "region": []string{"us", "eu"}[i%2]}})
	}
	return f, nil
}

func (f *fleet) close() {
	for _, s := range f.servers {
		s.Close()
	}
}

func ingest(q *queue.Queue, repo repository.SeriesRepository) (int, error) {
	return q.Drain(func(s domain.LabeledSample) error { return repo.Append(s.Labels, s.Sample) })
}

func collection(o out, _ string) error {
	o.title("2. Collection: pull with a hash ring, push over UDP")
	f, err := startFleet(8)
	if err != nil {
		return err
	}
	defer f.close()
	repo := repository.NewCompressedStore(1000)
	q := queue.New(4)
	collectors := []string{"collector-a", "collector-b", "collector-c"}
	ring := hashring.New(collectors, 100)
	scraper := service.Scraper{Fetcher: transport.NewHTTPFetcher(), Queue: q}
	scrapeAll := func(at int64) map[string]int {
		per := map[string]int{}
		for _, t := range f.targets.List() {
			per[ring.Owner(t.Instance)]++
			scraper.Scrape(t, at) // a failure is recorded as up=0
		}
		return per
	}
	o.say("8 targets split across collectors: %v", scrapeAll(start))
	f.servers["web-3"].Close()
	scrapeAll(start + 10*domain.Second)
	if _, err := ingest(q, repo); err != nil {
		return err
	}
	down, err := service.NewQueryService(repo, 0).Instant(`up < 1`, start+10*domain.Second)
	if err != nil {
		return err
	}
	for _, v := range down {
		o.say("web-3 stops answering: the pull itself notices, up%s = %v", v.Labels, v.V)
	}

	after := hashring.New(collectors[:2], 100)
	movedRing, movedMod, owned := 0, 0, 0
	for i := range 1000 {
		key := "host-" + strconv.Itoa(i)
		if ring.Owner(key) == "collector-c" {
			owned++
		}
		if ring.Owner(key) != after.Owner(key) {
			movedRing++
		}
		if hashring.Hash(key)%3 != hashring.Hash(key)%2 {
			movedMod++
		}
	}
	o.say("collector-c dies (it owned %d of 1000 hosts): ring moves %d, hash%%N would move %d", owned, movedRing, movedMod)

	receiver := &service.PushReceiver{Token: "s3cret", Queue: q, Now: func() int64 { return start }}
	conn, err := transport.ListenUDP("127.0.0.1:0", receiver.Handle)
	if err != nil {
		return err
	}
	defer conn.Close()
	send := transport.SendUDP(conn.LocalAddr().String())
	agent := &service.Agent{Token: "s3cret", Send: send}
	for i := range 5000 {
		status := "ok"
		if i%100 == 0 {
			status = "error"
		}
		agent.Inc(`jobs_processed{job="nightly",status="` + status + `"}`)
	}
	lines, err := agent.Flush()
	if err != nil {
		return err
	}
	intruder := &service.Agent{Token: "guess", Send: send}
	intruder.Inc("cpu_load")
	if _, err := intruder.Flush(); err != nil {
		return err
	}
	for range 200 { // UDP is asynchronous
		if ok, bad := receiver.Counts(); ok >= lines && bad >= 1 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	ok, bad := receiver.Counts()
	o.say("short-lived batch job PUSHES: 5000 events pre-aggregated into %d lines; accepted=%d, bad token rejected=%d", lines, ok, bad)
	return nil
}

// flaky wraps a repository to simulate an outage: the decorator only needs the
// interface.
type flaky struct {
	repository.SeriesRepository
	down atomic.Bool
}

func (f *flaky) Append(l domain.Labels, s domain.Sample) error {
	if f.down.Load() {
		return domain.ErrDown
	}
	return f.SeriesRepository.Append(l, s)
}

func pipeline(o out, dir string) error {
	o.title("3. Surviving a database outage and a crash")
	dbDir := filepath.Join(dir, "tsdb")
	if err := os.MkdirAll(dbDir, 0o755); err != nil {
		return err
	}
	store, err := repository.OpenDurableStore(dbDir, 1000)
	if err != nil {
		return err
	}
	db := &flaky{SeriesRepository: store}
	q := queue.New(4)
	lost := 0
	db.down.Store(true)
	for i := range 60 {
		s := domain.LabeledSample{Labels: labels("requests_total", "host", "web-1"), Sample: sample(start+int64(i)*domain.Second, float64(i))}
		if db.Append(s.Labels, s.Sample) != nil {
			lost++
		}
		q.Publish(s)
	}
	_, err = ingest(q, db)
	o.say("DB down: writing directly lost %d/60 samples; through the queue lag=%d (%v)", lost, q.Lag(), err)
	db.down.Store(false)
	n, err := ingest(q, db)
	if err != nil {
		return err
	}
	o.say("DB back: consumer caught up, wrote %d, lag=%d", n, q.Lag())

	store.Close() // crash: memory is gone, only the WAL file remains
	f, err := os.OpenFile(repository.WALPath(dbDir), os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	f.Write([]byte{0, 0, 0, 21, 1, 2, 3}) // half a record
	f.Close()
	store, err = repository.OpenDurableStore(dbDir, 1000)
	if err != nil {
		return err
	}
	defer store.Close()
	o.say("after crash, WAL replay restored %d samples (the torn record was cut off)", store.Stats().Raw)
	return nil
}

func downsample(o out, _ string) error {
	o.title("4. Downsampling and retention")
	db := repository.NewCompressedStore(10)
	queries := service.NewQueryService(db, 0)
	now := start + 40*domain.Day
	for t := start; t < now; t += 30 * domain.Second {
		v := 0.2
		if (t/domain.Hour)%24 == 3 {
			v = 0.9
		}
		if err := db.Append(labels("cpu_load", "host", "web-1"), sample(t, v)); err != nil {
			return err
		}
	}
	show := func(label string) error {
		s := db.Stats()
		v, err := queries.Instant(`avg_over_time(cpu_load[961h])`, now)
		if err != nil || len(v) == 0 {
			return errors.Join(err, errors.New("no data"))
		}
		o.say("%-7s raw=%-6d 1m=%-6d 1h=%-4d rows   40-day average=%.5f", label, s.Raw, s.Minutes, s.Hours, v[0].V)
		return nil
	}
	if err := show("before"); err != nil {
		return err
	}
	if err := db.Compact(now); err != nil {
		return err
	}
	if err := show("after"); err != nil {
		return err
	}
	o.say("Rollups keep sum and count, so the average is unchanged; spikes survive as max.")
	a, b := domain.Point{Count: 1, Sum: 100}, domain.Point{Count: 9, Sum: 90}
	o.say("Had we stored averages only: avg(100, 10) = %v, true average of the 10 samples = %v",
		(a.Sum/1+b.Sum/9)/2, (a.Sum+b.Sum)/10)
	if err := db.Compact(now + 400*domain.Day); err != nil {
		return err
	}
	s := db.Stats()
	o.say("a year later: 1m=%d 1h=%d (expired); only the never-sealed head chunk of %d raw rows is left", s.Minutes, s.Hours, s.Raw)
	return nil
}

func query(o out, _ string) error {
	o.title("5. Labels, queries, caching and cardinality")
	db := repository.NewCompressedStore(100)
	for i := range 40 {
		t := start + int64(i)*15*domain.Second
		for h := range 6 {
			l := labels("http_requests_total", "instance", fmt.Sprintf("web-%d", h), "region", []string{"us", "eu"}[h%2])
			if err := db.Append(l, sample(t, float64(i*15*(h+1)*10))); err != nil {
				return err
			}
		}
	}
	end := start + 39*15*domain.Second
	expr := `sum by (region) (rate(http_requests_total[5m]))`
	queries := service.NewQueryService(db, 15*domain.Second)
	var vals []domain.Value
	var took [2]time.Duration
	for i := range took {
		began := time.Now()
		v, _, err := queries.Cached(expr, end)
		if err != nil {
			return err
		}
		vals, took[i] = v, time.Since(began)
	}
	o.say("%s", expr)
	for _, v := range vals {
		o.say("    region=%s  %.0f req/s", v.Labels["region"], v.V)
	}
	hits, misses := queries.CacheCounts()
	o.say("query took %v, repeat from cache %v (hits=%d misses=%d)", took[0].Round(time.Microsecond), took[1].Round(100*time.Nanosecond), hits, misses)

	var last error
	for i := range 1000 {
		if err := db.Append(labels("logins_total", "user_id", strconv.Itoa(i)), sample(end, 1)); err != nil {
			last = err
		}
	}
	o.say("a developer adds a user_id label: %d series rejected by the limit (%v)", db.Stats().Rejected, last)
	return nil
}

func alerting(o out, dir string) error {
	o.title("6. Alerting: pending -> firing, dedup, grouping, retry, silence")
	db := repository.NewCompressedStore(100)
	queries := service.NewQueryService(db, 0)
	rules := []domain.Rule{{Name: "HighCPU", Expr: `cpu_load > 0.8`, For: domain.Minute, Severity: "page"}}
	// Two identical rule servers, for high availability.
	var evals []*service.Evaluator
	for range 2 {
		e, err := service.NewEvaluator(queries, rules)
		if err != nil {
			return err
		}
		evals = append(evals, e)
	}
	pager := &channel.Fake{ID: "pager", Fail: 2}
	m, err := service.NewManager(repository.FileOutbox{Path: filepath.Join(dir, "outbox.json")}, pager)
	if err != nil {
		return err
	}
	m.Routes["page"] = "pager"

	received, shown := 0, 0
	last := domain.State("inactive")
	for step := range 40 {
		t := start + int64(step)*15*domain.Second
		for h := 1; h <= 3; h++ {
			v := 0.3
			switch {
			case h == 1 && step == 2: // one-sample blip
				v = 0.99
			case step >= 6 && step < 24: // shared incident
				v = 0.95
			}
			if err := db.Append(labels("cpu_load", "instance", fmt.Sprintf("web-%d", h)), sample(t, v)); err != nil {
				return err
			}
		}
		for i, e := range evals {
			alerts, err := e.Eval(t)
			if err != nil {
				return err
			}
			received += len(alerts)
			m.Receive(alerts, t)
			if i == 0 {
				state := domain.State("inactive")
				for _, a := range e.States() {
					if a.Labels["instance"] == "web-1" {
						state = a.State
					}
				}
				if state != last {
					o.say("t=%s web-1 is %s", clock(t), state)
					last = state
				}
			}
		}
		if err := m.Flush(t); err != nil {
			return err
		}
		if err := m.Deliver(t); err != nil {
			o.say("t=%s delivery failed, will retry: %v", clock(t), err)
		}
		for _, n := range pager.Sent()[shown:] {
			o.say("t=%s PAGER got %s (attempt %d)", clock(t), n.Text, n.Attempts)
			shown++
		}
	}
	o.say("%d alert messages from 2 rule servers became %d notifications", received, shown)

	m.Silence(domain.Silence{Matchers: []domain.Matcher{{Name: "alertname", Value: "HighCPU"}}, Until: start + domain.Day})
	t := start + domain.Hour
	m.Receive([]domain.Alert{{Labels: domain.Labels{"alertname": "HighCPU", "severity": "page", "instance": "web-9"}, State: domain.Firing}}, t)
	if err := errors.Join(m.Flush(t+domain.Minute), m.Deliver(t+domain.Minute)); err != nil {
		return err
	}
	o.say("during a maintenance silence a firing alert sends %d notifications", len(pager.Sent())-shown)
	return nil
}
