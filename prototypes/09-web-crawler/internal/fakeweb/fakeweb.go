// Package fakeweb is the fake internet. Nothing here touches the network. It is
// generated from a fixed seed and contains the hazards a real crawler meets. It
// also records how it was treated, so politeness can be measured from the
// server's side.
package fakeweb

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"sync"
	"time"

	"prototypes/09-web-crawler/internal/domain"
	"prototypes/09-web-crawler/internal/hashfn"
)

// Protected is the sentence the copyright monitor looks for.
const Protected = "the quick copyright fox owns this exact sentence"

// Seeds are where a crawl of this web starts.
var Seeds = []string{"http://news.test/"}

type hostLoad struct {
	active, maxActive, requests int
	lastStart                   time.Time
	minGap                      time.Duration
}

type Web struct {
	pages   map[string]domain.Response // "host/path?query"
	latency time.Duration

	mu        sync.Mutex
	load      map[string]*hostLoad
	forbidden int // requests for paths robots.txt disallows
}

// DNS stands for the real domain name system.
type DNS struct {
	mu      sync.Mutex
	ips     map[string]string
	latency time.Duration
	lookups int
}

func (d *DNS) Resolve(host string) (string, error) {
	time.Sleep(d.latency)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.lookups++
	ip, ok := d.ips[host]
	if !ok {
		return "", errors.New("no such host: " + host)
	}
	return ip, nil
}

func (d *DNS) Lookups() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.lookups
}

var vocabulary = strings.Fields(`cache queue shard replica index token ledger stream batch trie graph
node leader quorum commit log page block merge split hash ring bloom filter probe retry backoff
socket packet route proxy load balance latency throughput storage object bucket region zone
schema table row column key value scan seek write read flush compact snapshot offset partition`)

func article(seed string, words int) string {
	r := rand.New(rand.NewPCG(hashfn.Sum64(seed), 7))
	out := make([]string, words)
	for i := range out {
		out[i] = vocabulary[r.IntN(len(vocabulary))]
	}
	return strings.Join(out, " ")
}

func html(text string, links ...string) domain.Response {
	var b strings.Builder
	b.WriteString("<html><head><title>t</title><style>a{}</style></head><body><p>" + text + "</p>")
	for _, l := range links {
		b.WriteString(`<a href="` + l + `">` + l + `</a> `)
	}
	b.WriteString(`<!-- <a href="/commented-out">no</a> --><a href="mailto:a@b.test">mail</a></body>`) // no </html>
	return domain.Response{Status: 200, ContentType: "text/html", Body: []byte(b.String())}
}

func plain(status int, body string) domain.Response {
	return domain.Response{Status: status, ContentType: "text/plain", Body: []byte(body)}
}

