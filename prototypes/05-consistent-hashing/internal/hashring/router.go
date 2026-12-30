package hashring

// Router decides which cache node owns a key. In production this logic lives
// in the client library (memcached/ketama clients) or in a proxy.
type Router interface {
	Add(node string, weight int)
	Remove(node string)
	Lookup(key string) string // "" when there are no nodes
	Nodes() []string
}
