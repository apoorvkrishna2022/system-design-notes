package demo

import (
	"fmt"
	"math/rand"
	"path/filepath"
	"strconv"

	"prototypes/01-03-scaled-webapp/internal/balancer"
	"prototypes/01-03-scaled-webapp/internal/domain"
	"prototypes/01-03-scaled-webapp/internal/lru"
	"prototypes/01-03-scaled-webapp/internal/machine"
	"prototypes/01-03-scaled-webapp/internal/metrics"
	"prototypes/01-03-scaled-webapp/internal/queue"
	"prototypes/01-03-scaled-webapp/internal/repository"
	"prototypes/01-03-scaled-webapp/internal/service"
	"prototypes/01-03-scaled-webapp/internal/transport"
)

const userCount = 200

// Stack is one assembled deployment: load balancer, web tier and repositories.
type Stack struct {
	LB       *balancer.LB[*transport.Node]
	Nodes    []*transport.Node
	sessions []repository.SessionRepository // one per node if stateful
	Tokens   []string                       // token of user i
}

// Options selects what a deployment consists of.
type Options struct {
	Webs      int
	Cores     int
	Stateless bool
	Posts     repository.PostRepository
	Cache     *lru.Cache[[]domain.Post]
	Queue     *queue.Queue
	SharedBox *machine.Machine // web and DB on one machine
}

func userName(i int) string { return "user-" + strconv.Itoa(i) }

// NewStack wires the web tier and logs every user in.
func NewStack(o Options) *Stack {
	s := &Stack{}
	shared := &repository.Sessions{} // stands for Redis
	for i := 0; i < max(o.Webs, 1); i++ {
		m := o.SharedBox
		if m == nil {
			m = machine.New(max(o.Cores, 4))
		}
		sess := shared
		if !o.Stateless {
			sess = &repository.Sessions{}
		}
		app := &service.Microblog{Posts: o.Posts, Sessions: sess,
			Thumbnail: func() { m.Run(machine.Thumbnail) }}
		// Assigning a nil pointer to an interface would not be a nil
		// interface, so set the optional parts only when present.
		if o.Cache != nil {
			app.Cache = o.Cache
		}
		if o.Queue != nil {
			app.Jobs = o.Queue
		}
		s.Nodes = append(s.Nodes, &transport.Node{Name: fmt.Sprintf("web%d", i+1), CPU: m, App: app})
		s.sessions = append(s.sessions, sess)
	}
	s.LB = balancer.New(s.Nodes...)
	// Log in: a stateful server only remembers the users it saw itself.
	for i := 0; i < userCount; i++ {
		t := service.NewID()
		s.sessions[i%len(s.sessions)].Put(t, userName(i))
		s.Tokens = append(s.Tokens, t)
	}
	return s
}

// Do sends a request through the load balancer.
func (s *Stack) Do(r transport.Request) (res transport.Response, err error) {
	err = s.LB.Do(func(n *transport.Node) (err error) { res, err = n.Serve(r); return err })
	return res, err
}

func (s *Stack) ok(r transport.Request) bool {
	res, err := s.Do(r)
	return err == nil && res.Status == 200
}

// SeedPosts is the initial data set: two posts per user.
func SeedPosts() []domain.Post {
	var posts []domain.Post
	for i := 0; i < userCount*2; i++ {
		u := userName(i % userCount)
		posts = append(posts, domain.Post{ID: fmt.Sprintf("seed-%d", i), User: u, Text: "hello from " + u})
	}
	return posts
}

// newDB makes a lone seeded database on machine m.
func newDB(dir, name string, m *machine.Machine) (*repository.DB, error) {
	db, err := repository.NewDB(name, m, filepath.Join(dir, name+".wal"))
	if err != nil {
		return nil, err
	}
	db.Seed(SeedPosts())
	return db, nil
}

// popularity returns n user indexes with a Zipf skew: a few profiles get most
// of the traffic, which is what makes caching work and sharding hurt.
func popularity(n int) []int {
	z := rand.NewZipf(rand.New(rand.NewSource(1)), 1.2, 4, userCount-1)
	out := make([]int, n)
	for i := range out {
		out[i] = int(z.Uint64())
	}
	return out
}

// mixedLoad sends every writeEvery-th request as a post and the rest as
// timeline reads.
func (s *Stack) mixedLoad(clients, total, writeEvery int) metrics.LoadResult {
	hot := popularity(total)
	return metrics.RunLoad(clients, total, func(i int) bool {
		r := transport.Request{Op: "timeline", Token: s.Tokens[i%userCount], ForUser: userName(hot[i])}
		if i%writeEvery == 0 {
			r.Op, r.Text = "post", "post "+strconv.Itoa(i)
		}
		return s.ok(r)
	})
}
