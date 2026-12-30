// Command abstract-factory builds matching FAMILIES of infrastructure clients
// (blob store + event queue + URL signer) for two imaginary cloud providers.
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// The abstract products.
type BlobStore interface {
	Put(key string, data []byte) (uri string)
	Get(uri string) ([]byte, error)
}
type Queue interface {
	Publish(uri string)
	Pop() (string, bool)
}
type Signer interface{ Sign(uri string) string }

// CloudFactory is the abstract factory: one method per product. Whoever holds
// it can only obtain parts that belong to the same provider.
type CloudFactory interface {
	BlobStore() BlobStore
	Queue() Queue
	Signer() Signer
}

// store only understands URIs with its own scheme, like real provider SDKs.
type store struct {
	scheme string
	data   map[string][]byte
}

func (s *store) Put(k string, d []byte) string {
	uri := s.scheme + "://uploads/" + k
	s.data[uri] = d
	return uri
}
func (s *store) Get(uri string) ([]byte, error) {
	if !strings.HasPrefix(uri, s.scheme+"://") {
		return nil, fmt.Errorf("%s store cannot read %q", s.scheme, uri)
	}
	d, ok := s.data[uri]
	if !ok {
		return nil, fmt.Errorf("%s: not found", uri)
	}
	return d, nil
}

type queue struct{ msgs []string }

func (q *queue) Publish(u string) { q.msgs = append(q.msgs, u) }
func (q *queue) Pop() (string, bool) {
	if len(q.msgs) == 0 {
		return "", false
	}
	m := q.msgs[0]
	q.msgs = q.msgs[1:]
	return m, true
}

type signer struct {
	param string
	key   []byte
}

func (s signer) Sign(uri string) string {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte(uri))
	return uri + "?" + s.param + "=" + hex.EncodeToString(m.Sum(nil))[:16]
}

// family holds what differs between providers. Each concrete factory returns
// one shared instance per product so producer and consumer see the same data.
type family struct {
	s  *store
	q  *queue
	sg signer
}

func (f family) BlobStore() BlobStore { return f.s }
func (f family) Queue() Queue         { return f.q }
func (f family) Signer() Signer       { return f.sg }

// NewAlphaCloud and NewBetaCloud are the two concrete factories.
func NewAlphaCloud() CloudFactory {
	return family{&store{"alpha", map[string][]byte{}}, &queue{}, signer{"a-sig", []byte("alpha-demo-key")}}
}
func NewBetaCloud() CloudFactory {
	return family{&store{"beta", map[string][]byte{}}, &queue{}, signer{"b-token", []byte("beta-demo-key")}}
}

// Upload and Process are application code. They never name a provider.
func Upload(f CloudFactory, name string, data []byte) string {
	uri := f.BlobStore().Put(name, data)
	f.Queue().Publish(uri)
	return f.Signer().Sign(uri)
}

func Process(f CloudFactory) (int, error) {
	uri, ok := f.Queue().Pop()
	if !ok {
		return 0, fmt.Errorf("queue empty")
	}
	d, err := f.BlobStore().Get(uri)
	return len(d), err
}

// mixed is what hand-wiring each client separately allows: the producer
// uploads with one provider while the worker reads with the other.
type mixed struct {
	CloudFactory
	blobs BlobStore
}

func (m mixed) BlobStore() BlobStore { return m.blobs }

func main() {
	fmt.Println("WITHOUT: each client picked separately by its own config flag")
	alpha, beta := NewAlphaCloud(), NewBetaCloud()
	Upload(alpha, "invoice.pdf", []byte("%PDF demo"))
	_, err := Process(mixed{CloudFactory: alpha, blobs: beta.BlobStore()}) // worker's flag says beta
	fmt.Println("  worker failed at runtime:", err)

	fmt.Println("WITH: one factory chosen once, the whole family follows")
	for _, name := range []string{"alpha", "beta"} {
		f := NewAlphaCloud()
		if name == "beta" {
			f = NewBetaCloud()
		}
		link := Upload(f, "invoice.pdf", []byte("%PDF demo"))
		n, err := Process(f)
		fmt.Printf("  %-5s link=%s\n        worker read %d bytes, err=%v\n", name, link, n, err)
	}
}