// New builds the web and its name server.
func New(latency time.Duration) (*Web, *DNS) {
	w := &Web{pages: map[string]domain.Response{}, latency: latency, load: map[string]*hostLoad{}}
	dns := &DNS{ips: map[string]string{}, latency: latency}
	for i, h := range []string{"news.test", "shop.test", "wiki.test", "blog.test", "mirror.test",
		"calendar.test", "forum.test", "slow.test", "down.test"} {
		dns.ips[h] = fmt.Sprintf("10.0.0.%d", i+1)
	}
	add := func(url string, r domain.Response) { w.pages[url] = r }

	// A normal site: front page and articles.
	site := func(host, prefix string, n int, extra ...string) {
		var links []string
		for i := 0; i < n; i++ {
			links = append(links, fmt.Sprintf("/%s/%d", prefix, i))
		}
		add(host+"/", html(article(host, 80), append(links, extra...)...))
		for i := 0; i < n; i++ {
			add(fmt.Sprintf("%s/%s/%d", host, prefix, i),
				html(article(fmt.Sprint(host, i), 150), "/", fmt.Sprintf("/%s/%d#top", prefix, (i+1)%n)))
		}
	}
	others := []string{"http://shop.test/", "http://wiki.test/", "http://blog.test/", "http://mirror.test/",
		"http://calendar.test/cal?month=0", "http://forum.test/", "http://slow.test/", "http://down.test/", "http://gone.test/"}
	site("news.test", "story", 24, append(others, "/old-story", "/missing", "/logo.png")...)
	add("news.test/old-story", domain.Response{Status: 301, Location: "/story/1"})
	add("news.test/logo.png", domain.Response{Status: 200, ContentType: "image/png", Body: []byte("\x89PNG")})

	// robots.txt with a longest-match exception, and near-duplicate pages.
	add("shop.test/robots.txt", plain(200, "User-agent: *\nDisallow: /private/\nAllow: /private/catalogue\nDisallow: /*.pdf$\nCrawl-delay: 6\n"))
	site("shop.test", "item", 20, "/private/admin", "/private/catalogue", "/price-list.pdf",
		"/item/0?utm_source=ad", "/sale?v=1", "/sale?v=2", "/sale?v=3")
	add("shop.test/private/admin", html("secret"))
	add("shop.test/private/catalogue", html(article("catalogue", 100)))
	add("shop.test/price-list.pdf", plain(200, "pdf"))
	for v := 1; v <= 3; v++ { // same page, one word differs
		add(fmt.Sprintf("shop.test/sale?v=%d", v), html(article("sale", 300)+" advert"+strconv.Itoa(v)))
	}

	// A wiki and a mirror that copies its articles byte for byte.
	for _, host := range []string{"wiki.test", "mirror.test"} {
		var links []string
		for i := 0; i < 15; i++ {
			text := article(fmt.Sprint("wiki", i), 150)
			if i == 0 {
				text += " " + Protected
			}
			links = append(links, fmt.Sprintf("/a/%d", i))
			add(fmt.Sprintf("%s/a/%d", host, i), html(text, "/"))
		}
		// Each copy has its own front page, so the copied articles get crawled.
		add(host+"/", html(article(host, 80), links...))
	}
	site("blog.test", "post", 12) // no robots.txt at all
	site("slow.test", "p", 3)
	site("down.test", "p", 3)
	add("down.test/robots.txt", plain(503, "unavailable"))

	// A broken relative link: every page links one level deeper.
	add("forum.test/", html(article("forum", 40), "/a/"))
	return w, dns
}

// Lookup returns a page without simulating a request. It also generates the two
// infinite spaces.
func (w *Web) Lookup(key string) domain.Response {
	if r, ok := w.pages[key]; ok {
		return r
	}
	host, path, _ := strings.Cut(key, "/")
	if m, ok := strings.CutPrefix(path, "cal?month="); ok && host == "calendar.test" {
		n, _ := strconv.Atoi(m)
		return html(article("month"+m, 60), fmt.Sprintf("/cal?month=%d", n+1))
	}
	if host == "forum.test" && strings.HasPrefix(path, "a/") {
		return html(article(path, 60), "b/a/") // relative: /a/b/a/b/a/...
	}
	return plain(404, "not found")
}

// Fetch stands for an HTTP GET to the server at ip.
func (w *Web) Fetch(ctx context.Context, ip, url string) (domain.Response, error) {
	key := strings.TrimPrefix(url, "http://")
	host, path, _ := strings.Cut(key, "/")
	if ip == "" {
		return domain.Response{}, errors.New("no address")
	}
	w.mu.Lock()
	l := w.load[host]
	if l == nil {
		l = &hostLoad{}
		w.load[host] = l
	}
	now := time.Now()
	if l.requests > 0 {
		if gap := now.Sub(l.lastStart); l.requests == 1 || gap < l.minGap {
			l.minGap = gap
		}
	}
	l.lastStart = now
	l.requests++
	l.active++
	l.maxActive = max(l.maxActive, l.active)
	if host == "shop.test" && (path == "private/admin" || path == "price-list.pdf") {
		w.forbidden++
	}
	w.mu.Unlock()
	defer func() {
		w.mu.Lock()
		l.active--
		w.mu.Unlock()
	}()

	latency := w.latency
	if host == "slow.test" {
		latency = time.Second // slower than any sensible timeout
	}
	select {
	case <-time.After(latency):
	case <-ctx.Done():
		return domain.Response{}, ctx.Err()
	}
	return w.Lookup(key), nil
}

// Load reports how hard hosts were hit: the most simultaneous requests to one
// host, the closest two requests to one host, and robots.txt violations.
func (w *Web) Load() (maxConcurrent int, minGap time.Duration, forbidden int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	minGap = time.Hour
	for _, l := range w.load {
		maxConcurrent = max(maxConcurrent, l.maxActive)
		if l.requests > 1 {
			minGap = min(minGap, l.minGap)
		}
	}
	return maxConcurrent, minGap, w.forbidden
}
