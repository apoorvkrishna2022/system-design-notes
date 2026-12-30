package demo

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"prototypes/01-03-scaled-webapp/internal/balancer"
	"prototypes/01-03-scaled-webapp/internal/capacity"
	"prototypes/01-03-scaled-webapp/internal/domain"
	"prototypes/01-03-scaled-webapp/internal/edge"
	"prototypes/01-03-scaled-webapp/internal/hashring"
	"prototypes/01-03-scaled-webapp/internal/lru"
	"prototypes/01-03-scaled-webapp/internal/machine"
	"prototypes/01-03-scaled-webapp/internal/metrics"
	"prototypes/01-03-scaled-webapp/internal/queue"
	"prototypes/01-03-scaled-webapp/internal/repository"
	"prototypes/01-03-scaled-webapp/internal/service"
	"prototypes/01-03-scaled-webapp/internal/transport"
)

const (
	demoClients  = 48
	demoRequests = 600
)

type demo struct {
	w   io.Writer
	dir string
}

func (d *demo) say(f string, a ...any) { fmt.Fprintf(d.w, f+"\n", a...) }
func (d *demo) title(s string)         { d.say("\n=== %s ===", s) }

func (d *demo) cluster(name string, replicas int, lag time.Duration) (*repository.Cluster, error) {
	c, err := repository.NewCluster(d.dir, name, replicas, lag)
	if err != nil {
		return nil, err
	}
	c.Seed(SeedPosts())
	return c, nil
}

func (d *demo) measure(label string, o Options) *Stack {
	s := NewStack(o)
	d.say("  %-34s %s", label, s.mixedLoad(demoClients, demoRequests, 10))
	return s
}

