// Package service is the crawl logic. It depends on repository interfaces and
// on two small ports to the outside world (Downloader, Resolver).
//
// The loop: frontier -> robots -> DNS -> download -> content seen? -> modules
// -> link extraction -> URL filter -> URL seen? -> frontier.
package service

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"sync"
	"time"

	"prototypes/09-web-crawler/internal/dnscache"
	"prototypes/09-web-crawler/internal/domain"
	"prototypes/09-web-crawler/internal/htmlparse"
	"prototypes/09-web-crawler/internal/repository"
	"prototypes/09-web-crawler/internal/robots"
	"prototypes/09-web-crawler/internal/urlnorm"
)

const agentName = "learnbot"

// Downloader is the crawler's view of HTTP.
type Downloader interface {
	Fetch(ctx context.Context, ip, url string) (domain.Response, error)
}

type Config struct {
	Workers       int
	Delay         time.Duration // minimum gap between requests to one host
	DelayUnit     time.Duration // what one second of Crawl-delay means (scaled down)
	Timeout       time.Duration
	Limits        Limits
	MaxPages      int // safety stop, 0 for none
	Every         int // checkpoint every N pages
	RespectRobots bool
}

// Deps are the things the crawler is plugged into.
type Deps struct {
	Frontier   repository.Frontier
	Seen       repository.SeenSet
	Prints     repository.FingerprintRepository
	Checkpoint repository.CheckpointRepository // nil disables checkpoints
	Web        Downloader
	DNS        dnscache.Resolver
	Modules    []Module
}

type Crawler struct {
	cfg Config
	Deps

	// mu guards everything below and makes "record results, then release the
	// task" atomic with respect to checkpoints.
	mu        sync.Mutex
	hostCount map[string]int
	policies  map[string]*robots.Policy
	stats     domain.Stats
	order     []string // URLs in the order they were fetched
}

func New(cfg Config, deps Deps) *Crawler {
	return &Crawler{cfg: cfg, Deps: deps, hostCount: map[string]int{},
		policies: map[string]*robots.Policy{}, stats: domain.Stats{Rejected: map[string]int{}}}
}

// Results must be called after Run has returned.
func (c *Crawler) Results() (domain.Stats, []string) { return c.stats, c.order }

// priority is a stand-in for PageRank or update frequency: shallow pages and
// news matter most, query-string pages least.
func priority(url string, depth int) int {
	switch {
	case strings.Contains(url, "?"):
		return 2
	case depth <= 1 || strings.Contains(url, "news"):
		return 0
	default:
		return 1
	}
}

// admit runs the URL filter and "URL seen?" test. Callers hold c.mu.
func (c *Crawler) admit(base, href string, depth int) {
	u, host, ok := urlnorm.Normalize(base, href)
	if !ok || c.Seen.Contains(u) {
		return
	}
	if why := c.cfg.Limits.Check(u, depth, c.hostCount[host]); why != "" {
		c.stats.Rejected[why]++
		return
	}
	c.Seen.Add(u)
	c.hostCount[host]++
	c.Frontier.Add(domain.Task{URL: u, Host: host, Depth: depth, Priority: priority(u, depth)})
}

func (c *Crawler) Seed(urls ...string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, u := range urls {
		c.admit(u, u, 0)
	}
}

// Run crawls until the frontier is exhausted, MaxPages is reached or ctx ends.
func (c *Crawler) Run(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var wg sync.WaitGroup
	for i := 0; i < c.cfg.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				t, ok := c.Frontier.Next(ctx)
				if !ok {
					return
				}
				c.handle(ctx, t)
				c.mu.Lock()
				stop := c.cfg.MaxPages > 0 && c.stats.Fetched >= c.cfg.MaxPages
				c.mu.Unlock()
				if stop {
					cancel()
					return
				}
			}
		}()
	}
	wg.Wait()
}

