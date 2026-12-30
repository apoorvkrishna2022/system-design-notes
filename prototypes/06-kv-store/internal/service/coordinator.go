package service

import (
	"cmp"
	"fmt"
	"slices"

	"prototypes/06-kv-store/internal/domain"
)

// The coordinator is whichever node handles a client request. It sends the
// operation to the key's replicas and waits for W (write) or R (read) answers.

// timeoutMs is what waiting on a dead, not yet suspected, node costs.
const timeoutMs = 500

// reply is one replica's answer.
type reply struct {
	node, hintFor string // hintFor: node stood in for this one
	ms            int
}

// pickCoordinator forwards the request to the first home replica the entry node
// can reach (with sloppy quorum: the first reachable node on the walk). An empty
// via means "any node that is up".
func (c *Cluster) pickCoordinator(via, key string) (*node, error) {
	if via == "" {
		for _, id := range c.ids {
			if c.nodes[id].repo != nil {
				via = id
				break
			}
		}
	}
	if _, err := c.node(via); err != nil {
		return nil, err
	}
	home, fallback := c.ring.Preference(key, c.quorum.N)
	if c.quorum.Sloppy {
		home = append(home, fallback...)
	}
	for _, id := range home {
		if c.net.Reachable(via, id) {
			return c.nodes[id], nil
		}
	}
	return nil, fmt.Errorf("%w: no node for this key is reachable from %s", domain.ErrQuorum, via)
}

// targets works out which nodes will answer for key, and how long each takes.
func (c *Cluster) targets(co *node, key string) []reply {
	home, fallback := c.ring.Preference(key, c.quorum.N)
	var out []reply
	for _, id := range home {
		penalty := 0
		if id != co.id && c.suspects(co, id) {
			// Gossip says it is dead: do not even try.
		} else if c.net.Reachable(co.id, id) {
			out = append(out, reply{node: id, ms: c.net.Latency(id)})
			continue
		} else {
			penalty = timeoutMs
		}
		if !c.quorum.Sloppy {
			continue
		}
		// Sloppy quorum: the next healthy node on the ring stands in.
		for len(fallback) > 0 {
			f := fallback[0]
			fallback = fallback[1:]
			if c.net.Reachable(co.id, f) && (f == co.id || !c.suspects(co, f)) {
				out = append(out, reply{node: f, hintFor: id, ms: penalty + c.net.Latency(f)})
				break
			}
		}
	}
	slices.SortStableFunc(out, func(a, b reply) int { return cmp.Compare(a.ms, b.ms) })
	return out
}

// apply stores versions on a node, as its own replica or as a hint.
func (c *Cluster) apply(to, hintFor, key string, vs []domain.Version) error {
	repo := c.nodes[to].repo
	if hintFor != "" {
		return repo.MergeHint(hintFor, key, vs)
	}
	return repo.Merge(key, vs)
}

// A write's Result.Context is the clock of the new version. Passing it to the
// next write is only safe for the sole writer of a key: a counter such as n3:3
// also claims to have seen n3:2, which may be somebody else's sibling. Other
// clients must Get first.

// Put writes value, entering the cluster at node via. context is what the
// client got from its last Get (nil for a blind write).
func (c *Cluster) Put(via, key, value string, context domain.VClock) (domain.Result, error) {
	return c.write(via, key, domain.Version{Value: value}, context)
}

// Delete writes a tombstone.
func (c *Cluster) Delete(via, key string, context domain.VClock) (domain.Result, error) {
	return c.write(via, key, domain.Version{Deleted: true}, context)
}

func (c *Cluster) write(via, key string, v domain.Version, context domain.VClock) (domain.Result, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	co, err := c.pickCoordinator(via, key)
	if err != nil {
		return domain.Result{}, err
	}
	res := domain.Result{Coordinator: co.id}
	targets := c.targets(co, key)
	// Fail fast, before writing anything, when W cannot possibly be met.
	// (A replica dying mid-write can still leave a partial write behind.)
	if len(targets) < c.quorum.W {
		return res, fmt.Errorf("%w: only %d replicas available for W=%d", domain.ErrQuorum, len(targets), c.quorum.W)
	}
	// The coordinator stamps the version exactly once.
	seq, err := co.repo.NextSequence(context[co.actor()])
	if err != nil {
		return res, err
	}
	v.Dot, v.Past = domain.Dot{Node: co.actor(), N: seq}, context
	res.Versions, res.Context = []domain.Version{v}, v.Clock()

	for i, t := range targets {
		// The coordinator's own copy and the first W replies happen before we
		// answer the client. The rest are still travelling.
		if i < c.quorum.W || t.node == co.id {
			if err := c.apply(t.node, t.hintFor, key, res.Versions); err != nil {
				return res, err
			}
		} else {
			c.pending = append(c.pending, delivery{co.id, t.node, t.hintFor, key, res.Versions})
		}
		res.Replicas = append(res.Replicas, t.node)
		if t.hintFor != "" {
			res.Hinted = append(res.Hinted, t.node+" for "+t.hintFor)
		}
	}
	res.LatencyMs = targets[c.quorum.W-1].ms
	return res, nil
}

// Get reads key. It answers from the R fastest replicas and may return several
// sibling versions.
func (c *Cluster) Get(via, key string) (domain.Result, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	co, err := c.pickCoordinator(via, key)
	if err != nil {
		return domain.Result{}, err
	}
	res := domain.Result{Coordinator: co.id}
	targets := c.targets(co, key)
	if len(targets) < c.quorum.R {
		return res, fmt.Errorf("%w: only %d replicas available for R=%d", domain.ErrQuorum, len(targets), c.quorum.R)
	}
	var all []domain.Version
	for i, t := range targets {
		repo := c.nodes[t.node].repo
		var vs []domain.Version
		if t.hintFor != "" {
			vs, err = repo.LoadHint(t.hintFor, key)
		} else {
			vs, err = repo.Load(key)
		}
		if err != nil {
			return res, err
		}
		all = domain.Reconcile(all, vs)
		if i < c.quorum.R {
			res.Versions = domain.Reconcile(res.Versions, vs)
			res.Replicas = append(res.Replicas, t.node)
			res.LatencyMs = t.ms
		}
	}
	// Read repair: after answering, push the newest state to every replica that
	// responded, including slower ones.
	if c.quorum.Repair && len(all) > 0 {
		for _, t := range targets {
			if err := c.apply(t.node, t.hintFor, key, all); err != nil {
				return res, err
			}
		}
	}
	res.Context = domain.ContextOf(res.Versions)
	return res, nil
}