// RunDemo walks the chapter 1 evolution, measuring every step.
func Run(w io.Writer) error {
	dir, err := os.MkdirTemp("", "perch-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	d := &demo{w: w, dir: dir}
	d.say("Perch, a microblog. %d concurrent users, %d requests per stage, 90%% reads.", demoClients, demoRequests)
	d.say("Simulated costs: web %v CPU, DB read %v, DB write %v, 4 cores per machine.", machine.WebCPU, machine.DBRead, machine.DBWrite)
	steps := []func() error{d.servers, d.statelessness, d.replicas, d.caching, d.cdn, d.queueing, d.sharding, d.failover, d.multiDC}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	d.title("Chapter 2: does the estimate fit?")
	capacity.PrintEstimate(w, capacity.TwitterExample())
	return nil
}

func (d *demo) servers() error {
	d.title("Stages 1-3: single server, separate DB, load balancer, scale up vs out")
	box := machine.New(4)
	db1, err := newDB(d.dir, "allinone", box)
	if err != nil {
		return err
	}
	defer db1.Close()
	d.measure("1. one box: web + DB", Options{Posts: db1, SharedBox: box, Stateless: true})
	db2, err := newDB(d.dir, "separate", machine.New(4))
	if err != nil {
		return err
	}
	defer db2.Close()
	d.measure("2. web server + DB server", Options{Posts: db2, Stateless: true})
	d.measure("3a. scale the wrong tier: LB + 3 web", Options{Posts: db2, Webs: 3, Stateless: true})
	d.say("  No gain: the DB is the bottleneck, so more web servers only queue on it.")
	big, err := newDB(d.dir, "bigbox", machine.New(12))
	if err != nil {
		return err
	}
	defer big.Close()
	d.measure("3b. vertical: 12-core DB + 3 web", Options{Posts: big, Webs: 3, Stateless: true})
	d.say("  Scale-up works until the largest machine you can buy, and it is still one machine.")
	return nil
}

func (d *demo) statelessness() error {
	d.title("Stage 4: a web server dies mid-traffic (stateful vs stateless)")
	db, err := newDB(d.dir, "sess", machine.New(4))
	if err != nil {
		return err
	}
	defer db.Close()
	for _, stateless := range []bool{false, true} {
		s := NewStack(Options{Posts: db, Webs: 3, Stateless: stateless})
		// Kill one of the three web servers while requests are in flight.
		timer := time.AfterFunc(100*time.Millisecond, s.Nodes[0].Kill)
		res := s.mixedLoad(24, 300, 10)
		timer.Stop()
		kind := "sessions in web memory"
		if stateless {
			kind = "sessions in shared store"
		}
		d.say("  %-34s %s", kind, res)
	}
	d.say("  Errors in the first row are 401s. Without sticky sessions, round-robin often picks a server\n  that never saw the login, and the dead server's sessions are gone for good.")
	return nil
}

func (d *demo) replicas() error {
	d.title("Stage 5: primary + read replicas, and replication lag")
	c, err := d.cluster("rep", 3, 40*time.Millisecond)
	if err != nil {
		return err
	}
	defer c.Close()
	d.measure("LB + 3 web + primary + 3 replicas", Options{Posts: c, Webs: 3, Stateless: true})
	lsn, err := c.Write(domain.Post{ID: service.NewID(), User: "lagtest", Text: "my new post"})
	if err != nil {
		return err
	}
	d.say("  write then read at once, any replica : %d posts  <- the user's own post is missing", len(c.Read("lagtest", 10, 0)))
	d.say("  same, requiring LSN >= %-5d         : %d post   <- read-your-own-writes", lsn, len(c.Read("lagtest", 10, lsn)))
	return nil
}

func (d *demo) caching() error {
	d.title("Stage 6: cache tier (cache-aside, LRU + TTL)")
	c, err := d.cluster("cache", 3, 40*time.Millisecond)
	if err != nil {
		return err
	}
	defer c.Close()
	cache := lru.New[[]domain.Post](100, time.Minute)
	before := c.ReadCount()
	s := d.measure("+ cache (100 entries, TTL 1m)", Options{Posts: c, Webs: 3, Stateless: true, Cache: cache})
	st := cache.Stats()
	d.say("  hit rate %.0f%%, DB reads %d for %d timeline requests, %d evictions",
		100*float64(st.Hits)/float64(st.Hits+st.Misses), c.ReadCount()-before, demoRequests*9/10, st.Evictions)
	d.say("  Throughput does not rise over stage 5: the web tier was already the limit (3 servers x\n  4 cores / %v = %.0f req/s). The gain is fewer DB reads, so fewer replicas are needed.",
		machine.WebCPU, 3*4/machine.WebCPU.Seconds())

	// The classic bug: a lagging replica refills the cache right after a write.
	for _, bad := range []bool{true, false} {
		user := fmt.Sprintf("stale-%v", bad)
		for _, n := range s.Nodes {
			n.App.FillFromReplica = bad
		}
		tok := s.Tokens[0]
		s.sessions[0].Put(tok, user)
		s.Do(transport.Request{Op: "post", Token: tok, Text: "breaking news"})
		s.Do(transport.Request{Op: "timeline", Token: tok, ForUser: user}) // fills cache
		time.Sleep(100 * time.Millisecond)                                 // replicas catch up
		res, _ := s.Do(transport.Request{Op: "timeline", Token: tok, ForUser: user})
		d.say("  cache filled from replica=%-5v -> 100ms later the timeline has %d post(s)", bad, len(res.Posts))
	}

	// Thundering herd on a cold hot key.
	db := c.Primary()
	herd := func(load func()) int {
		start := db.ReadCount()
		var wg sync.WaitGroup
		for i := 0; i < 50; i++ {
			wg.Add(1)
			go func() { defer wg.Done(); load() }()
		}
		wg.Wait()
		return db.ReadCount() - start
	}
	naive := herd(func() {
		if _, ok := cache.Get("celebrity"); !ok {
			cache.Set("celebrity", db.Read("celebrity", 10, 0))
		}
	})
	cache.Delete("celebrity")
	merged := herd(func() { cache.GetOrLoad("celebrity", func() []domain.Post { return db.Read("celebrity", 10, 0) }) })
	d.say("  50 users hit a cold key: %d DB reads naive, %d with request coalescing", naive, merged)
	return nil
}

func (d *demo) cdn() error {
	d.title("Stage 7: CDN for static files")
	version := "v1"
	cdn := edge.NewCDN(time.Minute, func(p string) string { return "body{} /* " + version + " */" })
	for i := 0; i < 1000; i++ {
		cdn.Get("/app.v1.css")
	}
	d.say("  1000 downloads of app.v1.css: origin served %d", cdn.OriginHits)
	version = "v2"
	d.say("  after a deploy the edge still returns: %q (stale until TTL)", cdn.Get("/app.v1.css"))
	d.say("  new file name app.v2.css returns     : %q (versioning invalidates)", cdn.Get("/app.v2.css"))
	return nil
}

func (d *demo) queueing() error {
	d.title("Stage 8: message queue for slow work (thumbnails)")
	db, err := newDB(d.dir, "queue", machine.New(4))
	if err != nil {
		return err
	}
	defer db.Close()
	q := queue.New(50*time.Millisecond, 3)
	for _, queue := range []*queue.Queue{nil, q} {
		s := NewStack(Options{Posts: db, Webs: 2, Stateless: true, Queue: queue})
		res := metrics.RunLoad(24, 100, func(i int) bool {
			return s.ok(transport.Request{Op: "post", Token: s.Tokens[i], Text: "photo", Media: true})
		})
		label := "thumbnail inside the request"
		if queue != nil {
			label = "thumbnail queued for workers"
		}
		d.say("  %-34s %s", label, res)
	}
	q.Publish("corrupt-image") // a "poison message" that always fails
	pending, _ := q.Depth()
	d.say("  backlog before workers start: %d (the queue absorbs the spike)", pending)

	var mu sync.Mutex
	done := map[string]bool{}
	crashed, redelivered := false, 0
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			q.Worker(stop, func(m queue.Message) bool {
				mu.Lock()
				defer mu.Unlock()
				if m.Body == "corrupt-image" {
					return false
				}
				if !crashed {
					crashed = true
					return false // died before ack
				}
				if m.Attempts > 1 {
					redelivered++
				}
				done[m.Body] = true // keyed by post ID: redoing it is harmless
				return true
			})
		}()
	}
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if p, _ := q.Depth(); p == 0 {
			break
		}
	}
	close(stop)
	wg.Wait()
	pending, dead := q.Depth()
	d.say("  8 workers: %d thumbnails done, %d redelivered after a crash, %d pending, %d in dead-letter queue",
		len(done), redelivered, pending, dead)
	return nil
}