func (c *Crawler) fetch(ctx context.Context, host, url string) (domain.Response, error) {
	ip, err := c.DNS.Resolve(host)
	if err != nil {
		return domain.Response{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout) // never wait forever
	defer cancel()
	return c.Web.Fetch(ctx, ip, url)
}

func (c *Crawler) countFailure(err error) {
	c.stats.Errors++
	if errors.Is(err, context.DeadlineExceeded) {
		c.stats.Timeouts++
	}
}

// policy fetches robots.txt once per host. A polite frontier allows one request
// per host at a time, so two workers never fetch it at once.
func (c *Crawler) policy(ctx context.Context, url, host string) *robots.Policy {
	c.mu.Lock()
	p := c.policies[host]
	c.mu.Unlock()
	if p != nil {
		return p
	}
	robotsURL, _, _ := urlnorm.Normalize(url, "/robots.txt")
	res, err := c.fetch(ctx, host, robotsURL)
	if err != nil {
		res.Status = 503 // unreachable
	}
	p = robots.FromResponse(res.Status, res.Body, agentName)
	c.mu.Lock()
	if err != nil && ctx.Err() == nil {
		c.countFailure(err)
	}
	if ctx.Err() == nil {
		c.policies[host] = p
	}
	c.mu.Unlock()
	time.Sleep(c.cfg.Delay) // robots.txt was a request to this host too
	return p
}

func (c *Crawler) handle(ctx context.Context, t domain.Task) {
	delay := c.cfg.Delay
	var res domain.Response
	var err error
	blocked := false
	if c.cfg.RespectRobots {
		p := c.policy(ctx, t.URL, t.Host)
		delay = max(delay, time.Duration(p.CrawlDelay*float64(c.cfg.DelayUnit)))
		// Rules match the path and query only. Cutting a fixed "http://host"
		// prefix would let https or user@host URLs slip past every rule.
		path := t.URL
		if u, err := url.Parse(t.URL); err == nil {
			path = u.RequestURI()
		}
		blocked = !p.Allowed(path)
	}
	if !blocked {
		res, err = c.fetch(ctx, t.Host, t.URL)
	}
	if ctx.Err() != nil {
		return // shutting down: leave the task in flight so a checkpoint keeps it
	}
	page := &domain.Page{URL: t.URL, ContentType: res.ContentType, Body: res.Body}
	isHTML := err == nil && res.Status == 200 && strings.HasPrefix(res.ContentType, "text/html")
	if isHTML {
		d := htmlparse.Parse(string(res.Body))
		page.Links, page.Images, page.Text = d.Links, d.Images, d.Text
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	defer func() {
		c.Frontier.Done(t, delay)
		if !blocked && err == nil && c.cfg.Every > 0 && c.stats.Fetched%c.cfg.Every == 0 {
			if c.save() == nil {
				c.stats.CheckpointsCut++
			}
		}
	}()
	switch {
	case blocked:
		c.stats.RobotsBlocked++
		return
	case err != nil:
		c.countFailure(err)
		return
	}
	c.stats.Fetched++
	c.order = append(c.order, t.URL)
	switch {
	case res.Status == 301 || res.Status == 302:
		c.admit(t.URL, res.Location, t.Depth+1)
		return
	case res.Status != 200:
		c.stats.Errors++
		return
	}
	if isHTML {
		switch c.classify(page.Text) {
		case exactDuplicate:
			c.stats.ExactDup++
			page.Duplicate = true
		case nearDuplicate:
			c.stats.NearDup++
			page.Duplicate = true
		default:
			c.stats.Unique++
		}
	}
	for _, m := range c.Modules {
		if m.Accepts(page) {
			m.Process(page)
		}
	}
	if page.Duplicate {
		return // its links were already found on the original
	}
	for _, l := range page.Links {
		c.admit(t.URL, l, t.Depth+1)
	}
	for _, src := range page.Images {
		c.admit(t.URL, src, t.Depth+1)
	}
}
