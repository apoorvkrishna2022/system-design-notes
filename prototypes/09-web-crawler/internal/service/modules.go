package service

// Extensibility: everything done with a downloaded page is a Module. Adding an
// image downloader or a copyright monitor means writing one type and listing
// it; the crawl loop does not change.

import (
	"slices"
	"strings"
	"sync"

	"prototypes/09-web-crawler/internal/domain"
	"prototypes/09-web-crawler/internal/repository"
)

type Module interface {
	Accepts(p *domain.Page) bool
	Process(p *domain.Page)
}

// Archive stores unique HTML.
type Archive struct{ Repo repository.ContentRepository }

func (a Archive) Accepts(p *domain.Page) bool {
	return !p.Duplicate && strings.HasPrefix(p.ContentType, "text/html")
}

func (a Archive) Process(p *domain.Page) { _ = a.Repo.Put(p.URL, p.Body) } // a lost page is recrawled later

// Monitor looks for copies of protected text. It takes duplicates too: a mirror
// of your article is exactly what you are looking for.
type Monitor struct {
	Phrase string
	mu     sync.Mutex
	hits   []string
}

func (m *Monitor) Accepts(p *domain.Page) bool { return strings.Contains(p.Text, m.Phrase) }

func (m *Monitor) Process(p *domain.Page) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.hits = append(m.hits, p.URL)
}

func (m *Monitor) Hits() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := slices.Clone(m.hits)
	slices.Sort(out)
	return out
}

// ImageCounter stands for an image downloader plugged in later.
type ImageCounter struct {
	mu    sync.Mutex
	count int
}

func (c *ImageCounter) Accepts(p *domain.Page) bool {
	return strings.HasPrefix(p.ContentType, "image/")
}

func (c *ImageCounter) Process(*domain.Page) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
}

func (c *ImageCounter) Count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}