func (d *demo) sharding() error {
	d.title("Stage 9: sharding the database (write-heavy load)")
	for _, n := range []int{1, 4} {
		ring := hashring.New(n, 100)
		sh := &repository.Sharded{Part: ring}
		for i := 0; i < n; i++ {
			db, err := repository.NewDB("shard", machine.New(4), filepath.Join(d.dir, fmt.Sprintf("shard%d-of-%d.wal", i, n)))
			if err != nil {
				return err
			}
			defer db.Close()
			sh.Shards = append(sh.Shards, db)
		}
		s := NewStack(Options{Posts: sh, Webs: 6, Stateless: true})
		res := metrics.RunLoad(96, 800, func(i int) bool {
			return s.ok(transport.Request{Op: "post", Token: s.Tokens[i%userCount], Text: "x"})
		})
		d.say("  %d shard(s), 100%% writes              %s", n, res)
		if n == 4 {
			hot := popularity(2000)
			load := make([]int, n)
			for _, u := range hot {
				load[ring.Shard(userName(u))]++
			}
			d.say("  celebrity problem: 2000 skewed reads land on shards as %v", load)
		}
	}
	d.say("  adding a 5th shard moves %.0f%% of users with hash%%N, %.0f%% with consistent hashing",
		100*hashring.MovedFraction(hashring.Mod{N: 4}, hashring.Mod{N: 5}, 10000),
		100*hashring.MovedFraction(hashring.New(4, 100), hashring.New(5, 100), 10000))
	return nil
}

func (d *demo) failover() error {
	d.title("Stage 10: the primary dies (async replication loses writes)")
	c, err := d.cluster("fail", 2, 30*time.Millisecond)
	if err != nil {
		return err
	}
	defer c.Close()
	old := c.Primary()
	for i := 0; i < 5; i++ { // acknowledged, but not yet replicated
		if _, err := c.Write(domain.Post{ID: service.NewID(), User: "bob", Text: fmt.Sprintf("payment note %d", i)}); err != nil {
			return err
		}
	}
	name, lost, err := c.Failover()
	if err != nil {
		return err
	}
	d.say("  promoted %s; bob wrote 5 posts, new primary has %d (%d acknowledged writes missing)",
		name, len(c.Primary().Read("bob", 10, 0)), lost)
	n, err := c.Recover(filepath.Join(d.dir, old.Name+".wal"))
	if err != nil {
		return err
	}
	d.say("  replayed the dead primary's log: recovered %d, bob now has %d", n, len(c.Primary().Read("bob", 10, 0)))
	return nil
}

func (d *demo) multiDC() error {
	d.title("Stage 11: two data centers, GeoDNS failover")
	// eu-west holds a replica of the us-east primary: 80ms behind.
	c, err := d.cluster("dc", 1, 80*time.Millisecond)
	if err != nil {
		return err
	}
	defer c.Close()
	shared := &repository.Sessions{} // assume sessions are replicated to both regions
	mk := func(name string) *edge.DataCenter[*Stack] {
		node := &transport.Node{Name: name + "-web", CPU: machine.New(4),
			App: &service.Microblog{Posts: c, Sessions: shared}}
		return &edge.DataCenter[*Stack]{Name: name, Stack: &Stack{LB: balancer.New(node)}}
	}
	dns := edge.NewGeoDNS(100*time.Millisecond, map[string][]string{
		"us": {"us-east", "eu-west"}, "eu": {"eu-west", "us-east"}}, mk("us-east"), mk("eu-west"))
	shared.Put("t", "carol")
	send := func(region string) string {
		dc, ok := dns.Resolve(region)
		if !ok {
			return "ERROR"
		}
		if !dc.Stack.ok(transport.Request{Op: "timeline", Token: "t", ForUser: userName(1)}) {
			return "ERROR"
		}
		return dc.Name
	}
	d.say("  us user -> %s, eu user -> %s", send("us"), send("eu"))
	if _, err := c.Write(domain.Post{ID: service.NewID(), User: "carol", Text: "last words"}); err != nil {
		return err
	}
	dns.SetDown("us-east", true)
	d.say("  us-east loses power. us user (cached DNS answer) -> %s", send("us"))
	name, lost, err := c.Failover()
	if err != nil {
		return err
	}
	time.Sleep(120 * time.Millisecond)
	d.say("  after the DNS TTL, us user -> %s; database promoted to %s (%d writes lost)", send("us"), name, lost)
	return nil
}
